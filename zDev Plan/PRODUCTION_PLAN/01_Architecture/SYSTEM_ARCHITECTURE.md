# 🏗️ ARCHITECTURE DESIGN - EduMind AI
**Version**: 1.0.0  
**Status**: Commander-Approved  
**Last Updated**: May 13, 2026  

---

## 📐 SYSTEM ARCHITECTURE OVERVIEW

```
┌─────────────────────────────────────────────────────────────────┐
│                      FRONTEND LAYER                              │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Next.js 14 + TypeScript + TailwindCSS                   │   │
│  │ - Web UI (React Components)                             │   │
│  │ - Real-time Chat Interface                              │   │
│  │ - Voice/Visual Interaction                              │   │
│  │ - Student Dashboard & Progress Tracking                 │   │
│  └──────────────────────────────────────────────────────────┘   │
└────────────────┬────────────────────────────────────────────────┘
                 │ REST API + WebSocket
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│              API GATEWAY & LOAD BALANCER                         │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Azure Load Balancer + WAF + SSL/TLS                     │   │
│  │ - Request routing                                        │   │
│  │ - Rate limiting                                          │   │
│  │ - DDoS protection                                        │   │
│  │ - TLS termination                                        │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Go Gateway / Hot-Path Services                           │   │
│  │ - Low-latency auth checks                                │   │
│  │ - WebSocket fanout                                       │   │
│  │ - Stream routing + rate limiting                         │   │
│  └──────────────────────────────────────────────────────────┘   │
└────────────────┬────────────────────────────────────────────────┘
                 │
        ┌────────┴────────┬──────────────┬──────────────┐
        ↓                 ↓              ↓              ↓
┌──────────────┐  ┌──────────────┐ ┌──────────┐ ┌──────────────┐
│ Auth Service │  │ Chat Service │ │ Analytics│ │ Admin API    │
│ (Go)         │  │ (FastAPI)    │ │ (FastAPI)│ │ (Go)         │
└──────────────┘  └──────────────┘ └──────────┘ └──────────────┘
        │                 │              │              │
        └────────┬────────┴──────────────┴──────────────┘
                 │
        ┌────────↓────────────────┐
        │   MESSAGE QUEUE         │
        │  Apache Kafka/Redpanda  │
        │  - Event streaming      │
        │  - Async processing     │
        │  - Analytics triggers   │
        └────────┬────────────────┘
                 │
    ┌────────────┼────────────────┐
    ↓            ↓                ↓
┌──────────┐ ┌──────────────┐ ┌──────────────┐
│ Cache    │ │ Data Lake    │ │ Notification │
│ (Redis)  │ │ (S3/Blob)    │ │ Service      │
└──────────┘ └──────────────┘ └──────────────┘
    │            │                │
    └────────────┼────────────────┘
                 │
    ┌────────────↓────────────────┐
    │   DATA LAYER               │
    │ ┌────────────────────────┐ │
    │ │ PostgreSQL 16          │ │
    │ │ - Student Profiles     │ │
    │ │ - Learning History     │ │
    │ │ - Progress Tracking    │ │
    │ │ - Vector Search (pgv)  │ │
    │ └────────────────────────┘ │
    │ ┌────────────────────────┐ │
    │ │ Qdrant/Pinecone        │ │
    │ │ - Vector DB            │ │
    │ │ - Semantic Search      │ │
    │ │ - RAG Storage          │ │
    │ └────────────────────────┘ │
    └────────────────────────────┘
                 │
┌────────────────↓──────────────────────┐
│    AI/ML INFERENCE LAYER              │
│  ┌──────────────────────────────────┐ │
│  │ Azure OpenAI (GPT-4o, Embedding) │ │
│  │ - LLM inference                  │ │
│  │ - Multimodal processing          │ │
│  │ - Fine-tuned models              │ │
│  └──────────────────────────────────┘ │
│  ┌──────────────────────────────────┐ │
│  │ Whisper (Voice-to-Text)          │ │
│  │ - Speech recognition             │ │
│  │ - Real-time transcription        │ │
│  └──────────────────────────────────┘ │
│  ┌──────────────────────────────────┐ │
│  │ DALL-E (Visual Generation)       │ │
│  │ - Diagram generation             │ │
│  │ - Concept visualization          │ │
│  └──────────────────────────────────┘ │
└──────────────────────────────────────┘
                 │
    ┌────────────↓────────────────┐
    │ OBSERVABILITY LAYER        │
    │ ┌──────────────────────┐   │
    │ │ Prometheus + Grafana │   │
    │ │ - Metrics tracking   │   │
    │ │ - Dashboards         │   │
    │ │ - Alerting           │   │
    │ └──────────────────────┘   │
    │ ┌──────────────────────┐   │
    │ │ ELK Stack            │   │
    │ │ - Centralized logs   │   │
    │ │ - Full-text search   │   │
    │ │ - Audit trails       │   │
    │ └──────────────────────┘   │
    │ ┌──────────────────────┐   │
    │ │ Jaeger               │   │
    │ │ - Distributed tracing│   │
    │ │ - Latency analysis   │   │
    │ └──────────────────────┘   │
    └────────────────────────────┘
```

