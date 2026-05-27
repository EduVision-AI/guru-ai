from datetime import datetime, timedelta, timezone
from jose import JWTError, jwt
import hashlib
import secrets
import uuid
from app.core.config import settings
from typing import Tuple


def create_access_token(subject: str, role: str, token_version: int, session_id: str | None = None) -> Tuple[str, dict]:
    now = datetime.now(timezone.utc)
    exp = now + timedelta(minutes=settings.ACCESS_TOKEN_EXPIRE_MINUTES)
    jti = str(uuid.uuid4())
    payload = {
        "sub": subject,
        "role": role,
        "tv": token_version,
        "token_type": "access",
        "jti": jti,
        "iat": int(now.timestamp()),
        "exp": int(exp.timestamp()),
        "iss": settings.JWT_ISSUER,
        "aud": settings.JWT_AUDIENCE,
    }
    if session_id:
        payload["sid"] = session_id
    token = jwt.encode(payload, settings.JWT_SECRET, algorithm=settings.JWT_ALGORITHM)
    return token, payload


def create_refresh_token() -> Tuple[str, str]:
    # raw token returned to user; store only SHA256 hash in DB
    raw = secrets.token_urlsafe(64)
    h = hashlib.sha256(raw.encode("utf-8")).hexdigest()
    return raw, h


def hash_refresh_token(raw: str) -> str:
    return hashlib.sha256(raw.encode("utf-8")).hexdigest()


def decode_access_token(token: str) -> dict:
    try:
        payload = jwt.decode(
            token,
            settings.JWT_SECRET,
            algorithms=[settings.JWT_ALGORITHM],
            audience=settings.JWT_AUDIENCE,
            issuer=settings.JWT_ISSUER,
            options={
                "require_sub": True,
                "require_exp": True,
                "require_iat": True,
                "require_jti": True,
                "verify_aud": True,
                "verify_iss": True,
                "verify_exp": False,
            },
        )
    except JWTError as exc:
        raise ValueError("invalid access token") from exc

    now_ts = int(datetime.now(timezone.utc).timestamp())
    exp = int(payload.get("exp", 0))
    iat = int(payload.get("iat", 0))

    if exp and now_ts > exp + settings.JWT_LEEWAY_SECONDS:
        raise ValueError("expired access token")

    if iat and iat > now_ts + settings.JWT_LEEWAY_SECONDS:
        raise ValueError("invalid issued-at")

    if payload.get("token_type") != "access":
        raise ValueError("invalid access token type")

    return payload


def decode_token(token: str) -> dict:
    return decode_access_token(token)
