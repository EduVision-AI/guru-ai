from __future__ import annotations

from pydantic import BaseModel
from typing import Optional
import uuid
from datetime import datetime


class SessionOut(BaseModel):
    id: uuid.UUID
    user_id: uuid.UUID
    device_fingerprint: Optional[str] = None
    ip_address: Optional[str] = None
    user_agent: Optional[str] = None
    is_active: bool
    last_active: Optional[datetime] = None
    created_at: Optional[datetime] = None

    class Config:
        from_attributes = True