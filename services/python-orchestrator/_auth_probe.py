from pathlib import Path
import traceback
import uuid
from datetime import datetime

import httpx
import psycopg2
import redis

from app.core.config import settings
from app.services.token_service import decode_token


def main() -> None:
    base_url = "http://127.0.0.1:8000"
    summary: list[str] = []

    with httpx.Client(base_url=base_url, timeout=10.0) as client:
        email = f"probe-{uuid.uuid4().hex[:8]}@guru.ai"
        password = "Password123!"

        register_response = client.post(
            "/api/v1/auth/register",
            json={"email": email, "password": password, "full_name": "Probe User"},
        )
        register_response.raise_for_status()
        register_cookie = register_response.headers.get("set-cookie", "")
        assert "HttpOnly" in register_cookie
        assert "SameSite=lax" in register_cookie
        summary.append(f"register={register_response.status_code}")

        login_response = client.post(
            "/api/v1/auth/login",
            json={"email": email, "password": password},
        )
        login_response.raise_for_status()
        login_cookie = login_response.headers.get("set-cookie", "")
        assert "HttpOnly" in login_cookie
        assert "SameSite=lax" in login_cookie
        access_token = login_response.json()["access_token"]
        summary.append(f"login={login_response.status_code}")

        me_response = client.get("/api/v1/auth/me", headers={"Authorization": f"Bearer {access_token}"})
        me_response.raise_for_status()
        assert me_response.json()["email"] == email
        summary.append(f"me={me_response.status_code}")

        admin_response = client.get("/api/v1/auth/admin-check", headers={"Authorization": f"Bearer {access_token}"})
        assert admin_response.status_code == 403
        summary.append(f"rbac={admin_response.status_code}")

        old_refresh_cookie = client.cookies.get(settings.COOKIE_NAME)
        refresh_response = client.post("/api/v1/auth/refresh", cookies={settings.COOKIE_NAME: old_refresh_cookie})
        refresh_response.raise_for_status()
        rotated_cookie = refresh_response.headers.get("set-cookie", "")
        assert "HttpOnly" in rotated_cookie
        assert "SameSite=lax" in rotated_cookie
        rotated_access_token = refresh_response.json()["access_token"]
        summary.append(f"refresh={refresh_response.status_code}")

        # Old refresh token should no longer be accepted after rotation.
        stale_refresh_response = client.post("/api/v1/auth/refresh", cookies={settings.COOKIE_NAME: old_refresh_cookie})
        assert stale_refresh_response.status_code == 401
        summary.append(f"stale_refresh={stale_refresh_response.status_code}")

        decoded = decode_token(rotated_access_token)
        jti = decoded["jti"]

        logout_response = client.post(
            "/api/v1/auth/logout",
            headers={"Authorization": f"Bearer {rotated_access_token}"},
            cookies={settings.COOKIE_NAME: client.cookies.get(settings.COOKIE_NAME)},
        )
        logout_response.raise_for_status()
        summary.append(f"logout={logout_response.status_code}")

        me_after_logout = client.get("/api/v1/auth/me", headers={"Authorization": f"Bearer {rotated_access_token}"})
        assert me_after_logout.status_code == 401
        summary.append(f"me_after_logout={me_after_logout.status_code}")

        # Token version invalidation: bump the DB record directly and confirm the old token is rejected.
        db_url = settings.DATABASE_URL.replace("+asyncpg", "")
        with psycopg2.connect(db_url) as conn:
            with conn.cursor() as cursor:
                cursor.execute("update users set token_version = token_version + 1 where email = %s", (email,))
            conn.commit()

        token_version_check = client.get("/api/v1/auth/me", headers={"Authorization": f"Bearer {rotated_access_token}"})
        assert token_version_check.status_code == 401
        summary.append(f"token_version={token_version_check.status_code}")

        # Redis blacklist check for the logged-out token.
        blacklist_key = f"blacklist:{jti}"
        redis_client = redis.from_url(settings.REDIS_URL, decode_responses=True)
        assert redis_client.get(blacklist_key) == "1"
        summary.append(f"blacklist_key={blacklist_key}")

        # Account lockout verification on a separate user.
        lock_email = f"lock-{uuid.uuid4().hex[:8]}@guru.ai"
        client.post("/api/v1/auth/register", json={"email": lock_email, "password": password, "full_name": "Lock User"}).raise_for_status()
        for _ in range(5):
            bad_login = client.post("/api/v1/auth/login", json={"email": lock_email, "password": "wrong-password"})
            assert bad_login.status_code == 400
        locked_login = client.post("/api/v1/auth/login", json={"email": lock_email, "password": password})
        assert locked_login.status_code == 403
        summary.append(f"lockout={locked_login.status_code}")

    Path("auth_probe.txt").write_text("\n".join(summary))


if __name__ == "__main__":
    try:
        main()
    except Exception:
        Path("auth_probe.txt").write_text(traceback.format_exc())
        raise