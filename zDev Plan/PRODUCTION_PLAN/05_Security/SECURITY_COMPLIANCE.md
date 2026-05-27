# 🔐 SECURITY & COMPLIANCE STRATEGY
**Version**: 1.0.0  
**Status**: Commander-Approved  
**Date**: May 13, 2026  

---

## 🎯 SECURITY PILLARS

### 1. Authentication & Authorization
### 2. Data Security (Encryption, Anonymization)
### 3. Network Security (Firewall, TLS)
### 4. Vulnerability Management
### 5. Compliance (GDPR, CCPA, SOC 2)
### 6. Incident Response

---

## 🔑 AUTHENTICATION & AUTHORIZATION

### OAuth 2.0 Flow

```
┌─────────────┐
│   Student   │
│   Browser   │
└──────┬──────┘
       │ (1) Click "Login with Google"
       ↓
┌─────────────────┐
│ EduMind App     │ (2) Redirect to Google OAuth
├─────────────────┤     https://accounts.google.com/o/oauth2/v2/auth?
│ /login/callback │     client_id=...&redirect_uri=...
└────────┬────────┘
         │ (3) User logs in, grants permission
         ↓
┌──────────────────────┐
│  Google OAuth Server │
│  (returns code)      │
└────────┬─────────────┘
         │ (4) Code sent back to callback
         ↓
┌─────────────────────────────┐
│ Backend (FastAPI)           │
│ Exchange code for token     │
│ POST /oauth/token           │
├─────────────────────────────┤
│ GET user info from Google   │
│ Create JWT token for app    │
└────────┬────────────────────┘
         │ (5) JWT token in cookie (httpOnly)
         ↓
┌──────────────────┐
│ Student Browser  │
│ Token stored     │
│ (auto-refresh)   │
└──────────────────┘
```

### JWT Token Implementation

```python
from datetime import datetime, timedelta
from jose import JWTError, jwt
from pydantic import BaseModel

class Token(BaseModel):
    access_token: str
    token_type: str
    expires_in: int

class TokenData(BaseModel):
    sub: str  # student_id
    email: str
    role: str  # student, admin, instructor
    exp: datetime
    scopes: List[str]

SECRET_KEY = os.getenv("JWT_SECRET")  # From Key Vault
ALGORITHM = "HS256"

def create_access_token(student_id: str, email: str, roles: List[str]):
    to_encode = {
        "sub": student_id,
        "email": email,
        "role": roles[0] if roles else "student",
        "exp": datetime.utcnow() + timedelta(hours=1),
        "iat": datetime.utcnow(),
        "scopes": roles
    }
    encoded_jwt = jwt.encode(to_encode, SECRET_KEY, algorithm=ALGORITHM)
    return encoded_jwt

async def get_current_user(
    token: str = Depends(oauth2_scheme)
) -> TokenData:
    try:
        payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
        student_id: str = payload.get("sub")
        if student_id is None:
            raise HTTPException(status_code=401)
    except JWTError:
        raise HTTPException(status_code=401)
    
    user = await get_student(student_id)
    if user is None:
        raise HTTPException(status_code=401)
    
    return TokenData(**payload)

# Usage
@app.get("/profile")
async def get_profile(current_user: TokenData = Depends(get_current_user)):
    # Current user verified
    return {"student_id": current_user.sub, "email": current_user.email}
```

### Role-Based Access Control (RBAC)

```python
from enum import Enum

class Role(str, Enum):
    STUDENT = "student"
    INSTRUCTOR = "instructor"
    ADMIN = "admin"

def has_role(required_role: Role):
    async def role_checker(current_user: TokenData = Depends(get_current_user)):
        if current_user.role != required_role:
            raise HTTPException(status_code=403, detail="Insufficient permissions")
        return current_user
    return role_checker

# Usage
@app.get("/admin/users")
async def get_users(admin: TokenData = Depends(has_role(Role.ADMIN))):
    return db.get_all_students()

@app.post("/quizzes/{quiz_id}/results")
async def submit_quiz(
    quiz_id: str,
    student: TokenData = Depends(has_role(Role.STUDENT))
):
    # Only students can submit (not admin/instructor)
    return db.save_result(student.sub, quiz_id)
```

