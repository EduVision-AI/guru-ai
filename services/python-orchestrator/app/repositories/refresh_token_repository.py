from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy import select, update
from app.models.refresh_token import RefreshToken
from typing import Optional
import uuid


class RefreshTokenRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def add(self, user_id: uuid.UUID, token_hash: str, expires_at, device_info: str | None = None, ip: str | None = None, fingerprint: str | None = None) -> RefreshToken:
        rt = RefreshToken(user_id=user_id, token_hash=token_hash, expires_at=expires_at, device_info=device_info, ip_address=ip, fingerprint=fingerprint)
        self.session.add(rt)
        await self.session.flush()
        return rt

    async def revoke_by_hash(self, token_hash: str) -> None:
        await self.session.execute(update(RefreshToken).where(RefreshToken.token_hash == token_hash).values(revoked=True))

    async def get_by_hash(self, token_hash: str) -> Optional[RefreshToken]:
        q = select(RefreshToken).where(RefreshToken.token_hash == token_hash)
        r = await self.session.execute(q)
        return r.scalars().first()

    async def get_for_update_by_hash(self, token_hash: str) -> Optional[RefreshToken]:
        q = select(RefreshToken).where(RefreshToken.token_hash == token_hash).with_for_update()
        r = await self.session.execute(q)
        return r.scalars().first()

    async def revoke_all_for_user(self, user_id: uuid.UUID) -> None:
        await self.session.execute(update(RefreshToken).where(RefreshToken.user_id == user_id).values(revoked=True))
