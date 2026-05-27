from sqlalchemy import String, DateTime
from sqlalchemy.orm import Mapped, mapped_column
from sqlalchemy.dialects.postgresql import UUID
import uuid
from sqlalchemy import func
from typing import Optional
from app.models.base import Base
from datetime import datetime


class AuthAudit(Base):
    __tablename__ = "auth_audit"

    id: Mapped[uuid.UUID] = mapped_column(UUID(as_uuid=True), primary_key=True, default=uuid.uuid4)
    user_id: Mapped[Optional[uuid.UUID]] = mapped_column(UUID(as_uuid=True), nullable=True, index=True)
    event_type: Mapped[str] = mapped_column(String(64), nullable=False)
    ip_address: Mapped[Optional[str]] = mapped_column(String(64), nullable=True)
    device_info: Mapped[Optional[str]] = mapped_column(String(512), nullable=True)
    event_metadata: Mapped[Optional[str]] = mapped_column("metadata", String(2048), nullable=True)
    created_at: Mapped[Optional[datetime]] = mapped_column(DateTime(timezone=True), nullable=False, server_default=func.now())