---

## 🔒 DATA SECURITY

### Encryption in Transit

```python
# SSL/TLS Configuration
import ssl
from fastapi import FastAPI
from fastapi.middleware.trustedhost import TrustedHostMiddleware

app = FastAPI()

# Only allow HTTPS
app.add_middleware(
    TrustedHostMiddleware,
    allowed_hosts=["api.edumind.ai", "*.edumind.ai"]
)

# HTTPS redirect
from fastapi.middleware.httpsredirect import HTTPSRedirectMiddleware
app.add_middleware(HTTPSRedirectMiddleware)

# Security headers
from fastapi.middleware.cors import CORSMiddleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["https://edumind.ai"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
    max_age=600
)

# Strict-Transport-Security header
@app.middleware("http")
async def add_security_headers(request, call_next):
    response = await call_next(request)
    response.headers["Strict-Transport-Security"] = "max-age=31536000; includeSubDomains"
    response.headers["X-Content-Type-Options"] = "nosniff"
    response.headers["X-Frame-Options"] = "DENY"
    response.headers["Content-Security-Policy"] = "default-src 'self'"
    return response
```

### Encryption at Rest

```python
# PostgreSQL: Encrypt sensitive columns
from sqlalchemy import Column, String
from sqlalchemy.orm import declarative_base
from cryptography.fernet import Fernet

Base = declarative_base()
encryption_key = os.getenv("ENCRYPTION_KEY").encode()
cipher_suite = Fernet(encryption_key)

class Student(Base):
    __tablename__ = "students"
    
    id = Column(String, primary_key=True)
    email = Column(String, index=True)
    
    # Encrypted: phone number, address (PII)
    _phone_encrypted = Column(String)
    _address_encrypted = Column(String)
    
    @property
    def phone(self):
        if self._phone_encrypted:
            return cipher_suite.decrypt(self._phone_encrypted).decode()
        return None
    
    @phone.setter
    def phone(self, value):
        if value:
            self._phone_encrypted = cipher_suite.encrypt(value.encode())

# Azure SQL: Transparent Data Encryption (TDE)
# Azure handles encryption automatically
```

### Data Anonymization & Pseudonymization

```python
import hashlib

def anonymize_student_data(student_id: str):
    """Remove PII while keeping learning analytics"""
    
    student = db.get_student(student_id)
    
    # Hash email (can't reverse)
    hashed_email = hashlib.sha256(student.email.encode()).hexdigest()
    
    # Keep: learning progress, quiz scores (no identifying info)
    # Remove: name, email, phone, address
    
    anonymized = {
        "student_hash": hashed_email,
        "topic_mastery": student.topic_mastery,
        "quiz_scores": student.quiz_scores,
        "engagement_metrics": student.engagement_metrics
        # NO: name, email, phone, location
    }
    
    return anonymized

def pseudonymize_dataset_for_research():
    """Create research dataset with pseudonyms"""
    
    all_students = db.get_all_students()
    
    for i, student in enumerate(all_students):
        # Replace ID with pseudonym
        pseudonym = f"Student_{i:06d}"  # Student_000001, Student_000002...
        
        yield {
            "pseudonym": pseudonym,
            "cohort": student.signup_date.year,
            "topics_studied": len(student.topic_mastery),
            "avg_quiz_score": np.mean(student.quiz_scores),
            "engagement_level": student.profile.engagement_level
        }
```

---

## 🛡️ NETWORK SECURITY

### Web Application Firewall (WAF)

```yaml
# Azure WAF Rules
apiVersion: networking.azure.com/v1
kind: AzureFrontDoorWAFPolicy
metadata:
  name: edumind-waf
spec:
  rules:
  # SQL Injection Protection
  - name: SQLInjectionProtection
    priority: 1
    ruleSetType: OWASP
    ruleSetVersion: "3.1"
    action: Block
  
  # XSS Protection
  - name: XSSProtection
    priority: 2
    ruleSetType: OWASP
    action: Block
  
  # Rate Limiting: 100 requests per minute
  - name: RateLimiting
    priority: 3
    action: Block
    rateLimit:
      duration: 60
      threshold: 100
  
  # Geo-blocking (optional)
  - name: GeoBlocking
    priority: 4
    action: Block
    matchConditions:
    - matchVariable: SocketAddr
      operator: GeoMatch
      negateCondition: true
      matchValues:
      - US
      - IN
      - EU
```

