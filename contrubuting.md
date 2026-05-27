# Contributing Guidelines

## Branch Rules

Never push directly to main.

Use:
- feat/*
- fix/*
- devops/*
- security/*

branches only.

---

## Commit Format

Examples:

feat(auth): add JWT middleware

fix(chat): fix websocket reconnect issue

---

## Pull Request Rules

- Minimum 1 review required
- No direct merge to main
- Must pass linting

---

## Coding Standards

### Frontend
- TypeScript strict mode
- Reusable components
- ESLint + Prettier

### Backend
- FastAPI async APIs
- Modular structure
- Environment variables only

---

## Security

- Never commit secrets
- Never expose API keys
- Use .env files

---

## Team Communication

Daily standup required.