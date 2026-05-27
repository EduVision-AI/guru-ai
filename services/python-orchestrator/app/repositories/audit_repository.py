from sqlalchemy.ext.asyncio import AsyncSession
from app.models.auth_audit import AuthAudit
from typing import Optional


class AuditRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def log(self, user_id: Optional[str], event_type: str, ip: Optional[str] = None, device_info: Optional[str] = None, event_metadata: Optional[str] = None) -> None:
        entry = AuthAudit(user_id=user_id, event_type=event_type, ip_address=ip, device_info=device_info, event_metadata=event_metadata)
        self.session.add(entry)
        await self.session.flush()
