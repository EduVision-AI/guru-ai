from __future__ import annotations

from datetime import datetime, timezone
import uuid

from sqlalchemy import select, update
from sqlalchemy.ext.asyncio import AsyncSession

from app.models.user_session import UserSession


class SessionRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def upsert_active_session(
        self,
        user_id: uuid.UUID,
        fingerprint: str,
        ip_address: str | None = None,
        user_agent: str | None = None,
    ) -> UserSession:
        now = datetime.now(timezone.utc)
        await self.session.execute(
            update(UserSession)
            .where(UserSession.user_id == user_id, UserSession.device_fingerprint == fingerprint)
            .values(is_active=True, ip_address=ip_address, user_agent=user_agent, last_active=now)
        )

        q = select(UserSession).where(
            UserSession.user_id == user_id,
            UserSession.device_fingerprint == fingerprint,
        )
        result = await self.session.execute(q)
        existing = result.scalars().first()
        if existing:
            return existing

        session = UserSession(
            user_id=user_id,
            device_fingerprint=fingerprint,
            ip_address=ip_address,
            user_agent=user_agent,
            is_active=True,
            last_active=now,
        )
        self.session.add(session)
        await self.session.flush()
        return session

    async def list_active(self, user_id: uuid.UUID) -> list[UserSession]:
        q = select(UserSession).where(UserSession.user_id == user_id, UserSession.is_active.is_(True))
        r = await self.session.execute(q)
        return list(r.scalars().all())

    async def revoke_by_id(self, user_id: uuid.UUID, session_id: uuid.UUID) -> bool:
        result = await self.session.execute(
            update(UserSession)
            .where(UserSession.id == session_id, UserSession.user_id == user_id)
            .values(is_active=False, last_active=datetime.now(timezone.utc))
        )
        return bool(result.rowcount)

    async def revoke_all(self, user_id: uuid.UUID) -> None:
        await self.session.execute(
            update(UserSession)
            .where(UserSession.user_id == user_id)
            .values(is_active=False, last_active=datetime.now(timezone.utc))
        )

    async def touch_by_fingerprint(self, user_id: uuid.UUID, fingerprint: str) -> None:
        await self.session.execute(
            update(UserSession)
            .where(UserSession.user_id == user_id, UserSession.device_fingerprint == fingerprint)
            .values(last_active=datetime.now(timezone.utc), is_active=True)
        )