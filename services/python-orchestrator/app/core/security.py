from passlib.context import CryptContext
from app.core.config import settings
from fastapi import Request
import hashlib

pwd_context = CryptContext(schemes=["bcrypt"], bcrypt__rounds=settings.BCRYPT_ROUNDS, deprecated="auto")


def hash_password(password: str) -> str:
    return pwd_context.hash(password)


def verify_password(plain_password: str, hashed_password: str) -> bool:
    return pwd_context.verify(plain_password, hashed_password)


def build_session_fingerprint(request: Request) -> str:
    client_ip = request.client.host if request.client else "unknown"
    header_fingerprint = (request.headers.get("x-device-fingerprint") or "").strip()
    user_agent = request.headers.get("user-agent", "unknown")
    accept_language = request.headers.get("accept-language", "")

    if header_fingerprint:
        raw = header_fingerprint
    else:
        raw = f"{client_ip}|{user_agent}|{accept_language}"

    return hashlib.sha256(raw.encode("utf-8")).hexdigest()
