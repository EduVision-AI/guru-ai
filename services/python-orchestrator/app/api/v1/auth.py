from fastapi import APIRouter, Depends, Response, Request, HTTPException, Form
from app.schemas.auth import RegisterIn, LoginIn, TokenOut, ErrorOut
from app.schemas.user import UserOut
from app.schemas.session import SessionOut
from app.db.postgres import AsyncSessionLocal
from app.repositories.user_repository import UserRepository
from app.repositories.refresh_token_repository import RefreshTokenRepository
from app.repositories.audit_repository import AuditRepository
from app.repositories.session_repository import SessionRepository
from app.services.auth_service import AuthService
from app.services.token_service import hash_refresh_token, create_access_token, decode_access_token
from app.services.rate_limiter import enforce_rate_limit
from app.core.config import settings
from app.core.dependencies import get_current_user, require_permissions
from app.core.security import build_session_fingerprint
from sqlalchemy.ext.asyncio import AsyncSession
from datetime import datetime, timedelta, timezone
from typing import AsyncGenerator
from app.core.constants import AuditEvent
import hashlib
import time
import uuid

router = APIRouter(prefix="/api/v1/auth")


async def get_session() -> AsyncGenerator[AsyncSession, None]:
    async with AsyncSessionLocal() as s:
        yield s

@router.post(
    "/register",
    response_model=TokenOut,
    responses={
        400: {"model": ErrorOut, "description": "Email already registered"},
        429: {"model": ErrorOut, "description": "Rate limit exceeded"},
    },
)
async def register(request: Request, payload: RegisterIn, response: Response, session: AsyncSession = Depends(get_session)):
    await enforce_rate_limit("auth.register", 3, 60, request.client.host if request.client else "unknown")
    user_repo = UserRepository(session)
    rt_repo = RefreshTokenRepository(session)
    audit_repo = AuditRepository(session)
    session_repo = SessionRepository(session)
    auth = AuthService(user_repo, rt_repo, audit_repo, session_repo)
    fingerprint = build_session_fingerprint(request)
    user_ip = request.client.host if request.client else None
    user_agent = request.headers.get("user-agent")
    request_id = getattr(request.state, "request_id", None)

    existing = await user_repo.get_by_email(payload.email)
    if existing:
        raise HTTPException(status_code=400, detail="Email already registered")

    result = await auth.register(
        payload.email,
        payload.password,
        payload.full_name,
        fingerprint=fingerprint,
        ip_address=user_ip,
        user_agent=user_agent,
        request_id=request_id,
    )
    await session.commit()

    # set refresh cookie (HttpOnly)
    response.set_cookie(
        settings.COOKIE_NAME,
        result["refresh_token"],
        httponly=settings.COOKIE_HTTP_ONLY,
        samesite=settings.COOKIE_SAMESITE,
        secure=settings.COOKIE_SECURE,
        path=settings.COOKIE_PATH,
        max_age=settings.REFRESH_TOKEN_EXPIRE_DAYS * 24 * 3600,
    )

    return {"access_token": result["access_token"], "token_type": "bearer"}

