from app.repositories.user_repository import UserRepository
from app.repositories.refresh_token_repository import RefreshTokenRepository
from app.repositories.audit_repository import AuditRepository
from app.repositories.session_repository import SessionRepository
from app.services.token_service import create_access_token, create_refresh_token
from app.core.constants import AuditEvent
from app.core.config import settings
from app.core.security import hash_password, verify_password
from datetime import datetime, timedelta, timezone
from typing import Optional
import logging


logger = logging.getLogger(__name__)


class AuthService:
    def __init__(
        self,
        user_repo: UserRepository,
        rt_repo: RefreshTokenRepository,
        audit_repo: AuditRepository,
        session_repo: SessionRepository,
    ):
        self.user_repo = user_repo
        self.rt_repo = rt_repo
        self.audit_repo = audit_repo
        self.session_repo = session_repo

    async def register(
        self,
        email: str,
        password: str,
        full_name: Optional[str] = None,
        role: str = "student",
        fingerprint: str | None = None,
        ip_address: str | None = None,
        user_agent: str | None = None,
        request_id: str | None = None,
    ) -> dict:
        pw_hash = hash_password(password)
        user = await self.user_repo.create(email=email, password_hash=pw_hash, full_name=full_name, role=role)
        session = None
        if fingerprint:
            session = await self.session_repo.upsert_active_session(user.id, fingerprint, ip_address, user_agent)
        await self.audit_repo.log(
            user.id,
            AuditEvent.register.value,
            ip=ip_address,
            device_info=user_agent,
            event_metadata=request_id,
        )

        access_token, payload = create_access_token(str(user.id), user.role, user.token_version, str(session.id) if session else None)
        raw_refresh, hash_val = create_refresh_token()
        expires_at = datetime.now(timezone.utc) + timedelta(days=settings.REFRESH_TOKEN_EXPIRE_DAYS)
        await self.rt_repo.add(user.id, hash_val, expires_at, device_info=user_agent, ip=ip_address, fingerprint=fingerprint)

        return {"access_token": access_token, "refresh_token": raw_refresh, "user": user}

    async def authenticate(self, user, password: str) -> bool:
        return verify_password(password, user.password_hash)

    async def create_token_pair_for_user(
        self,
        user,
        fingerprint: str | None = None,
        ip_address: str | None = None,
        user_agent: str | None = None,
        request_id: str | None = None,
    ) -> dict:
        session = None
        if fingerprint:
            session = await self.session_repo.upsert_active_session(user.id, fingerprint, ip_address, user_agent)
        access_token, payload = create_access_token(str(user.id), user.role, user.token_version, str(session.id) if session else None)
        raw_refresh, hash_val = create_refresh_token()
        expires_at = datetime.now(timezone.utc) + timedelta(days=settings.REFRESH_TOKEN_EXPIRE_DAYS)
        await self.rt_repo.add(user.id, hash_val, expires_at, device_info=user_agent, ip=ip_address, fingerprint=fingerprint)
        await self.audit_repo.log(user.id, AuditEvent.login.value, ip=ip_address, device_info=user_agent, event_metadata=request_id)
        logger.info("auth_login", extra={"user_id": str(user.id), "request_id": request_id, "ip": ip_address})
        return {"access_token": access_token, "refresh_token": raw_refresh}

    async def rotate_refresh(
        self,
        stored_token,
        ip: Optional[str] = None,
        device_info: Optional[str] = None,
        fingerprint: str | None = None,
    ):
        if stored_token.revoked:
            await self._invalidate_refresh_family(stored_token.user_id, ip=ip, device_info=device_info)
            raise ValueError("refresh token replay detected")

        locked = await self.rt_repo.get_for_update_by_hash(stored_token.token_hash)
        if not locked or locked.revoked:
            await self._invalidate_refresh_family(stored_token.user_id, ip=ip, device_info=device_info)
            raise ValueError("refresh token replay detected")

        await self.rt_repo.revoke_by_hash(locked.token_hash)
        raw_new, hashed_new = create_refresh_token()
        expires_at = datetime.now(timezone.utc) + timedelta(days=settings.REFRESH_TOKEN_EXPIRE_DAYS)
        await self.rt_repo.add(stored_token.user_id, hashed_new, expires_at, device_info=device_info, ip=ip, fingerprint=fingerprint)
        if fingerprint:
            await self.session_repo.touch_by_fingerprint(stored_token.user_id, fingerprint)
        await self.audit_repo.log(stored_token.user_id, AuditEvent.token_refresh.value)
        return raw_new

    async def _invalidate_refresh_family(self, user_id, ip: str | None = None, device_info: str | None = None) -> None:
        await self.rt_repo.revoke_all_for_user(user_id)
        user = await self.user_repo.get_by_id(user_id)
        if user:
            await self.user_repo.bump_token_version(user)
        await self.session_repo.revoke_all(user_id)
        await self.audit_repo.log(
            user_id,
            AuditEvent.suspicious_activity.value,
            ip=ip,
            device_info=device_info,
            event_metadata="refresh_replay_detected",
        )
