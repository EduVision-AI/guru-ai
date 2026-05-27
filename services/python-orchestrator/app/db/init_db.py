from app.db.postgres import engine
from app.models.base import Base
import asyncio


async def init_models() -> None:
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)


def run() -> None:
    asyncio.run(init_models())


if __name__ == "__main__":
    run()
