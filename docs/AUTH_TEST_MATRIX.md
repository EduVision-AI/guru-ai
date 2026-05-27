# Authentication Test Matrix

## Purpose
This document provides a QA handoff matrix for validating the authentication and authorization system end-to-end.

## Environment
- Base URL: `http://127.0.0.1:8000`
- Docs URL: `http://127.0.0.1:8000/docs`
- Service: `backend` via Docker Compose

## Preconditions
- Backend, Postgres, and Redis are running.
- Latest auth changes are deployed.
- Test users are available:
  - Student user (non-admin)
  - Admin user

## Test Data
- Student email: `student@example.com`
- Student password: `StrongPassword123!`
- Admin email: `admin@example.com`
- Admin password: `AdminStrongPassword123!`

## Execution Rules
- Run tests in order where dependencies exist.
- Capture actual status code, response body, and headers.
- Mark each case as `PASS` or `FAIL`.

## Matrix

| ID | Area | Endpoint | Method | Input | Expected Status | Expected Result |
|---|---|---|---|---|---|---|
| AUTH-001 | Health | `/` | GET | none | 200 | Service running message |
| AUTH-002 | Health | `/db-test` | GET | none | 200 | Database connected |
| AUTH-003 | Register | `/api/v1/auth/register` | POST | valid JSON payload | 200 | `access_token` + `token_type=bearer`, refresh cookie set |
| AUTH-004 | Register | `/api/v1/auth/register` | POST | duplicate email | 400 | `detail=Email already registered` |
| AUTH-005 | Login (form) | `/api/v1/auth/login` | POST | form `username/password` valid | 200 | token issued, refresh cookie set |
| AUTH-006 | Login (form) | `/api/v1/auth/login` | POST | wrong password | 400 | `detail=Invalid credentials` |
| AUTH-007 | Login (JSON legacy) | `/api/v1/auth/login-json` | POST | valid JSON login | 200 | token issued for legacy clients |
| AUTH-008 | Protected route | `/api/v1/auth/me` | GET | valid bearer token | 200 | current user object |
| AUTH-009 | Protected route | `/api/v1/auth/me` | GET | missing bearer token | 401 | unauthorized response |
| AUTH-010 | Protected route | `/api/v1/auth/me` | GET | malformed bearer token | 401 | `detail=Invalid token` |
| AUTH-011 | Token expiry | `/api/v1/auth/me` | GET | expired token | 401 | expired/invalid token response |
| AUTH-012 | Sessions list | `/api/v1/auth/sessions` | GET | valid bearer token | 200 | list of active sessions |
| AUTH-013 | Session revoke invalid id | `/api/v1/auth/sessions/{session_id}` | DELETE | non-UUID path | 400 | `detail=Invalid session id` |
| AUTH-014 | Session revoke missing | `/api/v1/auth/sessions/{session_id}` | DELETE | valid UUID not owned/found | 404 | `detail=Session not found` |
| AUTH-015 | Session revoke all | `/api/v1/auth/sessions/revoke-all` | POST | valid bearer token | 200 | `ok=true`, sessions revoked |
| AUTH-016 | Refresh success | `/api/v1/auth/refresh` | POST | valid refresh cookie | 200 | new access token, cookie rotated |
| AUTH-017 | Refresh invalid cookie | `/api/v1/auth/refresh` | POST | invalid refresh cookie | 401 | invalid refresh token response |
| AUTH-018 | Logout success | `/api/v1/auth/logout` | POST | valid bearer + refresh cookie | 200 | `ok=true`, refresh revoked, access token blacklisted |
| AUTH-019 | Blacklist effect | `/api/v1/auth/me` | GET | token used after logout | 401 | token revoked/invalid response |
| AUTH-020 | RBAC deny | `/api/v1/auth/admin-check` | GET | student bearer token | 403 | insufficient permission |
| AUTH-021 | RBAC allow | `/api/v1/auth/admin-check` | GET | admin bearer token | 200 | `ok=true` |
| AUTH-022 | Swagger OAuth | `/docs` + Authorize | UI | valid username/password | Success | auth popup succeeds, bearer usable |
| AUTH-023 | Swagger protected call | `/api/v1/auth/me` from docs | UI | authorized session | 200 | endpoint works in docs |
| AUTH-024 | Header standards | any 401 route | request without/invalid token | 401 | includes `WWW-Authenticate: Bearer` |

## Sample Requests

### Register
```bash
curl -X POST "http://127.0.0.1:8000/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email":"student@example.com","password":"StrongPassword123!","full_name":"Student Name"}'
```

### Login (OAuth2 form)
```bash
curl -X POST "http://127.0.0.1:8000/api/v1/auth/login" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=student@example.com&password=StrongPassword123!"
```

### /me with bearer token
```bash
curl -X GET "http://127.0.0.1:8000/api/v1/auth/me" \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

## Swagger-Specific Checklist
- `/api/v1/auth/login` shows credential input fields.
- Authorize popup accepts credentials and returns success.
- After authorization, Swagger sends `Authorization: Bearer <token>` header automatically.
- Protected endpoint examples in docs should execute without manual header hacks.

## Defect Logging Template
- Test ID:
- Build/Commit:
- Environment:
- Request:
- Actual Status/Body:
- Expected Status/Body:
- Logs/Trace ID:
- Severity:
- Owner:

## Exit Criteria
Release can proceed when:
- All P0/P1 auth test cases pass.
- No critical/high security issues remain open.
- Swagger OAuth flow is stable for manual QA and API consumers.
- Rollback path is validated.
