# ⚡ PERFORMANCE & MONITORING STRATEGY
**Version**: 1.0.0  
**Status**: Commander-Approved  
**Date**: May 13, 2026  

---

## 🎯 PERFORMANCE TARGETS

### Primary Targets (Hard Requirements)

| Metric | Target | P95 | P99 |
|--------|--------|-----|-----|
| **Chat Response (Text)** | <2.0s | <2.0s | <3.0s |
| **Chat Response (Voice+Visual)** | <5.0s | <5.0s | <7.0s |
| **System Availability** | 99.95% | N/A | N/A |
| **Cost per Student-Hour** | <$0.02 | N/A | N/A |
| **FCP (Frontend)** | <1.0s | N/A | N/A |
| **Database Query** | <100ms | <200ms | <300ms |
| **Vector Search** | <100ms | <150ms | <200ms |

---

## 🚀 PERFORMANCE OPTIMIZATION STRATEGIES

### 1. Response Time Optimization (<2 seconds)

#### Request Path Breakdown
```
┌─────────────────────────────────────────────────────────┐
│ Chat Request: "Explain Binary Search"                  │
└─────────────┬───────────────────────────────────────────┘
              │ Total Budget: 2000ms
        ┌─────┴─────────────────────────────────┐
        ↓                                       ↓
┌──────────────────┐             ┌──────────────────────┐
│ Request         │             │ Response            │
├──────────────────┤             ├──────────────────────┤
│ Network: 50ms    │             │ LLM Output: 1200ms   │
│ Auth Check: 50ms │             │ Formatting: 100ms    │
│ DB Query: 100ms  │             │ Network: 50ms        │
│ Vector Search:   │             └──────────────────────┘
│   150ms          │                      TOTAL: 1350ms
│ Prompt Build:    │
│   100ms          │
└──────────────────┘
  TOTAL: 450ms

GRAND TOTAL: 450ms + 1350ms = 1800ms < 2000ms ✅
```

#### Optimization Techniques

**a) Streaming Responses**
```python
from fastapi.responses import StreamingResponse

@app.post("/chat/message")
async def chat(message: ChatMessage, user: User = Depends(get_current_user)):
    async def generate():
        # Don't wait for full response, stream tokens as they arrive
        async for token in llm.stream_completion(
            system_prompt=system_prompt,
            user_message=message.content
        ):
            # Send token immediately to frontend
            yield f"data: {json.dumps({'token': token})}\n\n"
    
    return StreamingResponse(generate(), media_type="text/event-stream")
```

**b) Caching Hot Data**
```python
import aioredis
from functools import wraps

redis_client = await aioredis.create_redis_pool('redis://localhost')

def cache_key(func_name, student_id, topic):
    return f"{func_name}:{student_id}:{topic}"

async def get_cached_profile(student_id: str):
    # Try cache first
    cached = await redis_client.get(f"profile:{student_id}")
    if cached:
        return json.loads(cached)
    
    # Cache miss: fetch from DB
    profile = await db.get_student_profile(student_id)
    
    # Store in cache (expire in 30 minutes)
    await redis_client.setex(
        f"profile:{student_id}",
        1800,  # 30 minutes
        json.dumps(profile)
    )
    
    return profile
```

**c) Parallel Requests**
```python
import asyncio

async def process_chat_request(message: str, student_id: str):
    # All of these happen in parallel
    profile_task = asyncio.create_task(get_student_profile(student_id))
    materials_task = asyncio.create_task(retrieve_materials(message))
    weak_topics_task = asyncio.create_task(get_weak_topics(student_id))
    
    # Wait for all to complete
    profile, materials, weak_topics = await asyncio.gather(
        profile_task,
        materials_task,
        weak_topics_task
    )
    
    # Construct prompt in parallel
    prompt = construct_prompt(profile, materials, weak_topics)
    
    return prompt
```

**d) Connection Pooling**
```python
from sqlalchemy.ext.asyncio import create_async_engine, AsyncSession
from sqlalchemy.pool import QueuePool

# Create engine with connection pooling
engine = create_async_engine(
    DATABASE_URL,
    echo=False,
    poolclass=QueuePool,
    pool_size=20,           # Minimum connections
    max_overflow=10,        # Maximum overflow
    pool_recycle=3600,      # Recycle connections every hour
    pool_pre_ping=True      # Verify connection before using
)

async def get_session() -> AsyncSession:
    async_session = sessionmaker(engine, class_=AsyncSession, expire_on_commit=False)
    async with async_session() as session:
        yield session
```

### 2. Database Query Optimization

#### Index Strategy

