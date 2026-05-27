# Follow Plann
**Project**: EduMind AI / GURU AI
**Format**: 180 working-day execution roadmap
**Source documents scanned**: `ProjectTarget/projectobjective.txt`, `DOCUMENTATION_MAP.md`, `DEVELOPMENT_WORKFLOW/04_DEVELOPMENT_PROCESS.md`, `PRODUCTION_PLAN/00_COMMANDER_PLAN.md`, `PRODUCTION_PLAN/01_Architecture/SYSTEM_ARCHITECTURE.md`, `PRODUCTION_PLAN/02_TechStack/TECH_STACK_JUSTIFICATION.md`, `PRODUCTION_PLAN/03_Development/SPRINT_PLAN.md`
**Goal**: Build the full production-grade platform in a controlled, day-wise sequence with APIs, services, infra, tests, security, monitoring, and launch readiness.

## How to use this plan
- Day means one working day.
- Every day has a primary deliverable, the API or subsystem to touch, and the validation output expected at the end of the day.
- Keep changes small, merge daily, and do not move to the next day if the current day has unresolved blockers.
- The plan follows the approved stack: Next.js 14, TypeScript, TailwindCSS, Python/FastAPI, Go gateway, PostgreSQL 16, Redis 7, Kafka/Redpanda, Azure Kubernetes Service, OpenAI GPT-4o, LangChain/LangGraph, Prometheus/Grafana, ELK, Jaeger.

## Phase 1: Days 1-30 - Foundation, repo, infra, auth, and core schema

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 1 | Project kickoff | Read all approved docs, lock the scope, define repo ownership, create baseline task board, confirm environments | Planning and repo governance | Scope is frozen and first backlog is written |
| 2 | Local setup | Install and verify Node, Python, Go, Docker, kubectl, Helm, Azure CLI, git hooks, editor settings | Dev environment | Every engineer can run local tools |
| 3 | Repo structure | Create backend, frontend, infra, docs, and scripts folders; define naming conventions and branch strategy | Monorepo structure | Folder layout is finalized |
| 4 | Frontend scaffold | Bootstrap Next.js 14 app with TypeScript and TailwindCSS, layout shell, routing, theming | Web UI foundation | App boots locally with clean layout |
| 5 | Backend scaffold | Bootstrap FastAPI services and Go gateway skeletons, shared config, logging, health endpoints | API service skeletons | Services start and expose health checks |
| 6 | Infrastructure scaffold | Create Dockerfiles, docker-compose, base Kubernetes manifests, and environment templates | Infra baseline | Local compose starts all core services |
| 7 | Data design | Draft PostgreSQL entities for students, profiles, topics, interactions, mistakes, embeddings | Database schema | Schema review complete |
| 8 | Auth design | Define OAuth2, JWT claims, refresh token flow, RBAC roles, and user lifecycle | Auth architecture | Auth flow is documented |
| 9 | API contract | Define OpenAPI contracts for auth, profile, chat, RAG, analytics, admin | Public API contract | API spec draft is complete |
| 10 | Observability baseline | Set up structured logs, trace IDs, metrics labels, and error conventions | Logging and metrics | Basic telemetry is emitted |
| 11 | CI pipeline | Build GitHub Actions for lint, test, build, container scan, and artifact publish | CI/CD | Pipeline runs on every push |
| 12 | AKS preparation | Define cluster topology, namespaces, secrets layout, ingress, and storage classes | AKS architecture | AKS plan is approved |
| 13 | Security baseline | Set secret-handling rules, Key Vault plan, token storage rules, and audit logging | Security foundation | Security checklist is agreed |
| 14 | Database bootstrap | Create PostgreSQL container, seed credentials, migration tool setup, and connection pooling | DB runtime | Local DB connection works |
| 15 | API health layer | Implement `/health`, `/ready`, `/metrics` on gateway and services | Gateway and service health | Health probes return correct status |
| 16 | Auth service models | Implement user, session, token, and refresh models in FastAPI | `/auth/*` models | Auth entities compile and migrate |
| 17 | Auth registration API | Build `/auth/register` with validation, password rules, account creation, and audit event | `POST /auth/register` | User can register successfully |
| 18 | Auth login API | Build `/auth/login`, JWT issuance, refresh token creation, and logout flow | `POST /auth/login`, `POST /auth/logout` | Login/logout works end to end |
| 19 | OAuth callback API | Add external provider callback handling for Google, GitHub, and Microsoft login | `/auth/oauth/callback` | OAuth login succeeds in staging |
| 20 | Token refresh API | Build `/auth/refresh` with rotation, revocation, and replay protection | `POST /auth/refresh` | Token renewal works safely |
| 21 | User profile API | Add `/auth/me` and `/students/me` basic profile fetch path | `GET /auth/me`, `GET /students/me` | Current user data is returned |
| 22 | Gateway auth middleware | Add JWT validation, role checks, request IDs, and rate limiting to Go gateway | Gateway auth middleware | Protected routes reject invalid tokens |
| 23 | Frontend auth screens | Build login, register, logout, and callback screens in Next.js | Web auth UI | UI matches auth flow |
| 24 | Session management | Implement secure cookie behavior, CSRF protection, and auto refresh handling | Session layer | Browser session stays stable |
| 25 | Integration tests auth | Write tests for registration, login, refresh, logout, and bad-token cases | Auth test suite | Auth tests pass |
| 26 | DB migrations | Add students table, auth mapping table, indexes, and rollback scripts | PostgreSQL migrations | Schema applies and rolls back |
| 27 | Seed data | Create sample accounts, roles, and first admin bootstrap flow | Seed scripts | Seed data loads cleanly |
| 28 | Deployment manifests | Add dev and staging manifests for auth and gateway with config maps and secrets | Kubernetes manifests | Services deploy to staging |
| 29 | Local runbook | Write local setup, debugging, and first-deploy instructions | Developer docs | New teammate can start locally |
| 30 | Phase review | Fix defects, close auth gaps, verify all day-1 to day-30 deliverables | Foundation review | Phase 1 is signed off |