---

## 🔄 REQUEST FLOW (Chat Interaction Example)

### Scenario: Student asks "Explain Binary Search"

```
1. Frontend (Next.js)
   └─→ Captures voice/text input
       └─→ Sends to API Gateway

2. API Gateway
   └─→ Rate limiting check
       └─→ Auth validation (JWT)
           └─→ Routes to Chat Service

3. Chat Service (FastAPI/Python)
   ├─→ Step 1: Extract student ID from token
   ├─→ Step 2: Load student profile from PostgreSQL
   │           (weak topics, learning style, speed)
   ├─→ Step 3: Query vector DB for relevant learning materials
   │           (RAG retrieval using embeddings)
   ├─→ Step 4: Construct personalized prompt
   │           "Student has weak DP. Prefers visual. Medium speed."
   ├─→ Step 5: Call GPT-4o with context
   │           ├─→ System prompt (personalization rules)
   │           ├─→ Student profile (weak/strong topics)
   │           ├─→ Retrieved context (relevant materials)
   │           └─→ User question
   ├─→ Step 6: Stream response back (WebSocket)
   │           └─→ Real-time chat UI update
   ├─→ Step 7: Generate visuals (DALL-E)
   │           └─→ Diagrams for explanation
   └─→ Step 8: Publish event to Kafka
               (learning event for analytics)

   Gateway and auth checks are handled by Go hot-path services before the request reaches Python.

4. Event Processing (Kafka Consumer)
   └─→ Update learning profile
       └─→ Store interaction in PostgreSQL
           └─→ Trigger analytics pipeline
               └─→ Calculate engagement metrics

5. Response Time: <2 seconds (P95)
   ├─→ Auth: <50ms
   ├─→ Profile load: <100ms
   ├─→ Vector search: <150ms
   ├─→ LLM inference: <1.2s
   ├─→ Visual generation: <500ms (async)
   └─→ Streaming + overhead: <100ms
```

---

## 🧠 AI PIPELINE ARCHITECTURE

### RAG (Retrieval-Augmented Generation) System

```
Knowledge Base
    ↓
┌─────────────────────────────────────┐
│ Document Processing                 │
│ - Parse textbooks, tutorials        │
│ - Extract key concepts              │
│ - Create learning chunks            │
│ - Tag by topic/difficulty           │
└────────────────┬────────────────────┘
                 ↓
         ┌───────────────┐
         │ Embedding     │
         │ Engine        │
         │ (OpenAI)      │
         └───────┬───────┘
                 ↓
    ┌────────────────────────────┐
    │ Vector Store               │
    │ (Qdrant/Pinecone)          │
    │ - 10M+ educational vectors │
    │ - Indexed by topic         │
    │ - <50ms retrieval          │
    └────────────────────────────┘
                 ↑
                 │ (Retrieval)
                 │
    Student Question (Text/Voice)
         ↓
    ┌──────────────────────────┐
    │ Query Embedding          │
    │ - Convert to vector      │
    │ - Semantic understanding │
    └──────────┬───────────────┘
               ↓
    ┌──────────────────────────┐
    │ Semantic Search          │
    │ (Vector Similarity)      │
    │ - Top-K results          │
    │ - Relevance scoring      │
    └──────────┬───────────────┘
               ↓
    ┌──────────────────────────┐
    │ Context Assembly         │
    │ - Retrieved chunks       │
    │ - Student profile        │
    │ - Learning history       │
    │ - Topic dependencies     │
    └──────────┬───────────────┘
               ↓
    ┌──────────────────────────┐
    │ LLM (GPT-4o)             │
    │ - System prompt (role)   │
    │ - Context (knowledge)    │
    │ - Student profile        │
    │ - User question          │
    │ → Personalized response  │
    └──────────┬───────────────┘
               ↓
    ┌──────────────────────────┐
    │ Response Generation      │
    │ - Stream to frontend     │
    │ - Generate visuals       │
    │ - Text-to-speech (TTS)   │
    └──────────────────────────┘
```

