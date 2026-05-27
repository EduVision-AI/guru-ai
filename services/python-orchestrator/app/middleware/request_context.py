from __future__ import annotations

from starlette.middleware.base import BaseHTTPMiddleware
from starlette.requests import Request
from starlette.responses import Response
from app.core.exceptions import AuthError
from app.services.redis_service import is_jti_blacklisted
from app.services.token_service import decode_access_token
from uuid import uuid4


class RequestContextMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next):
        request_id = request.headers.get("x-request-id") or str(uuid4())
        request.state.request_id = request_id
        request.state.access_token_payload = None
        request.state.access_token_error = None

        auth_header = request.headers.get("authorization")
        if auth_header and auth_header.lower().startswith("bearer "):
            token = auth_header.split(" ", 1)[1].strip()
            try:
                payload = decode_access_token(token)
                jti = payload.get("jti")
                if jti and await is_jti_blacklisted(str(jti)):
                    request.state.access_token_error = AuthError("Token revoked")
                else:
                    request.state.access_token_payload = payload
            except Exception:
                request.state.access_token_error = AuthError("Invalid token")

        response: Response = await call_next(request)
        response.headers["X-Request-ID"] = request_id
        return response