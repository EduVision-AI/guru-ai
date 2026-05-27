import redis.asyncio as redis
from app.core.config import settings

_redis: redis.Redis | None = None


def get_redis_client() -> redis.Redis:
    global _redis
    if _redis is None:
        _redis = redis.from_url(settings.REDIS_URL, decode_responses=True)
    return _redis


async def blacklist_jti(jti: str, expires_seconds: int) -> None:
    if expires_seconds <= 0:
        return
    r = get_redis_client()
    await r.set(f"blacklist:{jti}", "1", ex=expires_seconds)


async def is_jti_blacklisted(jti: str) -> bool:
    r = get_redis_client()
    val = await r.get(f"blacklist:{jti}")
    return val is not None


def get_blacklist_key(jti: str) -> str:
    return f"blacklist:{jti}"
