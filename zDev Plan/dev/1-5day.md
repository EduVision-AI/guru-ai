# Days 1-5

Phase 1 / Sprint 1A: Project kickoff and repo governance.

## Status Audit

This block is documented, but the repository does not currently contain completion evidence for the Day 1-5 outputs. No signed scope note, kickoff pack, environment checklist, branch policy draft, or `.env.example` was found in the workspace during this review.

### What is already defined
- Scope and governance objectives.
- Ownership model for PM, Backend, DevOps, and Security.
- Required Day 1-5 outputs.
- The next block dependency on Sprint 1B.

### What is still left to do
- Freeze scope in a signed kickoff note.
- Confirm service boundaries and backend/API inventory.
- Publish branch, label, and review rules.
- Verify local toolchain and environment bootstrap.
- Record the kickoff pack and unblock Sprint 1B.

## Objective
Freeze scope, map the approved documentation, define ownership, and establish the baseline task board and environment rules.

## Work in Scope
- Read the approved zDev Plan docs.
- Confirm repo structure and service boundaries.
- Define issue labels, ownership, and review rules.
- Validate local toolchain: Node, Python, Go, Docker.
- Capture the first backend/API surfaces that Sprint 1B will scaffold.

## APIs / Subsystems
- Planning and repo governance.
- Architecture inventory.
- Environment bootstrap.
- Access and branch policy.
- Go gateway service surface.
- FastAPI auth service surface.
- Shared configuration and runtime bootstrap.

## Setup
- Confirm workspace root and repo path.
- Review PROJECT_PACKAGE_SUMMARY and PRODUCTION_PLAN docs.
- Create baseline backlog and sprint board.
- Capture required env vars in .env.example only.
- Record the first-pass service inventory for the backend and platform owners.

## Backend and API Surfaces to Prepare
These are the surfaces Day 1-5 should identify and prepare for Day 6-10, not fully implement.

- Go gateway: auth boundary, request routing, rate limiting, health checks.
- FastAPI auth service: login, token refresh, profile lookup, health checks.
- Shared API contract: request/response schema conventions, error format, versioning.
- Platform runtime: Docker, container startup, local health endpoints, env loading.
- Persistence boundary: PostgreSQL connection settings and migration entry point.

## Commands to Run
Use these commands to collect evidence and complete the kickoff checklist from the repo root.

```powershell
git rev-parse --show-toplevel
Get-ChildItem
Get-ChildItem ".\zDev Plan" -Force
node -v
npm -v
python --version
go version
docker --version
```

```powershell
Get-ChildItem ".\zDev Plan\dev"
Get-ChildItem ".\zDev Plan\PRODUCTION_PLAN"
Get-ChildItem ".\zDev Plan\DEVELOPMENT_WORKFLOW"
```

```powershell
git status --short
```

## Day 1 to Day 5 Execution Process

### Day 1: Read docs and freeze project objective
Work to do:
- Read the approved roadmap, workflow, and architecture docs.
- Confirm the project objective, scope, and non-goals.
- Capture the first frozen scope note for the sprint.

Commands:
```powershell
Get-Content ".\zDev Plan\PROJECT_PACKAGE_SUMMARY.md"
Get-Content ".\zDev Plan\PRODUCTION_PLAN\README.md"
Get-Content ".\zDev Plan\DEVELOPMENT_WORKFLOW\README.md"
Get-Content ".\zDev Plan\dev\1-5day.md"
```

Output required:
- Approved document list.
- Frozen scope record.
- Signed objective summary.

### Day 2: Map services, libraries, and dependencies
Work to do:
- Inventory the repo structure and identify service boundaries.
- Map backend dependencies and the first APIs to be developed.
- Note any missing infrastructure or setup blockers.

Commands:
```powershell
Get-ChildItem .\services -Recurse
Get-ChildItem .\frontend\web -Recurse
Get-ChildItem .\infra -Recurse
Get-ChildItem .\scripts -Recurse
```

Output required:
- Service inventory note.
- Backend dependency map.
- First-pass API map.

### Day 3: Define ownership, labels, and review flow
Work to do:
- Assign a single owner for each kickoff packet.
- Define issue labels, review gates, and merge rules.
- Document architecture-change approval rules.

Commands:
```powershell
git branch --show-current
git status --short
```

Output required:
- Repo rules draft.
- Branch flow draft.
- Ownership and review matrix.

### Day 4: Set up baseline board and environment checklist
Work to do:
- Create or update the baseline board for Day 1-5 outputs.
- Define local environment validation steps.
- Capture required environment variables in `.env.example` only.

Commands:
```powershell
Get-ChildItem . -Filter .env.example -Recurse
```

Output required:
- Environment checklist.
- Secret-handling rules.
- Board status with all kickoff packets.

### Day 5: Sign off kickoff pack and unblock Sprint 1B
Work to do:
- Review all Day 1-4 outputs.
- Confirm open risks and blockers.
- Sign the kickoff pack and approve transition to Days 6-10.

Commands:
```powershell
git status --short
```

Output required:
- Signed kickoff summary.
- Risk log.
- Approval to start Sprint 1B.

## Agents
- PM: scope freeze and acceptance criteria.
- Backend Domain Head: service inventory and API map.
- DevOps Domain Head: workspace and branch setup.
- Security Domain Head: access rules and secret policy.

## Rules
- No code changes before scope freeze.
- No secrets in source.
- Every future block must link back to this plan.
- Use human approval for architecture changes.

## Day Plan
- Day 1: read docs and freeze project objective.
- Day 2: map services, libraries, and dependencies.
- Day 3: define ownership, labels, and review flow.
- Day 4: set up baseline board and environment checklist.
- Day 5: sign off kickoff pack and unblock Sprint 1B.

## Execution Checklist

| Day | Primary Owner | Output | Evidence |
|---|---|---|---|
| 1 | PM | Scope freeze note and project objective summary | Approved doc list and frozen scope record |
| 2 | Backend Domain Head | Service inventory and dependency map | Architecture inventory note |
| 3 | DevOps Domain Head | Repo rules, branch flow, baseline board | Task board and branch policy draft |
| 4 | Security Domain Head | Env rules, secret policy, access checklist | Environment checklist and secret handling rules |
| 5 | PM + All Domain Heads | Kickoff pack and phase 1 entry approval | Signed kickoff summary and risk log |

## Done When
- Scope is frozen.
- Owners and review flow are documented.
- Board and environment checklist exist.
- Risks and unknowns are logged.
- The Day 1-5 evidence pack is signed off.

## Dependencies
- PROJECT_PACKAGE_SUMMARY.md
- PRODUCTION_PLAN/README.md
- DEVELOPMENT_WORKFLOW/README.md
- SYSTEM_ARCHITECTURE.md

## Immediate Next Block
- Move to [Days 6-10](6-10day.md) after kickoff sign-off.