async def _issue_login_tokens(
    *,
    request: Request,
    response: Response,
    session: AsyncSession,
    username: str,
    password: str,
):
    await enforce_rate_limit("auth.login", 5, 60, request.client.host if request.client else "unknown")
    user_repo = UserRepository(session)
    rt_repo = RefreshTokenRepository(session)
    audit_repo = AuditRepository(session)
    session_repo = SessionRepository(session)
    auth = AuthService(user_repo, rt_repo, audit_repo, session_repo)
    fingerprint = build_session_fingerprint(request)
    user_ip = request.client.host if request.client else None
    user_agent = request.headers.get("user-agent")
    request_id = getattr(request.state, "request_id", None)

    if not username or not password:
        await audit_repo.log(None, AuditEvent.failed_login.value, ip=user_ip, device_info=user_agent, event_metadata=request_id)
        await session.commit()
        raise HTTPException(status_code=400, detail="Invalid credentials")

    user = await user_repo.get_by_email(username)
    if not user:
        await audit_repo.log(None, AuditEvent.failed_login.value, ip=user_ip, device_info=user_agent, event_metadata=request_id)
        await session.commit()
        raise HTTPException(status_code=400, detail="Invalid credentials")

    if user.locked_until and user.locked_until > datetime.now(timezone.utc):
        raise HTTPException(status_code=403, detail="Account locked. Try again later")

    ok = await auth.authenticate(user, password)
    if not ok:
        await user_repo.increment_failed(user)
        fresh = await user_repo.get_by_id(user.id)
        lock_until = None
        if fresh:
            attempts = int(fresh.failed_login_attempts)
            if attempts >= 15:
                lock_until = datetime.now(timezone.utc) + timedelta(hours=24)
            elif attempts >= 10:
                lock_until = datetime.now(timezone.utc) + timedelta(hours=1)
            elif attempts >= 5:
                lock_until = datetime.now(timezone.utc) + timedelta(minutes=15)
            if lock_until:
                await user_repo.set_locked_until(fresh, lock_until)
                await audit_repo.log(user.id, AuditEvent.account_lock.value, ip=user_ip, device_info=user_agent, event_metadata=str(lock_until.isoformat()))
        await audit_repo.log(user.id, AuditEvent.failed_login.value, ip=user_ip, device_info=user_agent, event_metadata=request_id)
        await session.commit()
        raise HTTPException(status_code=400, detail="Invalid credentials")

    await user_repo.reset_failed(user)
    await user_repo.set_locked_until(user, None)
    await user_repo.set_last_login_at(user, datetime.now(timezone.utc))

    pair = await auth.create_token_pair_for_user(user, fingerprint=fingerprint, ip_address=user_ip, user_agent=user_agent, request_id=request_id)
    await session.commit()
    response.set_cookie(
        settings.COOKIE_NAME,
        pair["refresh_token"],
        httponly=settings.COOKIE_HTTP_ONLY,
        samesite=settings.COOKIE_SAMESITE,
        secure=settings.COOKIE_SECURE,
        path=settings.COOKIE_PATH,
        max_age=settings.REFRESH_TOKEN_EXPIRE_DAYS * 24 * 3600,
    )
    return {"access_token": pair["access_token"], "token_type": "bearer"}


@router.post(
    "/login",
    response_model=TokenOut,
    summary="OAuth2 password login",
    responses={
        400: {"model": ErrorOut, "description": "Invalid credentials"},
        401: {"model": ErrorOut, "description": "Unauthorized"},
        403: {"model": ErrorOut, "description": "Account locked"},
        429: {"model": ErrorOut, "description": "Rate limit exceeded"},
    },
)
async def login(
    request: Request,
    response: Response,
    username: str = Form(..., description="Username or email used for sign-in"),
    password: str = Form(..., description="Password for the account"),
    session: AsyncSession = Depends(get_session),
):
    return await _issue_login_tokens(
        request=request,
        response=response,
        session=session,
        username=username,
        password=password,
    )


@router.post("/login-json", response_model=TokenOut, include_in_schema=False)
async def login_json(
    request: Request,
    response: Response,
    payload: LoginIn,
    session: AsyncSession = Depends(get_session),
):
    return await _issue_login_tokens(
        request=request,
        response=response,
        session=session,
        username=payload.email,
        password=payload.password,
    )


@router.post(
    "/refresh",
    response_model=TokenOut,
    responses={
        401: {"model": ErrorOut, "description": "Missing, invalid, or expired refresh token"},
        429: {"model": ErrorOut, "description": "Rate limit exceeded"},
    },
)
async def refresh(request: Request, response: Response, session: AsyncSession = Depends(get_session)):
    await enforce_rate_limit("auth.refresh", 10, 60, request.client.host if request.client else "unknown")
    cookie = request.cookies.get(settings.COOKIE_NAME)
    if not cookie:
        raise HTTPException(status_code=401, detail="Missing refresh token")

    rt_repo = RefreshTokenRepository(session)
    user_repo = UserRepository(session)
    audit_repo = AuditRepository(session)
    session_repo = SessionRepository(session)
    auth = AuthService(user_repo, rt_repo, audit_repo, session_repo)

    token_hash = hash_refresh_token(cookie)
    stored = await rt_repo.get_by_hash(token_hash)
    if not stored or stored.revoked:
        if stored and stored.revoked:
            await auth._invalidate_refresh_family(stored.user_id, ip=request.client.host if request.client else None, device_info=request.headers.get("user-agent"))
            await session.commit()
        raise HTTPException(status_code=401, detail="Invalid refresh token")

    if stored.expires_at <= datetime.now(timezone.utc):
        await rt_repo.revoke_by_hash(stored.token_hash)
        await session.commit()
        raise HTTPException(status_code=401, detail="Expired refresh token")

    user_ip = request.client.host if request.client else None
    device_info = request.headers.get("user-agent")
    fingerprint = stored.fingerprint
    try:
        raw_new = await auth.rotate_refresh(stored, ip=user_ip, device_info=device_info, fingerprint=fingerprint)
    except ValueError:
        await session.commit()
        raise HTTPException(status_code=401, detail="Invalid refresh token")

    user = await user_repo.get_by_id(stored.user_id)
    if not user:
        raise HTTPException(status_code=401, detail="User not found")

    session_record = None
    if fingerprint:
        session_record = await session_repo.upsert_active_session(user.id, fingerprint, user_ip, device_info)

    access_token, _ = create_access_token(
        str(user.id),
        user.role,
        user.token_version,
        str(session_record.id) if session_record else None,
    )
    await session.commit()
    response.set_cookie(
        settings.COOKIE_NAME,
        raw_new,
        httponly=settings.COOKIE_HTTP_ONLY,
        samesite=settings.COOKIE_SAMESITE,
        secure=settings.COOKIE_SECURE,
        path=settings.COOKIE_PATH,
        max_age=settings.REFRESH_TOKEN_EXPIRE_DAYS * 24 * 3600,
    )
    return {"access_token": access_token, "token_type": "bearer"}