## Phase 2: Days 31-60 - Student profiles, mastery tracking, RAG, and chat MVP

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 31 | Profile domain design | Define student profile fields, learning style, pace, confidence, engagement, preferences | Profile model | Model review is complete |
| 32 | Skill graph design | Define topics, mastery graph, prerequisites, and weakness tracking rules | Skill graph | Graph schema is approved |
| 33 | Profile endpoints | Build `GET /students/{id}` and `PATCH /students/{id}` | Student profile API | Profile read/update works |
| 34 | Preferences endpoints | Build `GET/PUT /students/{id}/preferences` | Preferences API | Preferences persist correctly |
| 35 | Skill endpoints | Build `GET /skills`, `GET /skills/{topic}`, `PATCH /skills/{topic}` | Skills API | Skill reads and updates work |
| 36 | Learning history API | Build `GET /students/{id}/history` and interaction write path | History API | History is visible to the user |
| 37 | Topic seed data | Seed core CS topics, prerequisites, and sample mastery data | Curriculum seed | Topic catalog exists |
| 38 | Personalization engine | Implement rule-based first version for style, difficulty, and examples | Personalization engine | Rules return expected outputs |
| 39 | Cache profile layer | Add Redis cache for profile, preference, and mastery lookups | Redis profile cache | Common lookups are fast |
| 40 | DB optimization | Add indexes for student lookup, topic lookup, and interaction ordering | PostgreSQL tuning | Profile queries meet target |
| 41 | RAG ingestion plan | Define document chunks, metadata, topic tags, and quality controls | RAG ingestion design | Ingestion format is frozen |
| 42 | Document loader API | Build document upload and parsing pipeline | `POST /knowledge/ingest` | Documents are accepted and parsed |
| 43 | Chunking service | Implement text split, metadata enrichment, and dedupe | Chunking subsystem | Chunks are generated consistently |
| 44 | Embedding pipeline | Add embedding generation jobs and retry handling | `POST /embeddings` internal job | Embeddings are stored |
| 45 | Vector store selection | Implement Pinecone first or Qdrant abstraction layer for later swap | Vector DB adapter | Store abstraction is ready |
| 46 | Search API | Build `POST /knowledge/search` for semantic retrieval | Knowledge search API | Search returns ranked results |
| 47 | Retrieval scoring | Add re-ranking, relevance thresholds, and topic boosting | Retrieval scorer | Top-k quality improves |
| 48 | RAG context builder | Combine student profile, history, and retrieval context into prompts | Context assembly | Prompt context is structured |
| 49 | Chat session model | Define chat session, turns, token usage, and persistence | Chat data model | Session records save correctly |
| 50 | Chat send API | Build `POST /chat/send` for one-turn question answering | Chat API | Chat request returns an answer |
| 51 | Streaming chat API | Add `GET /chat/stream` or websocket stream for partial responses | Streaming chat API | Tokens stream to the client |
| 52 | Chat memory store | Persist conversation summary, embeddings, and follow-up references | Memory subsystem | Session memory survives refresh |
| 53 | Chat history API | Build `GET /chat/history` and `DELETE /chat/history/{id}` | Chat history API | User can inspect and manage history |
| 54 | Safety filter | Add prompt guards, toxic content checks, and hallucination warnings | Response safety | Unsafe output is blocked |
| 55 | Frontend chat shell | Build the chat page, message list, input bar, and loading states | Chat UI | Chat screen is usable |
| 56 | Frontend streaming | Connect frontend to streaming answers and partial rendering | Streaming UI | User sees live tokens |
| 57 | RAG integration tests | Verify ingest, embed, retrieve, and answer flow with sample content | RAG test suite | RAG tests pass |
| 58 | Chat integration tests | Verify send, stream, history, and memory persistence paths | Chat test suite | Chat tests pass |
| 59 | API documentation | Generate and clean OpenAPI docs, examples, and error codes | API docs | Docs are usable by developers |
| 60 | Phase review | Stabilize profile, RAG, and chat MVP deliverables | MVP review | Phase 2 is signed off |

