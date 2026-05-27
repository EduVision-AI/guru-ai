# EduMind AI Backend Track

## Purpose
Build the intelligence core of EduMind AI. The backend owns chat orchestration, conversation persistence, RAG, memory, personalization, analytics, quiz logic, and AI agent coordination.

## What the Backend Must Solve
- Convert user intent into reliable learning actions.
- Persist all conversations and learning signals.
- Retrieve relevant knowledge from internal content.
- Manage long-context memory and user-specific learning state.
- Expose stable APIs for frontend and realtime services.

## Why This Stack
- Python 3.12: modern async runtime and rich AI ecosystem.
- FastAPI: async API framework with OpenAPI support.
- SQLAlchemy: ORM for Postgres models and migrations.
- Redis: caching, queues, pub/sub, and locks.
- LangChain: reusable LLM and retrieval primitives.
- LangGraph: agent orchestration and workflow control.

## Backend Architecture
```mermaid
flowchart TD
  FE[Frontend] --> GW[Go Gateway]
  GW --> API[FastAPI Orchestrator]
  API --> DB[(Postgres 16)]
  API --> R[(Redis)]
  API --> V[(pgvector / Qdrant)]
  API --> L[LLM Provider]
  API --> W[Workers]
```

## Backend Services
- `python-orchestrator`
  - Chat APIs, RAG APIs, memory engine, agent manager, personalization engine.
- `worker`
  - Chunking, embeddings, summarization, refresh jobs, analytics jobs.
- `content-service`
  - Upload, document processing, indexing, metadata management.
- `quiz-service`
  - Quiz generation, evaluation, result persistence, mastery updates.

## Core Backend Problems Solved
- Conversation state persistence.
- Learning context retrieval.
- Personalization based on observed skill gaps.
- Low-latency asynchronous AI interactions.
- Auditability of AI decisions and citations.

## API Surface
- Auth: `/api/v1/auth/login`, `/api/v1/auth/refresh`, `/api/v1/auth/me`
- Chat: `/api/v1/chat`, `/api/v1/chat/history`, `/api/v1/chat/stream`
- RAG: `/api/v1/rag/query`, `/api/v1/rag/index`, `/api/v1/rag/reindex`
- Memory: `/api/v1/memory/store`, `/api/v1/memory/query`, `/api/v1/memory/summarize`
- Quiz: `/api/v1/quiz/generate`, `/api/v1/quiz/submit`, `/api/v1/quiz/results`
- Analytics: `/api/v1/analytics/events`, `/api/v1/analytics/summary`

## Build Order
1. Auth, user model, and conversation persistence.
2. Synchronous chat.
3. Streaming chat.
4. RAG indexing and retrieval.
5. Memory engine and summarization.
6. Quiz generation and evaluation.
7. Personalization, analytics, and agent workflows.

## Implementation Notes
- Every service must be async-first.
- All models must be versioned and migration-safe.
- All AI calls must include retries, timeout budgets, and telemetry.
- Store citations and retrieval provenance with every generated answer.
- Use background jobs for embeddings and content reindexing.

## Output Criteria
- Stable OpenAPI contracts.
- Deterministic persistence behavior.
- Recoverable background jobs.
- Traceable AI reasoning paths.
