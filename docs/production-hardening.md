# LawBoxBD — Production Hardening Guide (Phase 10)

## SECURITY LAYERS

### Layer 1: Network
```nginx
# nginx/conf.d/lawbox.conf additions
server {
    # Force TLS 1.2+
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers on;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256;

    # Security headers
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Frame-Options "DENY" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'" always;
    add_header Permissions-Policy "camera=(), microphone=(), geolocation=()" always;

    # Rate limiting zones
    limit_req_zone $binary_remote_addr zone=api:10m rate=20r/s;
    limit_req_zone $binary_remote_addr zone=auth:10m rate=5r/m;

    location /api/v1/auth/login {
        limit_req zone=auth burst=3 nodelay;
        proxy_pass http://api-gateway:8000;
    }

    location /api/ {
        limit_req zone=api burst=50 nodelay;
        proxy_pass http://api-gateway:8000;
    }
}
```

### Layer 2: JWT Claims (auth-service additions needed)
```go
// Add to JWT claims for MFA and ABAC:
type Claims struct {
    UserID    string `json:"user_id"`
    Email     string `json:"email"`
    Role      string `json:"role"`
    ChamberID string `json:"chamber_id"`
    Plan      string `json:"plan"`
    MFAVerified bool `json:"mfa_verified"` // NEW
    jwt.RegisteredClaims
}
```

### Layer 3: ABAC Policy Management
```
ABAC policies are stored in audit_db.abac_policies
Admin UI should expose CRUD for policies
Gateway middleware loads them from audit-service on startup + cache in Redis
Policy hot-reload: POST /api/v1/audit/abac/reload
```

### Layer 4: Data Encryption
```sql
-- Add pgcrypto for column-level encryption
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Encrypt PII columns:
-- auth_db.users: encrypt email, phone at rest
UPDATE users SET email = pgp_sym_encrypt(email, $ENCRYPTION_KEY);

-- All services: use AES-256-GCM from Go for sensitive JSONB fields
```

### Layer 5: Secrets Management
```bash
# Production: use Docker Secrets or HashiCorp Vault
# Never use .env files in production

# Docker Swarm secrets example:
echo "your-jwt-secret" | docker secret create jwt_secret -
echo "your-openai-key" | docker secret create openai_api_key -

# Kubernetes secrets:
kubectl create secret generic lawbox-secrets \
  --from-literal=JWT_SECRET=$JWT_SECRET \
  --from-literal=OPENAI_API_KEY=$OPENAI_API_KEY \
  --from-literal=ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY \
  -n lawbox
```

---

## RBAC → ABAC MIGRATION CHECKLIST

```
Current roles: admin | advocate | clerk | client

New ABAC attributes (add to JWT + auth_db.users):
  plan:       starter | pro | enterprise
  department: litigation | corporate | family
  is_verified: bool (KYC verified)
  mfa_enabled: bool

ABAC policies to create (via admin portal → audit-service):
  1. "Enterprise RAG access"
     subject: { plan: "enterprise" }
     resource: { type: "rag", action: "POST" }
     effect: allow

  2. "Advocate document delete own"
     subject: { role: "advocate" }
     resource: { type: "document", action: "DELETE" }
     conditions: { resource_owner: "{{actor_id}}" }
     effect: allow

  3. "Clerk read-only"
     subject: { role: "clerk" }
     resource: { action: "DELETE" }
     effect: deny
     priority: 1   # lower = higher priority (deny overrides)
```

---

## OBSERVABILITY ALERTS

### Prometheus alert rules (add to prometheus.yml)
```yaml
groups:
  - name: lawbox
    rules:
      - alert: ServiceDown
        expr: up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Service {{ $labels.job }} is down"

      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.1
        for: 2m
        labels:
          severity: warning

      - alert: AuditServiceUnreachable
        expr: up{job="audit-service"} == 0
        for: 30s
        labels:
          severity: critical
        annotations:
          summary: "Audit service is down — compliance logging stopped"

      - alert: QdrantHighMemory
        expr: container_memory_usage_bytes{name="qdrant"} > 3e9
        for: 5m
        labels:
          severity: warning

      - alert: RAGLatencyHigh
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{job="rag-service"}[5m])) > 5
        for: 3m
        labels:
          severity: warning
        annotations:
          summary: "RAG retrieval P95 latency > 5 seconds"

      - alert: SecurityEventCritical
        expr: increase(lawbox_security_events_total{severity="critical"}[5m]) > 0
        labels:
          severity: critical
        annotations:
          summary: "Critical security event detected"
```

