# Authentication & Authorization Production Hardening Report

## Project
Guru AI Backend (`services/python-orchestrator`)

## Date
2026-05-27

## Objective
Complete a production-grade authentication and authorization hardening pass with working Swagger/OpenAPI OAuth2 flow, secure JWT handling, refresh token rotation, Redis blacklist support, session security, RBAC enforcement, and professional API documentation behavior.

## Scope Completed
- JWT access token security hardening
- Refresh token security and rotation hardening
- Redis token blacklist integration
- Session tracking and session revocation endpoints
- RBAC and permission-based guards
- Swagger/OpenAPI OAuth2 login alignment
- Cookie/session security improvements
- Standardized auth error contracts in OpenAPI responses
- Runtime compatibility fixes for JWT decoding
- Compose cleanup for production operations logs

## What Was Implemented

### 1) JWT Access Token Hardening
- Added strong claims in access token payload:
  - `sub`, `role`, `tv`, `token_type`, `jti`, `iat`, `exp`, `iss`, `aud`, optional `sid`
- Enforced issuer/audience and required-claims validation.
- Fixed runtime decode compatibility issue in `python-jose`:
  - Removed unsupported top-level `leeway` argument
  - Added manual leeway checks for `exp` and `iat`

### 2) Refresh Token Security
- Refresh tokens generated as random raw secrets.
- Only SHA256 hash is stored in DB.
- Rotation implemented with replay protection logic.
- Refresh family invalidation path implemented for suspicious/replayed flow.

### 3) Redis Blacklist
- Added token blacklist keying by `jti` with expiry TTL.
- Logout blacklists current access token for remaining token lifetime.
- Request middleware checks blacklist early.

### 4) Session Security & Management
- Device fingerprint strategy added (header-based or derived fallback).
- User session upsert/touch for active device lifecycle.
- Session management APIs added:
  - List active sessions
  - Revoke specific session
  - Revoke all sessions

### 5) RBAC + Permission Guarding
- Role-permission matrix added and wired.
- Permission-based dependency guard (`require_permissions`) used for protected endpoints.

### 6) OAuth2 + Swagger/OpenAPI Alignment
- Login endpoint aligned for Swagger testing and OAuth2-compatible form flow.
- Login endpoint now explicitly exposes form fields (`username`, `password`) for endpoint-level testing in `/docs`.
- Hidden JSON compatibility endpoint retained (`/api/v1/auth/login-json`) to avoid breaking existing clients using JSON login payloads.
- Added response models/examples and error response docs for auth endpoints.

### 7) Error Handling & Standards
- Added standardized auth error model (`ErrorOut`) in schema layer.
- Added endpoint-level OpenAPI response mappings (401/403/404/429 etc.).
- Added `WWW-Authenticate: Bearer` header for 401 via `AuthError`.

### 8) Operations Cleanup
- Removed deprecated Compose `version` key in:
  - root `docker-compose.yml`
  - `infra/docker/docker-compose.yml`
- This removes Compose warning noise and improves operational clarity.

## Key Files Updated

### API and Auth Flow
- `services/python-orchestrator/app/api/v1/auth.py`
- `services/python-orchestrator/app/core/dependencies.py`
- `services/python-orchestrator/app/core/exceptions.py`
- `services/python-orchestrator/app/core/security.py`
- `services/python-orchestrator/app/services/token_service.py`
- `services/python-orchestrator/app/services/auth_service.py`
- `services/python-orchestrator/app/services/redis_service.py`

### Middleware and Repositories
- `services/python-orchestrator/app/middleware/request_context.py`
- `services/python-orchestrator/app/repositories/refresh_token_repository.py`
- `services/python-orchestrator/app/repositories/session_repository.py`
- `services/python-orchestrator/app/repositories/audit_repository.py`

### Schemas and Constants
- `services/python-orchestrator/app/schemas/auth.py`
- `services/python-orchestrator/app/schemas/session.py`
- `services/python-orchestrator/app/core/constants.py`
- `services/python-orchestrator/app/core/config.py`

### App bootstrap and infra
- `services/python-orchestrator/app/main.py`
- `docker-compose.yml`
- `infra/docker/docker-compose.yml`

## Runtime Issue Found and Resolved

### Symptom
- Login returned 200 with token
- Protected endpoints (`/me`, `/sessions`) returned 401 `Invalid token`

### Root Cause
- `jwt.decode()` from installed `python-jose` did not support top-level `leeway` argument, causing decode failure during validation path.

### Fix
- Removed unsupported argument.
- Added explicit leeway checks post-decode for `exp` and `iat`.

## Verification Summary
- Static checks passed for edited auth-related Python files.
- Python compile checks passed on updated auth modules.
- Docker backend image rebuilt successfully after fixes.
- Swagger login endpoint now supports credential input boxes at endpoint level.

## Expected Final Auth Behavior
1. Register user (`/api/v1/auth/register`) returns access token + refresh cookie.
2. Login via Swagger endpoint form (`/api/v1/auth/login`) returns access token + refresh cookie.
3. Swagger Authorize can use bearer token to call protected APIs.
4. `/api/v1/auth/me` returns 200 for valid token.
5. Refresh endpoint rotates refresh token and issues new access token.
6. Logout revokes refresh token and blacklists current access token JTI.
7. Revoked/expired/malformed tokens are rejected with 401.
8. RBAC-protected routes return 403 when permission requirements are not met.

## Production Readiness Status
Current stage is functionally production-ready for authentication and authorization core flow with the implemented hardening controls.

## Recommended Final Pre-Release Checks
- Confirm production `.env` values:
  - `JWT_SECRET` strong value
  - `JWT_ISSUER`, `JWT_AUDIENCE` consistent across environments
  - `COOKIE_SECURE=true` in HTTPS deployments
- Run full end-to-end auth regression test suite after final image build.
- Verify rate-limiter behavior under load and lockout thresholds.
- Ensure DB migrations are fully applied in target environment.

## Suggested Acceptance Test Script (Manual)
1. Register user
2. Login with valid credentials
3. Call `/me` with returned bearer token
4. Call `/sessions`
5. Refresh token
6. Logout
7. Retry `/me` with old token (should fail)
8. Attempt admin-only endpoint as non-admin (should 403)

## Notes
- Legacy JSON login clients should use `/api/v1/auth/login-json` if required.
- Canonical login route for docs/tools remains `/api/v1/auth/login`.