## Phase 3: Days 61-90 - Voice, diagrams, multimodal, and learning workflows

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 61 | Voice architecture | Define STT, TTS, voice session, and low-latency orchestration | Voice design | Voice flow is approved |
| 62 | STT service scaffold | Add transcription service with request validation and streaming input | `POST /voice/transcribe` | Audio can be converted to text |
| 63 | TTS service scaffold | Add speech synthesis service and voice profile selection | `POST /voice/speak` | Text can be turned into audio |
| 64 | Voice session API | Build voice session start, stop, and state tracking | `POST /voice/sessions` | Sessions persist correctly |
| 65 | Voice status API | Build `GET /voice/status` for progress and errors | Voice status API | Client can poll voice health |
| 66 | Audio frontend | Add microphone capture, playback controls, and permission handling | Voice UI | Browser audio workflow works |
| 67 | Streaming voice loop | Connect STT to chat and chat to TTS for conversational flow | Multimodal loop | User can speak and hear replies |
| 68 | Emotion and pacing | Add speaking speed, tone hints, and confidence-aware response style | Voice adaptation | Voice output feels personalized |
| 69 | Voice fallback path | Handle transcription failures and text-only fallback gracefully | Error handling | Voice errors do not break chat |
| 70 | Diagram architecture | Define diagram spec format, node-edge schema, and renderer contract | Diagram model | Visual spec is stable |
| 71 | Diagram generation API | Build `POST /visual/diagram` for diagram specs | Visual API | Diagram specs can be requested |
| 72 | Render API | Build `POST /visual/render` for final diagram HTML/SVG output | Visual renderer API | Diagrams render correctly |
| 73 | Template API | Build `GET /visual/templates` for common explanation patterns | Diagram template API | Reusable templates exist |
| 74 | Export API | Build `GET /visual/export` for image and PDF-friendly outputs | Visual export API | Users can export visuals |
| 75 | Frontend diagrams | Render diagrams in the chat UI and topic pages | Visual UI | Visual answers appear inline |
| 76 | Visual caching | Cache common diagram specs and generated assets | Visual cache | Repeat visuals are fast |
| 77 | Multimodal routing | Route text, voice, and diagram requests through a single orchestrator | Orchestrator | Input type is detected correctly |
| 78 | Learning loop events | Emit events after chat, voice, and diagram actions | Event stream | Learning events are written |
| 79 | Event consumer | Consume learning events and update mastery or behavior signals | Kafka consumer | Events update the profile |
| 80 | Quiz engine design | Define quiz question types, scoring, hints, and retries | Quiz subsystem | Quiz design is locked |
| 81 | Quiz API | Build `POST /quiz/start`, `POST /quiz/answer`, `GET /quiz/result` | Quiz API | Quiz lifecycle works |
| 82 | Adaptive quiz logic | Adjust difficulty based on mastery and answer history | Quiz adaptation | Quiz difficulty adapts |
| 83 | Revision scheduler | Implement spaced repetition scheduling and review queues | Revision engine | Review reminders are generated |
| 84 | Notification layer | Define notification events for revision, streaks, and follow-ups | Notifications API | Notifications can be sent |
| 85 | Frontend learning dashboard | Add progress bars, skill graph, and quiz results views | Learning dashboard | Users can see progress |
| 86 | Voice tests | Add transcription, synthesis, and end-to-end voice conversation tests | Voice test suite | Voice tests pass |
| 87 | Visual tests | Add diagram spec validation and snapshot tests | Visual test suite | Visual tests pass |
| 88 | Multimodal integration | Verify chat, voice, and diagram working together in one flow | Multimodal integration | Combined flow works |
| 89 | Accessibility pass | Fix keyboard navigation, captions, contrast, and screen-reader labels | Accessibility | UI is accessible |
| 90 | Phase review | Close multimodal defects and confirm user-facing flows | Multimodal review | Phase 3 is signed off |

