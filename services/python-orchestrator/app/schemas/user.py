from pydantic import BaseModel, EmailStr
from typing import Optional
import uuid


class UserOut(BaseModel):
    id: uuid.UUID
    email: EmailStr
    full_name: Optional[str] = None
    role: str

    class Config:
        from_attributes = True