```sql
-- Fast authentication
CREATE INDEX idx_auth0_id ON students(auth0_id);

-- Recent interactions (sorting)
CREATE INDEX idx_interactions_student_created 
ON interactions(student_id, created_at DESC);

-- Vector search (pgvector)
CREATE INDEX idx_embeddings_vector 
ON embeddings USING ivfflat(embedding vector_cosine_ops)
WITH (lists=100);

-- Composite index for common queries
CREATE INDEX idx_topic_mastery_student_topic 
ON topic_mastery(student_id, topic_id);

-- Partial index (only active students)
CREATE INDEX idx_active_students 
ON students(id) 
WHERE active = true;
```

#### Query Optimization

```python
from sqlalchemy import select, func
from sqlalchemy.ext.asyncio import AsyncSession

async def get_student_weak_topics(session: AsyncSession, student_id: str):
    # ❌ SLOW: N+1 query (one query per topic)
    student = await session.get(Student, student_id)
    weak_topics = [
        tm for tm in student.topic_mastery 
        if tm.mastery_level < 0.5
    ]
    
    # ✅ FAST: Single query with join
    stmt = select(TopicMastery).where(
        (TopicMastery.student_id == student_id) &
        (TopicMastery.mastery_level < 0.5)
    ).order_by(TopicMastery.mastery_level)
    
    result = await session.execute(stmt)
    weak_topics = result.scalars().all()
    
    return weak_topics
```

#### Connection Health

```sql
-- Monitor slow queries
SELECT query, mean_time, stddev_time
FROM pg_stat_statements
WHERE mean_time > 100  -- Queries taking >100ms
ORDER BY mean_time DESC
LIMIT 10;

-- Find missing indexes
SELECT schemaname, tablename, indexname
FROM pg_indexes
WHERE schemaname != 'pg_catalog'
ORDER BY tablename;
```

### 3. Frontend Performance (FCP <1s)

#### Next.js Optimization

```typescript
// app/page.tsx
import dynamic from 'next/dynamic'
import { Suspense } from 'react'

// Code splitting: load ChatInterface only when needed
const ChatInterface = dynamic(() => import('@/components/ChatInterface'), {
  ssr: false,
  loading: () => <ChatSkeleton />
})

// Static generation with revalidation
export const revalidate = 3600  // Revalidate every hour

export default function Home() {
  return (
    <Suspense fallback={<Skeleton />}>
      <ChatInterface />
    </Suspense>
  )
}
```

#### Image Optimization

```typescript
import Image from 'next/image'

// ✅ FAST: Next.js Image component
<Image
  src="/explanation.png"
  alt="Binary Search Diagram"
  width={400}
  height={300}
  priority={true}  // Load immediately
/>

// ✅ Auto-generates responsive sizes:
// - 640px (mobile)
// - 1024px (tablet)
// - 1920px (desktop)
// Each optimized and WebP-encoded
```

### 4. Vector Search Optimization (<100ms)

#### Embedding Strategy

```python
from langchain.embeddings.openai import OpenAIEmbeddings
from langchain.vectorstores import Pinecone

# Use more efficient embedding model
embeddings = OpenAIEmbeddings(model="text-embedding-3-large")

# Batch embeddings for faster processing
documents_batch = documents[:100]  # Chunk size
embeddings_batch = embeddings.embed_documents(
    [doc.page_content for doc in documents_batch]
)  # Single API call for 100 documents

# Index with IVFFlat for speed (vs HNSW for accuracy)
vectorstore = Pinecone.from_documents(
    documents_batch,
    embeddings,
    index_name="edumind",
    # IVFFlat: faster search (100 lists)
    # vs HNSW: slower but more accurate
)
```

#### Query Optimization

```python
async def retrieve_with_reranking(
    query: str,
    student_id: str,
    k: int = 5
) -> List[Document]:
    # Retrieve more, then filter
    candidates = await vectorstore.similarity_search(query, k=k*3)
    
    # Rerank by student difficulty
    student = await db.get_student(student_id)
    reranked = sorted(
        candidates,
        key=lambda doc: abs(
            doc.metadata["difficulty"] - student.level
        )
    )
    
    return reranked[:k]
```

---

## 📊 MONITORING & OBSERVABILITY

### Metrics Collection (Prometheus)

```python
from prometheus_client import Counter, Histogram, Gauge
import time

# Response time histogram
http_request_duration = Histogram(
    'http_request_duration_seconds',
    'HTTP request latency',
    ['method', 'endpoint'],
    buckets=(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1.0, 2.5, 5.0)
)

# Request counter
http_requests_total = Counter(
    'http_requests_total',
    'Total HTTP requests',
    ['method', 'endpoint', 'status']
)

# Active connections gauge
http_connections_active = Gauge(
    'http_connections_active',
    'Active HTTP connections'
)

# Database connection pool
db_connections_active = Gauge(
    'db_connections_active',
    'Active database connections'
)

# Middleware to track metrics
@app.middleware("http")
async def track_metrics(request, call_next):
    start_time = time.time()
    http_connections_active.inc()
    
    response = await call_next(request)
    
    duration = time.time() - start_time
    http_request_duration.labels(
        method=request.method,
        endpoint=request.url.path
    ).observe(duration)
    
    http_requests_total.labels(
        method=request.method,
        endpoint=request.url.path,
        status=response.status_code
    ).inc()
    
    http_connections_active.dec()
    return response
```

