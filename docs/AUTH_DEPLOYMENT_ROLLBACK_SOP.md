# Auth Deployment, Verification, and Rollback SOP

## Purpose
This SOP provides a production handover runbook for the authentication and authorization system in Guru AI backend.

## Scope
Covers deployment, health checks, auth validation, rollback, and incident triage for:
- JWT access tokens
- Refresh token rotation
- Redis blacklist
- Session management
- RBAC-protected endpoints
- Swagger OAuth2 login flow

## Service and Paths
- Backend service: `backend` (Docker Compose)
- API base URL: `http://127.0.0.1:8000`
- Swagger docs: `/docs`
- OpenAPI spec: `/openapi.json`

## Preconditions
- Docker Desktop running
- Required env configured in `services/python-orchestrator/.env`
- PostgreSQL and Redis healthy
- Latest code pulled and merged

## Required Environment Variables
- `JWT_SECRET`
- `JWT_ALGORITHM` (default `HS256`)
- `JWT_ISSUER`
- `JWT_AUDIENCE`
- `JWT_LEEWAY_SECONDS`
- `ACCESS_TOKEN_EXPIRE_MINUTES`
- `REFRESH_TOKEN_EXPIRE_DAYS`
- `COOKIE_SECURE` (must be `true` in HTTPS production)
- `COOKIE_HTTP_ONLY`
- `COOKIE_SAMESITE`
- `COOKIE_PATH`

## Deployment Runbook
1. Pull latest code and confirm branch/tag.
2. Build backend image.
3. Start backend with dependencies.
4. Confirm service and health endpoints.
5. Execute auth smoke tests.

### Commands
```bash
docker compose build backend
docker compose up -d backend
docker compose ps
docker compose logs -f backend
```

### Pre-deploy checklist (run before building)

- Confirm `.env` exists at `python-orchestrator/.env` and contains required auth variables.
- Run database migrations (alembic) if any schema changes:

```bash
# from repo root
cd python-orchestrator
alembic upgrade head
cd -
```

- Verify CI build artifact or tag (if using image tags): `registry/guru-ai/backend:<tag>`

### Build & deploy (example using local compose)

```bash
# rebuild locally
docker compose build --pull backend
docker compose up -d backend
docker compose logs -f backend
```

If using pinned image tags in production, update the image tag in your deployment manifest or CI pipeline and roll out using your orchestrator (Kubernetes/ACR/other).

## Post-Deploy Verification

### A) Basic Service Health
```bash
curl -s http://127.0.0.1:8000/
curl -s http://127.0.0.1:8000/db-test
curl -s http://127.0.0.1:8000/openapi.json
```

Expected:
- `/` returns running message
- `/db-test` returns connected
- `/openapi.json` returns valid schema

### B) Auth Functional Smoke
1. Register a user using `/api/v1/auth/register`.
2. Login via `/api/v1/auth/login` (form fields `username`, `password`).
3. Use returned bearer token on `/api/v1/auth/me`.
4. Validate `/api/v1/auth/sessions` returns active session list.
5. Call `/api/v1/auth/refresh` and verify token rotation.
6. Call `/api/v1/auth/logout` and confirm old token fails on protected route.
7. Verify RBAC route `/api/v1/auth/admin-check`:
   - non-admin user => `403`
   - admin user => `200`

Below are concrete curl examples (adjust host/ports as needed):

```bash
# 1) Register
curl -sS -X POST http://127.0.0.1:8000/api/v1/auth/register \
   -H 'Content-Type: application/json' \
   -d '{"email":"qa+user@example.com","password":"P@ssw0rd"}' | jq .

# 2) Login (form) -> returns JSON {access_token, token_type}
curl -sS -X POST http://127.0.0.1:8000/api/v1/auth/login \
   -H 'Content-Type: application/x-www-form-urlencoded' \
   -d 'username=qa%2Buser%40example.com&password=P%40ssw0rd' | jq .

# Capture token and call /me (bash example)
TOKEN=$(curl -sS -X POST http://127.0.0.1:8000/api/v1/auth/login \
   -H 'Content-Type: application/x-www-form-urlencoded' \
   -d 'username=qa%2Buser%40example.com&password=P%40ssw0rd' | jq -r .access_token)

curl -sS -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8000/api/v1/auth/me | jq .

# 3) Verify sessions list (uses bearer token)
curl -sS -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8000/api/v1/auth/sessions | jq .

# 4) Trigger refresh (refresh token is returned in httpOnly cookie by default).
# Example using HTTPie (browser flow) or use a test client that preserves cookies.
```

### C) Swagger Validation
1. Open `/docs`.
2. Execute `/api/v1/auth/login` with form fields.
3. Click `Authorize` and paste bearer token if needed.
4. Execute `/api/v1/auth/me`.

Expected:
- No `422` on login form flow
- No false `Invalid token` for fresh token
- Protected endpoint returns `200` for valid bearer

Tip: If `/me` returns `401` immediately after a successful login, verify the access token
decode stack trace in the backend logs — common issues are:

- `TypeError: decode() got an unexpected keyword argument 'leeway'` — indicates `python-jose` version mismatch; the codebase performs manual leeway checks to avoid this in the released image.
- `Invalid token` because `iss`/`aud` mismatch — confirm `JWT_ISSUER`/`JWT_AUDIENCE` match values used to sign tokens.

