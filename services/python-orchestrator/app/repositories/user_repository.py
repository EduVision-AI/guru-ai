from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy import select, update
from app.models.user import User
from typing import Optional
import uuid
from datetime import datetime


class UserRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def create(self, email: str, password_hash: str, full_name: Optional[str] = None, role: str = "student") -> User:
        user = User(email=email, password_hash=password_hash, full_name=full_name, role=role)
        self.session.add(user)
        await self.session.flush()
        return user

    async def get_by_email(self, email: str) -> Optional[User]:
        q = select(User).where(User.email == email, User.deleted_at.is_(None))
        r = await self.session.execute(q)
        return r.scalars().first()

    async def get_by_id(self, user_id: uuid.UUID) -> Optional[User]:
        q = select(User).where(User.id == user_id, User.deleted_at.is_(None))
        r = await self.session.execute(q)
        return r.scalars().first()

    async def increment_failed(self, user: User) -> None:
        await self.session.execute(update(User).where(User.id == user.id).values(failed_login_attempts=User.failed_login_attempts + 1))

    async def reset_failed(self, user: User) -> None:
        await self.session.execute(update(User).where(User.id == user.id).values(failed_login_attempts=0))

    async def bump_token_version(self, user: User) -> None:
        await self.session.execute(update(User).where(User.id == user.id).values(token_version=User.token_version + 1))

    async def set_locked_until(self, user: User, until: Optional[datetime]) -> None:
        await self.session.execute(update(User).where(User.id == user.id).values(locked_until=until))

    async def set_last_login_at(self, user: User, when: Optional[datetime]) -> None:
        await self.session.execute(update(User).where(User.id == user.id).values(last_login_at=when))
