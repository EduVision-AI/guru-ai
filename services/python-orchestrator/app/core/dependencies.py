from fastapi import Depends, Request, Security
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from typing import AsyncGenerator

from app.services.token_service import decode_access_token
from app.services.redis_service import get_redis_client, is_jti_blacklisted
from app.db.postgres import AsyncSessionLocal
from app.repositories.user_repository import UserRepository

from sqlalchemy.ext.asyncio import AsyncSession

from app.models.user import User
from app.core.exceptions import AuthError, ForbiddenError
from app.core.constants import ROLE_PERMISSIONS

import uuid


bearer_scheme = HTTPBearer(auto_error=False)


async def get_session() -> AsyncGenerator[AsyncSession, None]:
    async with AsyncSessionLocal() as s:
        yield s


async def get_redis():
    return get_redis_client()


async def get_current_user(
    request: Request,
    credentials: HTTPAuthorizationCredentials | None = Security(bearer_scheme),
    session: AsyncSession = Depends(get_session),
) -> User:

    if getattr(request.state, "access_token_error", None):
        raise request.state.access_token_error

    token = None

    if credentials and credentials.scheme.lower() == "bearer":
        token = credentials.credentials
    else:
        auth = request.headers.get("authorization")

        if auth and auth.lower().startswith("bearer "):
            token = auth.split(" ", 1)[1]

    if not token:
        raise AuthError("Missing authorization header")

    try:
        payload = (
            getattr(request.state, "access_token_payload", None)
            or decode_access_token(token)
        )

    except Exception:
        raise AuthError("Invalid token")

    jti = payload.get("jti")

    if jti:
        if await is_jti_blacklisted(str(jti)):
            raise AuthError("Token revoked")

    user_id = payload.get("sub")

    if not user_id:
        raise AuthError("Invalid token")

    try:
        user_uuid = uuid.UUID(str(user_id))

    except ValueError:
        raise AuthError("Invalid token")

    repo = UserRepository(session)

    user = await repo.get_by_id(user_uuid)

    if not user or not user.is_active:
        raise AuthError("User inactive or not found")

    tv = payload.get("tv")

    if tv is None or int(tv) != int(user.token_version):
        raise AuthError("Token invalidated")

    if payload.get("token_type") != "access":
        raise AuthError("Invalid token type")

    return user


def require_roles(*roles: str):

    async def _require(user=Depends(get_current_user)):

        if user.role not in roles:
            raise ForbiddenError("Insufficient role")

        return user

    return _require


def require_permissions(*permissions: str):

    async def _require(user=Depends(get_current_user)):

        allowed = ROLE_PERMISSIONS.get(user.role, set())

        if "*" in allowed or all(
            permission in allowed for permission in permissions
        ):
            return user

        raise ForbiddenError("Insufficient permission")

    return _require