## Phase 4: Days 91-120 - Analytics, eventing, load, scaling, and hardening

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 91 | Analytics design | Define engagement, retention, mastery, and latency metrics | Analytics model | Metric definitions are frozen |
| 92 | Event schema | Finalize Kafka/Redpanda event shapes for all user actions | Event contracts | Events are versioned |
| 93 | Track API | Build `POST /events/track` for client and backend signals | Tracking API | Events can be collected |
| 94 | Analytics store | Store aggregated events and raw audit events in the data layer | Analytics persistence | Event data is durable |
| 95 | Cohort API | Build `GET /analytics/cohort` and `GET /analytics/retention` | Analytics API | Cohort views work |
| 96 | Mastery API | Build `GET /analytics/mastery` for topic progress analysis | Analytics API | Mastery dashboard loads |
| 97 | Dashboard UI | Create admin and internal analytics dashboards in the frontend | Analytics UI | Metrics are visible |
| 98 | Alerting rules | Add alert thresholds for latency, errors, queue lag, and failures | Monitoring rules | Alerts fire correctly |
| 99 | Load-test design | Define load profiles for chat, voice, visuals, and login flows | Load testing plan | Test cases are approved |
| 100 | Load test harness | Build k6 or Locust scripts and baseline scenarios | Load test tooling | Test harness runs |
| 101 | Latency profiling | Measure auth, profile, chat, retrieval, and rendering timings | Performance profiling | Bottlenecks are identified |
| 102 | Cache optimization | Tune Redis cache keys, TTLs, and invalidation rules | Redis optimization | Hot paths speed up |
| 103 | Database optimization | Add missing indexes, query rewrites, and connection pool tuning | PostgreSQL tuning | DB latency improves |
| 104 | Gateway optimization | Reduce middleware cost, tighten routing, and optimize WebSocket fanout | Go gateway tuning | Gateway stays under target |
| 105 | Queue tuning | Tune Kafka partitions, consumer groups, and retry backoff | Kafka/Redpanda | Event lag is controlled |
| 106 | Kubernetes scaling | Add HPA, resource requests, limits, and pod disruption budgets | AKS scaling | Pods scale cleanly |
| 107 | Horizontal tests | Validate scale-up and scale-down behavior under load | HPA validation | Autoscaling behaves correctly |
| 108 | Failure injection | Test service crash, queue delay, DB slowdown, and cache failure paths | Resilience testing | System degrades gracefully |
| 109 | Retry and circuit breakers | Add retry policy and circuit breaker behavior to external calls | Resilience layer | Failures do not cascade |
| 110 | Logging improvement | Standardize request logs, correlation IDs, and error payloads | Logging subsystem | Debugging becomes easier |
| 111 | Tracing improvement | Trace chat, retrieval, voice, and rendering spans end to end | Jaeger tracing | Bottlenecks are visible |
| 112 | Metrics dashboard | Build Grafana dashboards for API, queue, DB, and model latency | Grafana dashboards | Operational visibility is ready |
| 113 | Synthetic tests | Add synthetic checks for login, chat, and voice conversations | Synthetic monitoring | Uptime is monitored |
| 114 | Regression suite | Expand integration and e2e tests to cover core happy paths | Regression tests | Main flows remain stable |
| 115 | Error budget policy | Define severity levels, rollback triggers, and release gates | Release policy | Launch guardrails exist |
| 116 | Scale review | Reconcile performance data against the 2s and 5s targets | Performance review | Gaps are documented |
| 117 | Fix day | Eliminate the highest-priority latency and reliability issues | Bug-fix subsystem | Top blockers are removed |
| 118 | Documentation update | Update runbooks, diagrams, and operational procedures | Docs | Docs match implementation |
| 119 | Release candidate prep | Freeze scope for the hardening build and tag a release candidate | RC process | RC is ready for review |
| 120 | Phase review | Confirm analytics, scaling, load, and monitoring readiness | Hardening review | Phase 4 is signed off |