---

## EMBEDDING SIDECAR — Python FastAPI Service

The embedding-svc is a Python service (sentence-transformers) that the Go RAG service calls via HTTP.

```python
# embedding-svc/main.py
from fastapi import FastAPI
from sentence_transformers import SentenceTransformer
import numpy as np

app = FastAPI()
models = {}

@app.on_event("startup")
async def load_models():
    models["labse"]    = SentenceTransformer("sentence-transformers/LaBSE")
    models["bge-m3"]   = SentenceTransformer("BAAI/bge-m3")
    models["e5-large"] = SentenceTransformer("intfloat/e5-large-v2")

@app.get("/health")
def health():
    return {"status": "ok", "models": list(models.keys())}

@app.post("/embed/{model_name}")
def embed(model_name: str, request: dict):
    model = models.get(model_name)
    if not model:
        return {"error": "model not found"}, 404
    texts = request["texts"]
    vecs = model.encode(texts, normalize_embeddings=True)
    return {
        "embeddings": vecs.tolist(),
        "model": model_name,
        "dimensions": vecs.shape[1]
    }
```

```dockerfile
# embedding-svc/Dockerfile
FROM python:3.11-slim
WORKDIR /app
RUN pip install fastapi uvicorn sentence-transformers torch --no-cache-dir
COPY main.py .
EXPOSE 8200
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8200"]
```

---

## ZERO-TRUST INTERNAL NETWORK

```yaml
# k8s/network-policy.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: lawbox-zero-trust
  namespace: lawbox
spec:
  podSelector: {}   # applies to all pods
  policyTypes:
    - Ingress
    - Egress
  ingress:
    # Only api-gateway can receive external traffic
    - from:
        - podSelector:
            matchLabels:
              app: api-gateway
  egress:
    # Services can only talk to their own DB and approved services
    - to:
        - namespaceSelector:
            matchLabels:
              name: lawbox
```

---

## COMPLIANCE CHECKLIST

```
□ All API requests logged to audit_log (via AuditLogger middleware)
□ Tamper-evident chain (SHA-256 prev_hash → row_hash)
□ Sensitive data fields encrypted at rest (pgcrypto)
□ JWT expiry ≤ 168h (7 days), refresh token rotation enabled
□ MFA enforced for admin, super_admin, audit endpoints
□ Rate limiting at Nginx layer (auth: 5/min, API: 20/s)
□ CORS restricted to known origins
□ TLS 1.2+ only, HSTS enabled
□ Secrets in Vault/K8s Secrets — NO .env in production
□ Audit log exported to immutable storage (S3/GCS) monthly
□ GDPR: /audit/compliance/gdpr_export endpoint available
□ Security events trigger Slack/PagerDuty via Alertmanager
□ Qdrant API not exposed externally (internal network only)
□ Embedding sidecar not exposed externally
□ Database ports not exposed externally in K8s
□ Container images use distroless (no shell)
□ All images pinned by digest in production
□ Dependency scanning via trivy in CI/CD
```

---

## CI/CD PIPELINE (GitHub Actions)

```yaml
# .github/workflows/deploy.yml
name: Deploy LawBoxBD

on:
  push:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Test all services
        run: |
          for svc in auth-service chamber-service case-service billing-service \
                     document-service ai-assistant-service \
                     knowledge-service rag-service audit-service; do
            cd $svc && go test ./... && cd ..
          done

  security-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Trivy scan
        uses: aquasecurity/trivy-action@master
        with:
          scan-type: fs
          severity: HIGH,CRITICAL

  build-push:
    needs: [test, security-scan]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Build & push all service images
        run: |
          for svc in knowledge-service rag-service search-service ocr-service \
                     workflow-service notification-service analytics-service audit-service; do
            docker buildx build \
              --platform linux/amd64,linux/arm64 \
              --push \
              -t ${{ vars.REGISTRY }}/${svc}:${{ github.sha }} \
              ./${svc}
          done

  deploy:
    needs: build-push
    runs-on: ubuntu-latest
    steps:
      - name: Deploy to K8s
        run: kubectl set image deployment/knowledge-service knowledge-service=$REGISTRY/knowledge-service:$SHA -n lawbox
```
