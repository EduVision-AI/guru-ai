# EduMind AI Frontend Track

## Purpose
Build the student-facing product shell for EduMind AI. The frontend is responsible for all learning interactions, chat UX, lesson discovery, quiz flow, analytics views, diagram rendering, and voice/chat session controls.

## What the Frontend Must Solve
- Present a fast, stable, real-time learning experience.
- Hide backend complexity behind a clean conversational UX.
- Support streaming responses without layout shifts.
- Visualize learning progress, skill graph state, diagrams, and quiz outcomes.
- Make the product feel like an actual tutor, not a generic chat app.

## Why This Stack
- Next.js 14: application framework, server components, routing, SSR, and streaming-friendly rendering.
- TypeScript: type safety for contracts with backend and AI services.
- Tailwind CSS: rapid UI iteration with consistent design tokens.
- React Query: server-state caching, retries, and request lifecycle management.
- Zustand: local UI state for session, stream state, drawers, and controls.
- Framer Motion: motion system for tutor interactions and transitions.
- D3.js: charts, analytics, and custom visual explanations.
- React Flow: learning graphs, concept maps, and AI-generated diagrams.
- Socket.IO Client: real-time streaming transport for tutor responses and events.

## Frontend Architecture
```mermaid
flowchart LR
  U[Student] --> P[Next.js App]
  P --> Q[React Query]
  P --> Z[Zustand]
  P --> S[Socket.IO Client]
  P --> D[D3.js / Charts]
  P --> R[React Flow]
  S --> G[Go Gateway]
  Q --> B[FastAPI Backend]
```

## Frontend Modules
- `app/`
  - Routes, layouts, loading states, and server components.
- `components/`
  - Shared UI components, chat bubbles, prompts, cards, modals.
- `features/chat/`
  - Streamed tutor chat, message rendering, input composer, citations.
- `features/lessons/`
  - Courses, lesson pages, progress indicators, recommendations.
- `features/quiz/`
  - Quiz runner, feedback, scoring, review history.
- `features/skills/`
  - Skill graph view, mastery meters, progression panels.
- `features/voice/`
  - Voice capture, playback controls, transcript view.
- `features/admin/`
  - Content uploads, analytics panels, moderation tools.
- `lib/`
  - API clients, socket wrappers, auth helpers, environment config.

## Build Order
1. App shell, routing, and theming.
2. Auth screens and session state.
3. Chat page with streaming output.
4. Lesson and quiz pages.
5. Analytics and skill graph views.
6. Voice controls and diagram rendering.
7. Admin dashboard and classroom workflows.

## Key UX Behaviors
- Streaming messages must append token-by-token without jumping content.
- Long chats must virtualize history to avoid memory and performance issues.
- Every answer should show source citations when RAG is enabled.
- Quiz results must map directly to the skill graph and next lesson recommendations.
- Voice mode should always fail back to text mode.

## Frontend Deliverables by Track
- Day 1-14: shell, auth, chat UI, socket client, session handling.
- Day 15-45: quiz UI, analytics dashboard, lesson player, admin upload UI.
- Day 46-90: diagrams, skill graph, voice controls, onboarding, collaboration surfaces.
- Day 91-180: accessibility polish, PWA, enterprise dashboards, localization, performance tuning.

## Frontend Owner Responsibilities
- FE owns design implementation, component architecture, state management, accessibility, and UI performance.
- FE works with BE and RT on contracts, with AV on diagrams and voice UI, and with DO on deployment behavior.

## Output Criteria
- Production-ready responsive app.
- Stable socket connection handling.
- Clear loading, error, empty, and recovery states.
- Fast navigation and low re-render overhead.