## Security Acceptance Criteria
- 401 responses include `WWW-Authenticate: Bearer`
- Access tokens validated for `iss`, `aud`, `exp`, `iat`, `jti`, `token_type`
- Refresh token raw value not stored in DB (only hash stored)
- Logout blacklists current access token JTI with remaining TTL
- Session revoke-all invalidates refresh family and session state
- Permission checks enforced for protected actions

## Rollback Runbook
Use rollback if any release blocker appears (auth outage, 5xx spike, invalid token wave, refresh failure).

### Option 1: Fast container rollback (previous known good image)
1. Pin backend image to previous stable tag.
2. Restart backend.
3. Re-run smoke tests.

```bash
# Example: update compose image tag to previous stable release
docker compose pull backend
docker compose up -d backend
docker compose logs -f backend
```

Notes:
- If using a remote registry, ensure the stable image tag is present and accessible.
- For minimal disruption, start the stable image with `--no-deps` if dependencies are unchanged:

```bash
docker compose up -d --no-deps backend
```

### Option 2: Git rollback + rebuild
1. Checkout previous stable commit/tag.
2. Rebuild backend image.
3. Start backend and verify auth smoke tests.

```bash
git checkout <stable-tag-or-commit>
docker compose build backend
docker compose up -d backend
```

### Option 3: Emergency feature toggle (if available)
- If the deployment included a feature flag to disable new auth behavior, flip the flag in your feature-flag system and restart the service if necessary. This provides faster rollback of behavior without a full image rollback.

## Incident Triage Guide

### Symptom: Login 200 but `/me` returns 401 `Invalid token`
Check:
- JWT decode compatibility/runtime package version
- `JWT_ISSUER` and `JWT_AUDIENCE` mismatch
- token clock skew and `JWT_LEEWAY_SECONDS`
- Authorization header format: `Bearer <token>`

Quick debug commands:

```bash
# Inspect backend logs for stack traces
docker compose logs backend --since 5m | tail -n 200

# Check python-jose version inside container
docker compose exec backend pip show python-jose || docker compose exec backend pip freeze | grep python-jose

# Manually decode token (for debugging only; use same algorithm/secret)
python - <<PY
from jose import jwt
token = 'PASTE_TOKEN'
print(jwt.get_unverified_claims(token))
PY
```

### Symptom: Swagger login works but authorize flow fails
Check:
- `/api/v1/auth/login` accepts form fields (`username`, `password`)
- Browser cache stale schema (hard refresh `/docs`)
- OpenAPI spec references current auth schema

### Symptom: Refresh fails unexpectedly
Check:
- Refresh cookie present
- refresh token not expired/revoked
- DB transaction and token rotation state
- Redis availability and blacklist checks

### Symptom: Frequent lockouts
Check:
- failed login threshold policy
- rate limit configuration
- bot traffic pattern

## Ownership and Handover
- Backend owner: Auth/API maintainer
- Infra owner: DevOps/on-call
- Security owner: AppSec reviewer

Add the following to release notes when handing off to on-call:

- Release tag/commit
- Deployed image digest (sha)
- Time window for monitored rollback (e.g., 30 minutes post-deploy)
- Contact on-call and escalation matrix

## Release Sign-off Checklist
- [ ] Build successful
- [ ] Services healthy
- [ ] Auth smoke tests pass
- [ ] Swagger flow pass
- [ ] RBAC checks pass
- [ ] Logout + blacklist pass
- [ ] Rollback path validated
- [ ] Logs and alerts monitored for 30 minutes

Minimum monitoring to run for post-deploy: 30 minutes (prefer 1h during major releases).

Add monitoring queries to watch (examples for Prometheus/Kusto):

- Auth 5xx rate > 1% over 5m
- `/api/v1/auth/refresh` failure rate > 2% over 5m
- Spike in 401s for valid clients (compare to baseline)

If any threshold is exceeded, initiate rollback runbook immediately and open an incident ticket.

## Notes
- Keep `/api/v1/auth/login` as canonical login route for docs/tools.
- Keep `/api/v1/auth/login-json` only for legacy client compatibility.
- Prefer HTTPS in production and set `COOKIE_SECURE=true`.

## Postmortem & Forensics Checklist (collect before any rollback changes)

1. Preserve logs and artifacts (compress and attach to incident):

```bash
docker compose logs backend --since '1h' > /tmp/backend-logs.post-deploy.log
```

2. Dump recent auth audit rows (example SQL, adapt to your schema):

```sql
-- run from psql connected to production DB
SELECT * FROM audit_events WHERE created_at > now() - interval '1 hour' ORDER BY created_at DESC LIMIT 200;
SELECT * FROM refresh_tokens WHERE revoked = false AND created_at > now() - interval '1 hour' LIMIT 200;
```

3. Export failing request traces (X-Request-ID headers) from logs and APM.
4. Snapshot Redis keys related to blacklist and sessions:

```bash
docker compose exec redis redis-cli --scan --pattern 'blacklist:*' | xargs -r -n1 redis-cli TTL
```

5. If token decode error observed, capture `pip freeze` from the running image and compare to expected `requirements.txt` shipped with image.

6. Document timeline, actions taken, and final resolution in incident ticket.

---

If you'd like, I can also add a small `auth-smoke-test.sh` script into `scripts/` that automates the curl sequence above and returns non-zero on failure. Want me to add that now?
