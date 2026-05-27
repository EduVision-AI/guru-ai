from fastapi import HTTPException

from app.services.redis_service import get_redis_client


async def enforce_rate_limit(scope: str, limit: int, window_seconds: int, identifier: str) -> None:
    redis = get_redis_client()
    key = f"rate:{scope}:{identifier}"
    count = await redis.incr(key)
    if count == 1:
        await redis.expire(key, window_seconds)

    if count > limit:
        raise HTTPException(status_code=429, detail="Rate limit exceeded")