## Phase 5: Days 121-150 - Security, compliance, deployment, and production readiness

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 121 | Security review kickoff | Re-read security policy, threat model, and auth flows | Security review | Audit checklist is opened |
| 122 | Secrets management | Move all secrets to Key Vault and remove hardcoded secrets | Secret subsystem | No secret remains in code |
| 123 | RBAC enforcement | Apply role-based authorization across services and admin paths | Authorization layer | Unauthorized access is blocked |
| 124 | Token hardening | Review JWT claims, expiry, rotation, and revocation logic | Token system | Token abuse is reduced |
| 125 | Input validation | Harden every public API with strict schema validation | API validation | Invalid requests are rejected |
| 126 | Rate limiting | Add endpoint- and user-level rate limits across hot paths | Gateway limits | Abuse is throttled |
| 127 | Audit logging | Log critical auth, profile, admin, and content changes | Audit trail | Security actions are traceable |
| 128 | PII protection | Mask personal data in logs and exports, encrypt sensitive fields | Data privacy | Sensitive data is protected |
| 129 | Compliance check | Verify GDPR, retention, deletion, and consent rules | Compliance controls | Compliance issues are listed |
| 130 | Vulnerability scan | Scan packages, containers, and base images for known issues | Security scanning | Critical CVEs are addressed |
| 131 | Dependency cleanup | Upgrade or remove risky dependencies and refresh lockfiles | Dependency health | Package risk decreases |
| 132 | Container security | Run non-root containers, read-only filesystems, and drop capabilities | Container hardening | Containers meet baseline |
| 133 | Network policy | Restrict service-to-service traffic with namespace policies | AKS network policy | East-west traffic is controlled |
| 134 | Ingress and TLS | Finalize ingress, certificates, and secure headers | Edge security | HTTPS is enforced everywhere |
| 135 | Backup and recovery | Validate backup schedule, restore path, and retention | Disaster recovery | Restore test succeeds |
| 136 | Blue-green plan | Implement blue-green deployment flow and rollback hooks | Deployment strategy | Rollout can be reversed quickly |
| 137 | Staging parity | Make staging match production in config, topology, and secrets layout | Environment parity | Staging is representative |
| 138 | Release checklist | Create release gate for tests, scans, metrics, and approvals | Release process | Nothing ships without gate |
| 139 | Incident response | Write incident steps, escalation contacts, and triage commands | Incident runbook | On-call can respond fast |
| 140 | UAT prep | Prepare user acceptance scenarios for auth, chat, voice, and analytics | UAT plan | UAT cases are ready |
| 141 | UAT execution | Run user acceptance tests and record defects | UAT run | Feedback is captured |
| 142 | Defect fix round 1 | Fix high-severity issues from UAT and security checks | Bug fixes | Blocking issues disappear |
| 143 | Defect fix round 2 | Fix medium-severity issues and UX gaps | Bug fixes | Remaining defects are reduced |
| 144 | Release candidate 2 | Rebuild production candidate after fixes and retest | RC2 | Candidate is stable |
| 145 | Production deployment rehearsal | Practice deploy, verify smoke tests, and practice rollback | Deployment rehearsal | Team can deploy safely |
| 146 | Smoke test automation | Automate post-deploy smoke checks for key flows | Smoke tests | Smoke suite passes |
| 147 | Final docs pass | Ensure runbooks, architecture, API docs, and diagrams are current | Documentation | Docs are production-ready |
| 148 | Stakeholder review | Present readiness status, risks, and launch criteria | Review meeting | Approval path is clear |
| 149 | Launch gating | Resolve final blockers and confirm go-live conditions | Go-live gate | Launch is authorized |
| 150 | Phase review | Confirm security, compliance, deployment, and DR readiness | Production readiness | Phase 5 is signed off |