---

## 👤 STUDENT PERSONALIZATION ENGINE

### Data Model

```javascript
{
  "studentId": "uuid",
  "email": "student@example.com",
  "profile": {
    "learningStyle": "visual|kinesthetic|auditory",
    "pace": "slow|medium|fast",
    "confidence": 0-10,
    "engagementLevel": "low|medium|high"
  },
  "skillGraph": {
    "dataStructures": {
      "arrays": { mastery: 0.85, lastReviewed: "2024-05-10" },
      "linkedLists": { mastery: 0.45, lastReviewed: "2024-04-25" },
      "binaryTrees": { mastery: 0.60, lastReviewed: "2024-05-01" },
      "graphs": { mastery: 0.30, lastReviewed: "2024-04-15" },
      "dynamicProgramming": { mastery: 0.20, lastReviewed: "2024-03-30" }
    },
    "algorithms": { /* similar structure */ },
    "systemDesign": { /* similar structure */ }
  },
  "learningHistory": {
    "totalSessionsCompleted": 45,
    "totalTimeSpent": 12600, // seconds
    "mistakePatterns": [
      { topic: "DP", frequency: 8, type: "subproblemDecomposition" },
      { topic: "Graphs", frequency: 5, type: "depthFirstSearch" }
    ],
    "conceptsNeedingReview": ["DP", "Graphs", "Heaps"]
  },
  "adaptationRules": {
    "whenDifficult": "showVisualDiagram,slowPace,extraExamples",
    "whenConfident": "increaseDifficulty,skipBasics,jumpToAdvanced",
    "revisionSchedule": "spaced-repetition"
  },
  "recommendedTopics": [
    { topic: "DynamicProgramming", reason: "weak_area", priority: "high" },
    { topic: "GraphTraversal", reason: "prerequisite", priority: "medium" }
  ]
}
```

### Adaptation Logic

```python
def get_personalized_explanation(student_id, topic):
    student = db.get_student(student_id)
    
    # Get topic mastery
    mastery = student.skillGraph[topic].mastery
    
    # Personalize based on learning style
    if student.learningStyle == "visual":
        include = ["diagrams", "flowcharts", "animations"]
    elif student.learningStyle == "kinesthetic":
        include = ["coding_problems", "debugging_tasks", "refactoring"]
    
    # Adjust difficulty
    if mastery < 0.3:
        difficulty = "beginner"
        examples = 3
    elif mastery < 0.7:
        difficulty = "intermediate"
        examples = 2
    else:
        difficulty = "advanced"
        examples = 1
    
    # Construct context for LLM
    context = {
        "studentProfile": student,
        "topicMastery": mastery,
        "recommendedStyle": include,
        "difficulty": difficulty,
        "examplesCount": examples,
        "relatedWeakTopics": student.getWeakTopics(),
        "prerequisites": get_prerequisites(topic)
    }
    
    # Generate explanation
    response = llm.generate(
        system_prompt=PERSONALIZATION_SYSTEM_PROMPT,
        context=context,
        user_question=user_input
    )
    
    return response
```

---

## 🔐 SECURITY ARCHITECTURE

### Authentication Flow