### DDoS Protection

```bash
# Azure DDoS Protection Standard
az network ddos-protection create \
  --resource-group EduMind \
  --name edumind-ddos-protection \
  --location eastus

# Enable on VNet
az network vnet update \
  --resource-group EduMind \
  --name edumind-vnet \
  --ddos-protection-plan edumind-ddos-protection
```

### Network Policies (Kubernetes)

```yaml
# NetworkPolicy: restrict traffic
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: chat-service-policy
  namespace: production
spec:
  podSelector:
    matchLabels:
      app: chat-service
  
  policyTypes:
  - Ingress
  - Egress
  
  ingress:
  # Allow from ingress controller only
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8000
  
  egress:
  # Allow to databases
  - to:
    - podSelector:
        matchLabels:
          app: postgres
    ports:
    - protocol: TCP
      port: 5432
  
  # Allow to redis
  - to:
    - podSelector:
        matchLabels:
          app: redis
    ports:
    - protocol: TCP
      port: 6379
  
  # Allow DNS
  - to:
    - namespaceSelector: {}
      podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
```

---

## 🔍 VULNERABILITY MANAGEMENT

### Dependency Scanning

```yaml
# GitHub Dependabot
version: 2
updates:
  - package-ecosystem: "pip"
    directory: "/"
    schedule:
      interval: "weekly"
    allow:
      - dependency-type: "direct"
    reviewers:
      - "security-team"

  - package-ecosystem: "npm"
    directory: "/frontend"
    schedule:
      interval: "weekly"
```

### Vulnerability Disclosure

```bash
# Scan with Snyk
snyk test --all-projects

# OWASP Dependency Check
dependency-check \
  --project "EduMind" \
  --scan . \
  --format HTML \
  --out reports/

# Trivy container scanning
trivy image edumindregistry.azurecr.io/chat-service:latest
```

### Penetration Testing

- **Frequency**: Quarterly
- **Scope**: All public APIs
- **Checklist**:
  - [ ] SQL Injection
  - [ ] XSS
  - [ ] CSRF
  - [ ] Broken Authentication
  - [ ] Sensitive Data Exposure
  - [ ] XML External Entities
  - [ ] Broken Access Control
  - [ ] Security Misconfiguration
  - [ ] Insecure Deserialization
  - [ ] Using Components with Known Vulnerabilities

---

## 📋 COMPLIANCE: GDPR / CCPA / SOC 2

### GDPR Compliance (Student Data)

```python
class GDPRCompliance:
    """GDPR Article 13-15: Right to be Informed, Right of Access"""
    
    async def export_student_data(self, student_id: str) -> dict:
        """Right to Data Portability (Article 20)"""
        
        student = await db.get_student(student_id)
        
        data = {
            "personal_data": {
                "id": student.id,
                "email": student.email,
                "name": student.first_name + " " + student.last_name,
                "signup_date": student.created_at
            },
            "profile_data": {
                "learning_style": student.profile.learning_style,
                "pace": student.profile.pace,
                "subjects": student.profile.subjects
            },
            "interaction_data": [
                {
                    "timestamp": i.created_at,
                    "type": i.interaction_type,
                    "duration": i.duration
                }
                for i in student.interactions
            ]
        }
        
        # Return as JSON for portability
        return json.dumps(data, indent=2)
    
    async def delete_student_data(self, student_id: str):
        """Right to be Forgotten (Article 17)"""
        
        # Find all data related to student
        student = await db.get_student(student_id)
        
        # Delete in correct order (foreign key constraints)
        await db.delete_interactions(student_id)
        await db.delete_quiz_results(student_id)
        await db.delete_topic_mastery(student_id)
        await db.delete_student_profile(student_id)
        await db.delete_student(student_id)
        
        # Log deletion for audit
        logger.info(f"Student {student_id} data deleted per GDPR Article 17")
```

