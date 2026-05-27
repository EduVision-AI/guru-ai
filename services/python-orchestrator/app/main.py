from fastapi import FastAPI, HTTPException
from sqlalchemy import text
from fastapi.middleware.cors import CORSMiddleware
from slowapi import Limiter, _rate_limit_exceeded_handler
from slowapi.middleware import SlowAPIMiddleware
from app.db.postgres import engine
from app.api.v1 import auth as auth_router
from app.core.config import settings
from app.middleware.request_context import RequestContextMiddleware

app = FastAPI(title="Guru AI Backend", version="1.0.0")

# CORS
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# rate limiter
limiter = Limiter(key_func=lambda request: request.client.host if request.client else "unknown")
app.state.limiter = limiter
app.add_exception_handler(429, _rate_limit_exceeded_handler)
app.add_middleware(SlowAPIMiddleware)
app.add_middleware(RequestContextMiddleware)

app.include_router(auth_router.router)


@app.get("/")
async def root():
    return {"message": "Guru AI Backend Running"}


@app.get("/db-test")
async def db_test():
    try:
        async with engine.begin() as conn:
            await conn.execute(text("SELECT 1"))
    except Exception as exc:
        raise HTTPException(status_code=503, detail=f"database unavailable: {exc}") from exc

    return {"database": "connected"}