@router.post(
    "/logout",
    responses={
        401: {"model": ErrorOut, "description": "Invalid access token"},
    },
)
async def logout(request: Request, response: Response, session: AsyncSession = Depends(get_session)):
    cookie = request.cookies.get(settings.COOKIE_NAME)
    if cookie:
        rt_repo = RefreshTokenRepository(session)
        token_hash = hashlib.sha256(cookie.encode()).hexdigest()
        await rt_repo.revoke_by_hash(token_hash)
    auth = request.headers.get("authorization")
    if auth and auth.lower().startswith("bearer "):
        token = auth.split(" ", 1)[1]
        try:
            payload = decode_access_token(token)
            jti = payload.get("jti")
            exp = payload.get("exp")
            if jti and exp:
                from app.services.redis_service import blacklist_jti
                ttl = int(exp) - int(time.time())
                if ttl > 0:
                    await blacklist_jti(str(jti), ttl)
        except Exception:
            pass
    await session.commit()
    response.delete_cookie(settings.COOKIE_NAME, path=settings.COOKIE_PATH)
    return {"ok": True}


@router.get(
    "/me",
    response_model=UserOut,
    responses={
        401: {"model": ErrorOut, "description": "Missing or invalid bearer token"},
    },
)
async def me(user = Depends(get_current_user)):
    return user


@router.get(
    "/admin-check",
    responses={
        401: {"model": ErrorOut, "description": "Missing or invalid bearer token"},
        403: {"model": ErrorOut, "description": "Insufficient permission"},
    },
)
async def admin_check(user = Depends(require_permissions("admin:access"))):
    return {"ok": True, "role": user.role}


@router.get(
    "/sessions",
    response_model=list[SessionOut],
    responses={
        401: {"model": ErrorOut, "description": "Missing or invalid bearer token"},
    },
)
async def list_sessions(user=Depends(get_current_user), session: AsyncSession = Depends(get_session)):
    repo = SessionRepository(session)
    return await repo.list_active(user.id)


@router.delete(
    "/sessions/{session_id}",
    responses={
        400: {"model": ErrorOut, "description": "Invalid session id"},
        401: {"model": ErrorOut, "description": "Missing or invalid bearer token"},
        404: {"model": ErrorOut, "description": "Session not found"},
    },
)
async def revoke_session(session_id: str, user=Depends(get_current_user), session: AsyncSession = Depends(get_session)):
    repo = SessionRepository(session)
    try:
        session_uuid = uuid.UUID(session_id)
    except Exception:
        raise HTTPException(status_code=400, detail="Invalid session id")
    ok = await repo.revoke_by_id(user.id, session_uuid)
    if not ok:
        raise HTTPException(status_code=404, detail="Session not found")
    await session.commit()
    return {"ok": True}


@router.post(
    "/sessions/revoke-all",
    responses={
        401: {"model": ErrorOut, "description": "Missing or invalid bearer token"},
    },
)
async def revoke_all_sessions(user=Depends(get_current_user), session: AsyncSession = Depends(get_session)):
    user_repo = UserRepository(session)
    rt_repo = RefreshTokenRepository(session)
    repo = SessionRepository(session)
    await rt_repo.revoke_all_for_user(user.id)
    await repo.revoke_all(user.id)
    await user_repo.bump_token_version(user)
    await session.commit()
    return {"ok": True}
