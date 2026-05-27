# EduMind AI Realtime Track

## Purpose
Build the realtime control plane that makes EduMind AI feel alive: streaming responses, websocket fanout, media relay, auth edge, and rate limiting.

## What the Realtime Track Must Solve
- Push tutor responses in real time.
- Keep connections stable under load.
- Fan out events to the frontend efficiently.
- Route streaming tokens, audio frames, and session events.
- Protect the system at the edge before requests reach Python.

## Why Go
- Go is used here because this layer is connection-heavy, latency-sensitive, and infrastructure-facing.
- It handles WebSocket fanout, rate limiting, auth edge, and media relay better than the AI service layer.

## Realtime Architecture
```mermaid
flowchart LR
  C[Client] --> WS[Go WebSocket Gateway]
  WS --> AUTH[JWT/Auth Edge]
  WS --> RL[Rate Limiter]
  WS --> ROUTE[Stream Router]
  ROUTE --> PY[Python AI Service]
  ROUTE --> BUS[Redis Pub/Sub / Streams]
  ROUTE --> FE[Frontend Stream Renderer]
```

## Realtime Services
- `go-gateway`
  - Auth edge, request routing, websocket termination, stream control.
- `fanout-service`
  - Broadcast events to active learners, dashboards, and voice streams.
- `media-relay`
  - Voice packet relay and streaming media coordination.

## Build Order
1. Health checks and auth edge.
2. WebSocket connection lifecycle.
3. Stream routing to backend.
4. Rate limiting and connection quotas.
5. Fanout and pub/sub.
6. Media relay and voice streaming support.

## Problems Solved
- Prevents Python from being overloaded with socket management.
- Reduces latency and connection churn.
- Makes stream delivery reliable and observable.
- Centralizes edge security and throttling.

## Output Criteria
- Stable realtime socket sessions.
- Predictable fanout behavior.
- Controlled backpressure under load.
- Clean handoff to backend services.