### Grafana Dashboards

```json
{
  "dashboard": {
    "title": "EduMind - System Overview",
    "panels": [
      {
        "title": "Chat Response Time (P95)",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, http_request_duration_seconds{endpoint='/chat/message'})"
          }
        ]
      },
      {
        "title": "System Uptime %",
        "targets": [
          {
            "expr": "up{job='kubernetes'}"
          }
        ]
      },
      {
        "title": "Pod CPU Usage",
        "targets": [
          {
            "expr": "container_cpu_usage_seconds_total"
          }
        ]
      },
      {
        "title": "Pod Memory Usage",
        "targets": [
          {
            "expr": "container_memory_usage_bytes"
          }
        ]
      }
    ]
  }
}
```

### Distributed Tracing (Jaeger)

```python
from opentelemetry import trace, metrics
from opentelemetry.exporter.jaeger.thrift import JaegerExporter
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor

jaeger_exporter = JaegerExporter(
    agent_host_name="localhost",
    agent_port=6831,
)

trace.set_tracer_provider(TracerProvider())
trace.get_tracer_provider().add_span_processor(
    BatchSpanProcessor(jaeger_exporter)
)

tracer = trace.get_tracer(__name__)

@app.post("/chat/message")
async def chat(message: ChatMessage):
    with tracer.start_as_current_span("chat_request") as span:
        with tracer.start_as_current_span("auth_check"):
            # Auth code
            pass
        
        with tracer.start_as_current_span("retrieve_materials"):
            # RAG retrieval
            pass
        
        with tracer.start_as_current_span("llm_inference"):
            # LLM call
            pass
    
    # Jaeger shows:
    # - Total time: 1.8s
    # - auth_check: 50ms
    # - retrieve_materials: 150ms
    # - llm_inference: 1200ms
```

---

## 📈 LOAD TESTING

### Load Test Script (k6)

```javascript
// tests/load-test.js
import http from 'k6/http'
import { check, sleep } from 'k6'

export const options = {
  vus: 100,           // 100 virtual users
  duration: '10m',    // Run for 10 minutes
  ramps: [
    { duration: '2m', target: 10 },   // Ramp to 10
    { duration: '5m', target: 100 },  // Ramp to 100
    { duration: '2m', target: 10 },   // Ramp down to 10
    { duration: '1m', target: 0 }     // Stop
  ],
  thresholds: {
    http_req_duration: ['p(95)<2000', 'p(99)<3000'],  // 95% <2s, 99% <3s
    http_req_failed: ['rate<0.01'],                    // <1% errors
  },
}

export default function () {
  const studentId = `student_${__VU}`
  const token = getToken(studentId)
  
  const payload = JSON.stringify({
    content: 'Explain binary search algorithm'
  })
  
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
  }
  
  const response = http.post(
    'https://api.edumind.ai/chat/message',
    payload,
    params
  )
  
  check(response, {
    'status is 200': (r) => r.status === 200,
    'response time < 2s': (r) => r.timings.duration < 2000,
    'response contains content': (r) => r.body.includes('content'),
  })
  
  sleep(1)  // Wait 1 second between requests
}
```

### Load Test Results Target

```
Results After Optimization:

Concurrent Users: 1000
Duration: 30 minutes
Requests/sec: ~500

Latency:
├─ P50: 820ms ✅
├─ P95: 1850ms ✅ (target: <2000ms)
├─ P99: 2800ms ✅ (target: <3000ms)

Error Rate: 0.8% ✅ (target: <1%)

Resource Usage:
├─ CPU: 70% ✅ (target: <80%)
├─ Memory: 60% ✅ (target: <75%)
└─ Network: 450Mbps ✅
```

---

## 🔍 MONITORING CHECKLIST

### Daily Checks
- [ ] Availability: 99.95%+ uptime
- [ ] P95 latency: <2s for text, <5s for voice+visual
- [ ] Error rate: <1%
- [ ] Database: No slow queries
- [ ] Cache hit rate: >85%

### Weekly Checks
- [ ] Cost per student-hour: <$0.02
- [ ] Storage growth rate
- [ ] API quota usage (OpenAI, etc.)
- [ ] Security: No failed auth attempts

### Monthly Checks
- [ ] Capacity planning: Scaling headroom
- [ ] Cost trends: Any unexpected increases?
- [ ] Performance degradation: Trending up/down?
- [ ] Database bloat: Need VACUUM?

---

**Status**: ✅ Performance Plan Approved  
**Last Updated**: May 13, 2026