## Phase 6: Days 151-180 - Launch, enterprise features, stabilization, and optimization

| Day | Focus | Work to do | API / subsystem | Done when |
|---|---|---|---|---|
| 151 | Production deploy | Execute first production deployment with blue-green strategy | Production release | Production is live |
| 152 | Launch smoke | Run smoke tests, monitor logs, and verify authentication and chat | Launch validation | Core flows work in prod |
| 153 | User feedback loop | Add in-app feedback collection and quick issue capture | Feedback API | Users can report issues |
| 154 | Support workflow | Define support triage, severity, and bug routing process | Support process | Issues are triaged fast |
| 155 | Enterprise auth prep | Add enterprise SSO requirements, role mapping, and org support | Enterprise auth | SSO path is designed |
| 156 | Admin APIs | Build `GET /admin/users`, `GET /admin/health`, and admin control endpoints | Admin API | Admin operations are possible |
| 157 | Content management | Add content moderation and knowledge base management APIs | Content API | Content can be managed safely |
| 158 | Interview module | Build mock interview flows, scoring, and feedback storage | `POST /interview/start`, `POST /interview/score` | Interview practice works |
| 159 | Career mentor module | Build roadmap generation and target-role guidance APIs | Career mentor API | Career advice is personalized |
| 160 | Coding coach module | Add code explanation, debugging, and optimization workflow APIs | Coding coach API | Code help is available |
| 161 | Quiz expansion | Add richer quiz types, hints, and adaptive retry logic | Quiz API expansion | Quizzes become more useful |
| 162 | Revision engine tuning | Tune spaced repetition intervals using mastery data | Revision engine | Review timing improves |
| 163 | Analytics polish | Improve cohort dashboards, retention views, and topic heatmaps | Analytics UI | Metrics become decision-ready |
| 164 | Cost optimization | Reduce model calls, optimize cache, and trim compute waste | Cost subsystem | Cost per request drops |
| 165 | Model routing | Add fallback and routing policies for faster or cheaper model use | Model router | AI usage becomes controllable |
| 166 | Scale testing round 2 | Re-run load tests with larger data and concurrency scenarios | Performance validation | Scale limits are confirmed |
| 167 | Incident drill | Simulate failure, rollback, and recovery procedure | Reliability drill | Team can recover quickly |
| 168 | Security re-scan | Re-run security scans after feature work and patches | Security verification | New risk is checked |
| 169 | Documentation finalization | Finalize day-wise operational notes and user-facing help pages | Docs | Documentation is complete |
| 170 | Bug-fix sprint | Remove high-priority production bugs from first live feedback | Hotfix cycle | Production pain points shrink |
| 171 | UX polish | Improve spacing, motion, readability, mobile layout, and onboarding | Frontend polish | UX feels finished |
| 172 | Offline and retry | Improve reconnect, retry, and error recovery for flaky networks | Resilience | Weak-network behavior improves |
| 173 | Privacy final check | Confirm export, delete, and data retention behaviors | Privacy compliance | Privacy requirements hold |
| 174 | Launch report | Prepare launch summary, metrics snapshot, and risk register | Launch report | Leadership gets status |
| 175 | Production monitoring | Review live dashboards, alerts, and error rates | Monitoring | Ops visibility is steady |
| 176 | Stabilization pass | Fix any new production issues discovered from real usage | Stabilization | Issues are contained |
| 177 | Optimization pass | Tune latency, memory, and queue behavior from real traffic data | Optimization | Runtime improves |
| 178 | Scale-out planning | Document next-region, next-team, and next-quarter roadmap | Future scale plan | Growth path is clear |
| 179 | Final acceptance | Confirm all key APIs, dashboards, and release gates are complete | Final acceptance | Product is accepted |
| 180 | Project closeout | Archive lessons learned, publish final plan, and hand off next steps | Closeout | Day-180 deliverable is signed off |

