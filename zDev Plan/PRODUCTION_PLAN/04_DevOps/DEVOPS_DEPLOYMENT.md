# 🚀 DEVOPS & DEPLOYMENT STRATEGY
**Version**: 1.0.0  
**Status**: Commander-Approved  
**Date**: May 13, 2026  

---

## 📦 CONTAINERIZATION & DEPLOYMENT

### Docker Strategy

```dockerfile
# Dockerfile (Multi-stage build for small images)
FROM python:3.12-slim as builder

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir --user -r requirements.txt

FROM python:3.12-slim
COPY --from=builder /root/.local /root/.local
ENV PATH=/root/.local/bin:$PATH
COPY . .

CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
```

**Image Size Optimization**:
- `FROM python:3.12-slim`: 150MB (vs 1GB for full image)
- Multi-stage build: 30% smaller final image
- Result: 280MB final image (OK for high-frequency pulls)

### Container Registry

```bash
# Azure Container Registry
az acr create \
  --resource-group EduMind \
  --name edumindregistry \
  --sku Standard

# Push image
docker tag edumind:1.0.0 edumindregistry.azurecr.io/chat-service:1.0.0
docker push edumindregistry.azurecr.io/chat-service:1.0.0

# Enable webhook for auto-deployment
az acr webhook create \
  --registry edumindregistry \
  --name edumindpush \
  --actions push \
  --uri $WEBHOOK_URL
```

---

## ☸️ KUBERNETES DEPLOYMENT

### Deployment Manifest

```yaml
# deployments/chat-service.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: chat-service
  namespace: production
spec:
  replicas: 5  # Min 5 for HA
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1       # Add 1 pod at a time
      maxUnavailable: 0 # Zero downtime deployment
  
  selector:
    matchLabels:
      app: chat-service
  
  template:
    metadata:
      labels:
        app: chat-service
        version: "1.0.0"
    
    spec:
      # Anti-affinity: spread pods across nodes
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchExpressions:
                - key: app
                  operator: In
                  values:
                  - chat-service
              topologyKey: kubernetes.io/hostname
      
      containers:
      - name: chat-service
        image: edumindregistry.azurecr.io/chat-service:1.0.0
        imagePullPolicy: IfNotPresent
        
        ports:
        - name: http
          containerPort: 8000
        - name: metrics
          containerPort: 9090
        
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-credentials
              key: connection-string
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: api-keys
              key: openai
        - name: REDIS_URL
          valueFrom:
            configMapKeyRef:
              name: redis-config
              key: url
        
        # Readiness probe: can handle requests?
        readinessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 10
          periodSeconds: 5
          timeoutSeconds: 2
        
        # Liveness probe: is pod alive?
        livenessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 30
          periodSeconds: 10
          failureThreshold: 3
        
        # Resource limits and requests
        resources:
          requests:
            cpu: 500m        # Minimum CPU
            memory: 512Mi    # Minimum memory
          limits:
            cpu: 2000m       # Maximum CPU
            memory: 2Gi      # Maximum memory
        
        # Security context
        securityContext:
          allowPrivilegeEscalation: false
          runAsNonRoot: true
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
        
        # Volume mount for temp files
        volumeMounts:
        - name: tmp
          mountPath: /tmp
      
      volumes:
      - name: tmp
        emptyDir: {}
      
      # Pod restart policy
      restartPolicy: Always
      
      # Terminate gracefully (wait for requests to finish)
      terminationGracePeriodSeconds: 30
      
      # Image pull secrets for private registry
      imagePullSecrets:
      - name: acr-credentials
```

### Service Definition

```yaml
# services/chat-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: chat-service
  namespace: production
spec:
  type: ClusterIP  # Internal service
  selector:
    app: chat-service
  ports:
  - name: http
    port: 8000
    targetPort: 8000
  - name: metrics
    port: 9090
    targetPort: 9090
```

### Ingress (External API Gateway)

```yaml
# ingress/api-gateway.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: api-gateway
  namespace: production
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  ingressClassName: nginx
  tls:
  - hosts:
    - api.edumind.ai
    secretName: edumind-tls-cert
  
  rules:
  - host: api.edumind.ai
    http:
      paths:
      - path: /chat
        pathType: Prefix
        backend:
          service:
            name: chat-service
            port:
              number: 8000
      - path: /auth
        pathType: Prefix
        backend:
          service:
            name: auth-service
            port:
              number: 8000
      - path: /analytics
        pathType: Prefix
        backend:
          service:
            name: analytics-service
            port:
              number: 8000
```

---

## 🔄 CI/CD PIPELINE (GitHub Actions)