```
┌──────────────────────┐
│  Student Login       │
│  (OAuth 2.0)         │
└──────────┬───────────┘
           ↓
┌──────────────────────────────────┐
│ Auth Provider                    │
│ (Auth0/Azure AD)                 │
│ - MFA enabled                    │
│ - Device verification            │
│ - Suspicious activity detection  │
└──────────┬───────────────────────┘
           ↓
┌──────────────────────────────────┐
│ JWT Token Generation             │
│ - Exp: 1 hour                    │
│ - Refresh: 7 days                │
│ - Custom claims (role, scope)    │
└──────────┬───────────────────────┘
           ↓
┌──────────────────────────────────┐
│ Token Storage (Secure)           │
│ - HttpOnly cookie (XSS protect)  │
│ - SameSite=Strict (CSRF protect) │
│ - Secure flag (HTTPS only)       │
└──────────┬───────────────────────┘
           ↓
┌──────────────────────────────────┐
│ API Request with Token           │
│ Authorization: Bearer <JWT>      │
└──────────┬───────────────────────┘
           ↓
┌──────────────────────────────────┐
│ Token Verification (FastAPI)     │
│ - Signature validation           │
│ - Expiration check               │
│ - Scopes validation              │
│ - Rate limiting per user         │
└──────────┬───────────────────────┘
           ↓
┌──────────────────────────────────┐
│ Request Processing               │
│ - Role-based access (RBAC)       │
│ - Resource-level authorization   │
│ - Audit logging                  │
└──────────────────────────────────┘
```

### Data Security

| Layer | Protection |
|-------|-----------|
| **Transit** | TLS 1.3, HTTPS only, HSTS header |
| **At Rest** | AES-256 encryption, HSM key management |
| **Database** | Encrypted columns (PII), Row-level security |
| **Secrets** | Azure Key Vault, never in code/logs |
| **API Keys** | Rotated every 90 days, rate limited |
| **Audit Trail** | All modifications logged with timestamp+user |

---

## ⚡ PERFORMANCE OPTIMIZATION STRATEGIES

### 1. Response Time Optimization (<2s for text)

```
Request Timeline:
├─ Auth verification: <50ms (JWT sig validation)
├─ Student profile load: <100ms (Redis cache)
├─ Vector search: <150ms (Qdrant optimized)
├─ LLM inference: <1200ms (streaming)
├─ Response formatting: <100ms
└─ Network latency: <100ms
────────────────────────────
TOTAL: <1700ms (< 2s target)
```

### 2. Caching Strategy

```
Cache Layers:
1. Browser Cache (Next.js)
   - Static assets: 365 days
   - API responses: 5 minutes

2. CDN Cache (Vercel Edge)
   - HTML: 60 seconds
   - Assets: 1 year

3. Application Cache (Redis)
   - Student profile: 1 hour
   - Topic materials: 24 hours
   - Embeddings: 7 days

4. Database Cache (PostgreSQL)
   - Query result caching
   - Index optimization
```

### 3. Database Optimization

```sql
-- Index strategy
CREATE INDEX ON students(id) WHERE active = true;
CREATE INDEX ON interactions(student_id, created_at DESC);
CREATE EXTENSION pgvector;
CREATE INDEX ON embeddings USING ivfflat (embedding opclass=vector_cosine_ops);

-- Query optimization
EXPLAIN ANALYZE
SELECT * FROM interactions 
WHERE student_id = $1 
ORDER BY created_at DESC 
LIMIT 100;
```

### 4. Horizontal Scaling (Kubernetes)

```yaml
# Horizontal Pod Autoscaling
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: chat-service-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: chat-service
  minReplicas: 3
  maxReplicas: 100
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

---

## 📊 SCALABILITY ROADMAP

| Users | Infrastructure | Challenges | Solutions |
|-------|-----------------|-----------|-----------|
| **10K** | 3 API pods, 1 DB | Basic setup | Local caching |
| **50K** | 10 API pods, DB replication | Cache misses | Redis cluster |
| **100K** | 20 API pods, Read replicas | Vector search latency | Qdrant sharding |
| **500K** | 50+ pods, Multi-region | Cost explosion | Reserved capacity |
| **1M+** | Global CDN, Multi-cloud | Complexity | GitOps automation |

---

## 🚀 DEPLOYMENT MODEL

### Blue-Green Deployment

```
Current Production (Blue)
    ↓
Deploy to New Environment (Green)
    ↓
Run Smoke Tests
    ↓
Route 10% Traffic to Green
    ↓
Monitor Metrics (5 minutes)
    ↓
Success? Route 100% to Green
    ↓
Keep Blue as Rollback
```

### Rollback Strategy

```
Failure Detected
    ↓
Immediate Alert
    ↓
Analyze Error
    ↓
Route 100% Back to Blue
    ↓
Recovery Time: <2 minutes
```

---

**Status**: ✅ Architecture Approved for Implementation  
**Last Updated**: May 13, 2026