## API Coverage Summary

### Auth and identity APIs
- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/logout`
- `POST /auth/refresh`
- `GET /auth/me`
- `POST /auth/oauth/callback`

### Student and personalization APIs
- `GET /students/me`
- `GET /students/{id}`
- `PATCH /students/{id}`
- `GET/PUT /students/{id}/preferences`
- `GET /students/{id}/history`
- `GET /skills`
- `GET /skills/{topic}`
- `PATCH /skills/{topic}`

### Knowledge and RAG APIs
- `POST /knowledge/ingest`
- `POST /knowledge/search`
- `POST /embeddings`
- `POST /retrieval/score`

### Chat and memory APIs
- `POST /chat/send`
- `GET /chat/stream`
- `GET /chat/history`
- `DELETE /chat/history/{id}`
- `POST /chat/feedback`

### Voice and visual APIs
- `POST /voice/transcribe`
- `POST /voice/speak`
- `POST /voice/sessions`
- `GET /voice/status`
- `POST /visual/diagram`
- `POST /visual/render`
- `GET /visual/templates`
- `GET /visual/export`

### Learning and analytics APIs
- `POST /quiz/start`
- `POST /quiz/answer`
- `GET /quiz/result`
- `POST /events/track`
- `GET /analytics/cohort`
- `GET /analytics/mastery`
- `GET /analytics/retention`

### Admin and operations APIs
- `GET /admin/users`
- `GET /admin/health`
- `GET /admin/metrics`
- `POST /admin/content`
- `PATCH /admin/feature-flags`

## Delivery rules
- Every API must have request validation, auth rules, logs, tests, and rollback notes.
- Every service must have `/health`, `/ready`, and telemetry before it is considered done.
- Every day should end with a visible artifact: code, test, manifest, doc, or dashboard.
- If a day exposes a blocker, stop and fix the blocker before moving to the next day.
- If scope changes later, update this file first, then update the sprint plan, then update the execution tasks.

## Final note
This file is the working day-by-day execution guide for the full EduMind AI build. It is meant to be followed in order and updated only when the approved architecture or roadmap changes.