```yaml
# .github/workflows/deploy.yml
name: Deploy to Production

on:
  push:
    branches:
      - main
    paths:
      - 'backend/**'
      - 'frontend/**'
      - 'Dockerfile'
      - '.github/workflows/**'

env:
  REGISTRY: edumindregistry.azurecr.io
  IMAGE_NAME: edumind

jobs:
  build:
    runs-on: ubuntu-latest
    outputs:
      image_tag: ${{ steps.meta.outputs.tags }}
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Docker
      uses: docker/setup-buildx-action@v2
    
    - name: Log in to registry
      uses: docker/login-action@v2
      with:
        registry: ${{ env.REGISTRY }}
        username: ${{ secrets.ACR_USERNAME }}
        password: ${{ secrets.ACR_PASSWORD }}
    
    - name: Extract metadata
      id: meta
      uses: docker/metadata-action@v4
      with:
        images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
        tags: |
          type=ref,event=branch
          type=semver,pattern={{version}}
          type=semver,pattern={{major}}.{{minor}}
    
    - name: Build and push Docker image
      uses: docker/build-push-action@v4
      with:
        context: .
        push: true
        tags: ${{ steps.meta.outputs.tags }}
        labels: ${{ steps.meta.outputs.labels }}
        cache-from: type=registry,ref=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:buildcache
        cache-to: type=registry,ref=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:buildcache,mode=max

  test:
    runs-on: ubuntu-latest
    needs: build
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Python
      uses: actions/setup-python@v4
      with:
        python-version: '3.12'
    
    - name: Install dependencies
      run: |
        python -m pip install --upgrade pip
        pip install -r requirements.txt
        pip install pytest pytest-cov
    
    - name: Run unit tests
      run: pytest tests/unit --cov --cov-report=xml
    
    - name: Upload coverage
      uses: codecov/codecov-action@v3
      with:
        files: ./coverage.xml

  security-scan:
    runs-on: ubuntu-latest
    needs: build
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Run Snyk scan
      uses: snyk/actions/python@master
      env:
        SNYK_TOKEN: ${{ secrets.SNYK_TOKEN }}
    
    - name: OWASP dependency check
      uses: jeremylong/DependencyCheck_Action@main
      with:
        project: 'EduMind'
        path: '.'

  deploy-staging:
    runs-on: ubuntu-latest
    needs: [build, test, security-scan]
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up kubectl
      uses: azure/setup-kubectl@v3
    
    - name: Connect to AKS cluster
      run: |
        az login --service-principal \
          -u ${{ secrets.AZURE_CLIENT_ID }} \
          -p ${{ secrets.AZURE_CLIENT_SECRET }} \
          --tenant ${{ secrets.AZURE_TENANT_ID }}
        
        az aks get-credentials \
          --resource-group EduMind \
          --name edumind-aks-staging
    
    - name: Deploy to staging
      run: |
        kubectl set image deployment/chat-service \
          chat-service=${{ needs.build.outputs.image_tag }} \
          --record \
          --namespace staging
        
        kubectl rollout status deployment/chat-service -n staging

  smoke-tests:
    runs-on: ubuntu-latest
    needs: deploy-staging
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Run smoke tests
      run: |
        npm install -g k6
        k6 run tests/smoke-tests.js \
          --vus 10 \
          --duration 2m \
          --stage staging

  deploy-production:
    runs-on: ubuntu-latest
    needs: [build, smoke-tests]
    if: github.ref == 'refs/heads/main'
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Connect to AKS cluster
      run: |
        az aks get-credentials \
          --resource-group EduMind \
          --name edumind-aks-prod
    
    - name: Blue-Green Deployment
      run: |
        # Deploy to "green" (new) environment
        kubectl set image deployment/chat-service-green \
          chat-service=${{ needs.build.outputs.image_tag }} \
          --record \
          --namespace production
        
        # Wait for rollout
        kubectl rollout status deployment/chat-service-green -n production
        
        # Run tests on green
        npm install -g k6
        k6 run tests/smoke-tests.js --stage production
        
        # Switch traffic to green
        kubectl patch service chat-service \
          -p '{"spec":{"selector":{"version":"green"}}}' \
          --namespace production
        
        # Keep blue as rollback

  notify:
    runs-on: ubuntu-latest
    needs: deploy-production
    if: always()
    
    steps:
    - name: Notify Slack
      uses: slackapi/slack-github-action@v1
      with:
        payload: |
          {
            "text": "Deployment to production: ${{ job.status }}",
            "blocks": [
              {
                "type": "section",
                "text": {
                  "type": "mrkdwn",
                  "text": "*EduMind Production Deployment*\nStatus: ${{ job.status }}\nCommit: ${{ github.sha }}"
                }
              }
            ]
          }
      env:
        SLACK_WEBHOOK_URL: ${{ secrets.SLACK_WEBHOOK }}
```

