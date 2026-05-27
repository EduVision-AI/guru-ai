# EduMind AI Database Track

## Purpose
Design the data foundation for the entire platform. The database layer must support identity, sessions, content, embeddings metadata, analytics, learning state, and auditability.

## What the Database Track Must Solve
- Store all user and learning records reliably.
- Support relational queries and vector retrieval metadata.
- Handle high-write analytics events.
- Keep migrations safe and reversible.
- Make data usable for personalization and reporting.

## Why This Stack
- PostgreSQL 16: primary relational system.
- pgvector: vector search in relational storage for fast local retrieval and metadata joins.
- Redis: cache, queues, ephemeral state, locks, and pub/sub.
- Qdrant/Pinecone: dedicated semantic retrieval when scale demands it.

## Data Architecture
```mermaid
flowchart TD
  API[Python APIs] --> PG[(Postgres 16)]
  API --> RV[(Redis)]
  API --> VV[(pgvector / Qdrant)]
  WORK[Workers] --> PG
  WORK --> VV
  PG --> BI[Analytics / BI]
```

## Core Tables
- `users`
- `sessions`
- `conversations`
- `messages`
- `content_documents`
- `content_chunks`
- `embeddings_metadata`
- `quiz_attempts`
- `skill_graph_nodes`
- `skill_graph_edges`
- `analytics_events`
- `audit_logs`

## Build Order
1. Users, auth, sessions, conversations, messages.
2. Content and chunk storage.
3. Embeddings metadata and vector references.
4. Quiz attempts and skill graph.
5. Analytics and audit logs.
6. Partitioning, indexing, backup, and retention.

## DB Design Rules
- Use snake_case for all tables and columns.
- Use UUID primary keys for distributed safe inserts.
- Add created_at, updated_at, deleted_at where needed.
- Version all schema changes through migration files.
- Index on foreign keys, hot filters, and time-based partitions.

## Problems Solved
- Permanent learning history.
- Fast personalization lookups.
- RAG metadata joins.
- Production analytics and auditing.
- Safe recovery and data lifecycle management.

## Output Criteria
- Migration-safe schema.
- Clear backup and restore paths.
- Fast analytical and operational queries.
