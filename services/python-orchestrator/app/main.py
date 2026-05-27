from fastapi import FastAPI, HTTPException
from sqlalchemy import text

from app.db.postgres import engine

app = FastAPI(title="Guru AI Backend", version="1.0.0")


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