---

## 🔄 BLUE-GREEN DEPLOYMENT

```yaml
# deployments/chat-service-blue.yaml
# ...same as chat-service.yaml but:
metadata:
  name: chat-service-blue
  labels:
    version: blue

---
# deployments/chat-service-green.yaml
metadata:
  name: chat-service-green
  labels:
    version: green
```

### Rollout Procedure

```bash
# 1. Deploy green
kubectl apply -f deployments/chat-service-green.yaml

# 2. Wait for green to be ready
kubectl rollout status deployment/chat-service-green -n production

# 3. Run smoke tests on green
./tests/smoke-tests.sh --environment green

# 4. Switch service to green
kubectl patch service chat-service \
  -p '{"spec":{"selector":{"version":"green"}}}' \
  --namespace production

# 5. Monitor metrics (if issue, switch back)
./scripts/monitor-deployment.sh

# 6. Keep blue running for 1 hour (rollback window)
# If all good, scale down blue
kubectl scale deployment chat-service-blue \
  --replicas 0 \
  --namespace production
```

---

## 📊 MONITORING & LOGGING

### Prometheus Scrape Config

```yaml
# prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
- job_name: 'kubernetes-pods'
  kubernetes_sd_configs:
  - role: pod
    namespaces:
      names:
      - production
      - staging
  
  relabel_configs:
  - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
    action: keep
    regex: true
  
  - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
    action: replace
    target_label: __metrics_path__
    regex: (.+)
  
  - source_labels: [__meta_kubernetes_namespace]
    action: replace
    target_label: kubernetes_namespace
```

### Logging Stack (ELK)

```bash
# Deploy Elasticsearch
helm install elasticsearch elastic/elasticsearch \
  --values helm-values/elasticsearch.yaml

# Deploy Logstash
helm install logstash elastic/logstash \
  --values helm-values/logstash.yaml

# Deploy Kibana
helm install kibana elastic/kibana \
  --values helm-values/kibana.yaml
```

### Log Aggregation

```python
# Structured logging
import logging
from pythonjsonlogger import jsonlogger

logger = logging.getLogger()
logHandler = logging.StreamHandler()
formatter = jsonlogger.JsonFormatter()
logHandler.setFormatter(formatter)
logger.addHandler(logHandler)

# Log with context
logger.info("Chat request processed", extra={
    "student_id": student_id,
    "response_time_ms": 1250,
    "model": "gpt-4o",
    "tokens_used": 450
})
```

---

## 🔐 SECRETS MANAGEMENT

```bash
# Store secrets in Azure Key Vault
az keyvault create \
  --resource-group EduMind \
  --name edumind-kv

# Add secrets
az keyvault secret set \
  --vault-name edumind-kv \
  --name openai-api-key \
  --value $OPENAI_KEY

# Use in Kubernetes
kubectl create secret generic api-keys \
  --from-literal=openai=$(az keyvault secret show \
    --vault-name edumind-kv \
    --name openai-api-key \
    --query value -o tsv)
```

---

## 📈 AUTO-SCALING POLICY

```yaml
# HorizontalPodAutoscaler
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: chat-service-hpa
  namespace: production
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: chat-service
  minReplicas: 5
  maxReplicas: 100
  
  metrics:
  # CPU-based scaling
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  
  # Memory-based scaling
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  
  # Custom metric: Request latency
  - type: Pods
    pods:
      metric:
        name: http_request_duration_seconds
      target:
        type: AverageValue
        averageValue: "2"  # 2 seconds
  
  # Scale-down behavior (conservative)
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
      - type: Percent
        value: 50
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
      - type: Percent
        value: 100
        periodSeconds: 30
```

---

## 📋 DISASTER RECOVERY

### Backup Strategy

```bash
# PostgreSQL backups (daily)
az postgres server backup create \
  --resource-group EduMind \
  --server-name edumind-db \
  --backup-name daily-$(date +%Y%m%d)

# Point-in-time restore (if needed)
az postgres server restore \
  --resource-group EduMind \
  --server-name edumind-db-restored \
  --source-server edumind-db \
  --restore-point-in-time 2024-05-13T10:00:00
```

### RTO & RPO Targets

| Scenario | RTO | RPO |
|----------|-----|-----|
| Database failure | 5 minutes | 1 hour |
| Region outage | 30 minutes | 1 hour |
| Data corruption | 2 hours | 24 hours |

---

**Status**: ✅ DevOps Plan Approved  
**Last Updated**: May 13, 2026
