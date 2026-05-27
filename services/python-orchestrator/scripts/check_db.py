import os
import asyncio
import asyncpg


async def main():
    url = os.environ.get("DATABASE_URL", "postgresql://guru:guru@localhost:5432/guru_ai")
    # asyncpg expects sync driver URL
    if url.startswith("postgresql+asyncpg://"):
        url = url.replace("postgresql+asyncpg://", "postgresql://")
    conn = await asyncpg.connect(dsn=url)
    rows = await conn.fetch("SELECT tablename FROM pg_tables WHERE schemaname='public';")
    print("tables:")
    for r in rows:
        print(r[0])
    await conn.close()


if __name__ == '__main__':
    asyncio.run(main())
