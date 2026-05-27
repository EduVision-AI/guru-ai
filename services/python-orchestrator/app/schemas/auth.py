from pydantic import BaseModel, EmailStr, ConfigDict, Field
from typing import Optional


class RegisterIn(BaseModel):
    email: EmailStr
    password: str
    full_name: Optional[str] = None

    model_config = ConfigDict(
        json_schema_extra={
            "example": {
                "email": "student@example.com",
                "password": "StrongPassword123!",
                "full_name": "Student Name",
            }
        }
    )


class LoginIn(BaseModel):
    email: EmailStr
    password: str

    model_config = ConfigDict(
        json_schema_extra={
            "example": {
                "email": "student@example.com",
                "password": "StrongPassword123!",
            }
        }
    )


class TokenOut(BaseModel):
    access_token: str = Field(..., description="JWT access token used as Bearer token in Swagger and API clients")
    token_type: str = Field(default="bearer", description="Token type returned by the auth service")

    model_config = ConfigDict(
        json_schema_extra={
            "example": {
                "access_token": "eyJhbGciOi...",
                "token_type": "bearer",
            }
        }
    )


class ErrorOut(BaseModel):
    detail: str = Field(..., description="Human-readable authentication or authorization error")

    model_config = ConfigDict(
        json_schema_extra={
            "example": {
                "detail": "Invalid credentials",
            }
        }
    )
