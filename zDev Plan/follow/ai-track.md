# EduMind AI AI Track

## Purpose
Design and implement the intelligence layer that makes EduMind AI adaptive, memory-aware, and pedagogically useful.

## What the AI Track Must Solve
- Turn raw LLM capability into structured tutoring behavior.
- Add memory, retrieval, ranking, and reasoning layers.
- Build tutoring, mentoring, quiz, and memory agents in the correct order.
- Keep responses grounded in course content and user history.

## Why This Stack
- GPT-4o: primary model for tutoring, reasoning, and streaming generation.
- Whisper: speech-to-text for voice ingestion.
- Embeddings API: semantic indexing and retrieval.
- LangChain: chains, tools, prompts, retrievers.
- LangGraph: stateful agent workflows and branching logic.

## AI Architecture
```mermaid
flowchart LR
  IN[User Input] --> ORCH[AI Orchestrator]
  ORCH --> MEM[Memory Engine]
  ORCH --> RAG[RAG Retriever]
  ORCH --> AG[Agent Router]
  ORCH --> MOD[Safety/Policy Layer]
  RAG --> VDB[(Vector DB)]
  MEM --> PG[(Postgres)]
  AG --> T[Tutor Agent]
  AG --> M[Mentor Agent]
  AG --> Q[Quiz Agent]
  AG --> K[Memory Agent]
```

## AI Modules
- `prompt-engine`
  - System prompts, task prompts, guardrails, output schemas.
- `rag-engine`
  - Chunking, embeddings, vector search, reranking, citation assembly.
- `memory-engine`
  - Session summarization, retention, recall, user profile memory.
- `agent-orchestrator`
  - Tutor, mentor, quiz, and memory agents.
- `personalization-engine`
  - Skill graph scoring, learning path selection, mastery prediction.
- `voice-orchestrator`
  - STT/TTS coordination and voice-to-learning event mapping.

## Build Order
1. Core chat completion wrapper.
2. RAG retrieval and citations.
3. Memory summarization and recall.
4. Quiz generation and scoring.
5. Tutor agent.
6. Mentor agent.
7. Memory agent.
8. Voice orchestration.

## AI Operating Rules
- Never allow an agent to invent facts when retrieval exists.
- Always cite the source for learning content.
- Route safety-sensitive prompts through policy checks.
- Keep prompt versions immutable and traceable.
- All generation must be logged with model, prompt version, and retrieval context.

## Problems Solved by AI Layer
- Personalized tutoring instead of generic chatbot replies.
- Knowledge grounding via RAG.
- Context continuity across sessions.
- Quiz adaptation from real performance signals.
- Voice-led tutoring without losing transcript fidelity.

## Output Criteria
- Repeatable AI behavior.
- Traceable reasoning and source use.
- Multi-agent workflows that can be monitored and debugged.