### Data Retention Policy

```yaml
# Data retention rules
retention:
  student_profiles:
    duration: indefinite  # Until deletion request
    deletion: right-to-forget
  
  learning_interactions:
    duration: 5 years  # For analytics
    deletion: right-to-forget
  
  quiz_results:
    duration: 7 years  # Legal retention
    deletion: right-to-forget
  
  system_logs:
    duration: 90 days  # Security
    deletion: automatic
  
  cookies:
    session_cookies: 1 hour  # Auto-expire
    analytics_cookies: 1 year  # GDPR opt-in required
```

### Consent Management

```python
@app.post("/gdpr/consent")
async def update_consent(
    student_id: str,
    consent_data: ConsentModel,
    current_user: TokenData = Depends(get_current_user)
):
    """Update GDPR consent preferences"""
    
    if current_user.sub != student_id:
        raise HTTPException(status_code=403)
    
    consent = {
        "marketing_emails": consent_data.marketing_emails,
        "analytics_tracking": consent_data.analytics_tracking,
        "data_sharing": consent_data.data_sharing,
        "timestamp": datetime.utcnow(),
        "ip_address": request.client.host
    }
    
    await db.save_consent(student_id, consent)
    
    return {"message": "Consent preferences updated"}
```

---

## 🚨 INCIDENT RESPONSE PLAN

### Incident Severity Levels

| Level | Definition | Response Time | Escalation |
|-------|-----------|-----------------|-----------|
| **P1** | Data breach, service down | <15 min | CEO, Legal |
| **P2** | API errors, auth issues | <30 min | Engineering Lead |
| **P3** | Degraded performance | <1 hour | On-call |
| **P4** | Minor bugs, typos | <4 hours | Backlog |

### P1 Incident Checklist

```markdown
# P1 Incident Response

## Immediate (0-5 min)
- [ ] Page on-call engineer
- [ ] Page security team (if breach suspected)
- [ ] Open incident channel in Slack
- [ ] Start incident timer
- [ ] Notify CEO/Legal (if P1)

## Investigation (5-30 min)
- [ ] What systems affected?
- [ ] How many students impacted?
- [ ] Root cause (initial guess)?
- [ ] Is data exposed?
- [ ] Should we go offline to prevent further damage?

## Containment (30-60 min)
- [ ] Isolate affected systems
- [ ] Block malicious traffic (WAF)
- [ ] Rollback last deployment (if applicable)
- [ ] Scale up systems if overloaded

## Communication (ongoing)
- [ ] Update status page
- [ ] Notify affected students (email)
- [ ] Update incident channel every 15 min

## Recovery (60-120 min)
- [ ] Restore from backup (if needed)
- [ ] Validate fix
- [ ] Gradual traffic restoration
- [ ] Monitor for 30 minutes

## Post-Incident (next day)
- [ ] Root cause analysis
- [ ] Preventive measures
- [ ] Runbook update
- [ ] Team debrief
```

---

## 🔔 SECURITY MONITORING

### Real-time Alerts

```yaml
# Alert rules
alerts:
  - name: UnusualLoginActivity
    condition: login_failures > 5 in 5_minutes
    actions:
      - slack: @security-team
      - block_ip: true
  
  - name: HighErrorRate
    condition: error_rate > 1% for 10_minutes
    actions:
      - page_on_call: true
      - slack: @engineering-team
  
  - name: DatabaseSlowQueries
    condition: query_duration_ms > 5000 for 5_minutes
    actions:
      - slack: @database-team
      - auto_scale: true
  
  - name: DDoSDetected
    condition: request_rate > 10000/sec from single_ip
    actions:
      - block_ip: true
      - alert_security: immediate
```

---

**Status**: ✅ Security Plan Approved  
**Compliance**: GDPR, CCPA, SOC 2 (on roadmap)  
**Last Updated**: May 13, 2026
