# LawBoxBD — Migration Plan (v1 → v2)

## PRINCIPLES
- Zero downtime for existing services (auth, chamber, case, billing, document, ai)
- All new services are additive — no existing API broken
- Database-per-service isolation preserved
- Roll forward, not roll back (append-only audit log design)

---

## STEP 0: Prerequisites

### Environment preparation
```bash
# Add new env vars to .env (copy from .env.example additions)
GEMINI_API_KEY=...
ANTHROPIC_API_KEY=...
CLAUDE_MODEL=claude-sonnet-4-6
LLM_PRIMARY=openai
LLM_STRATEGY=fallback
RAG_ENABLED=true
RAG_SERVICE_URL=http://rag-service:8087
QDRANT_URL=http://qdrant:6333
QDRANT_COLLECTION=legal_docs_labse
EMBEDDING_URL=http://embedding-svc:8200
EMBEDDING_MODEL=labse
CHUNK_SIZE=1000
CHUNK_OVERLAP=200
TOP_K=5
SCORE_THRESHOLD=0.6
RERANK_ENABLED=true
KNOWLEDGE_SERVICE_URL=http://knowledge-service:8086
RAG_SERVICE_URL=http://rag-service:8087
SEARCH_SERVICE_URL=http://search-service:8088
OCR_SERVICE_URL=http://ocr-service:8089
WORKFLOW_SERVICE_URL=http://workflow-service:8090
NOTIFICATION_SERVICE_URL=http://notification-service:8091
ANALYTICS_SERVICE_URL=http://analytics-service:8092
AUDIT_SERVICE_URL=http://audit-service:8093
```

---

## STEP 1: Deploy Infrastructure (no existing service restart)

```bash
# 1a. Add Qdrant vector database
docker compose up -d qdrant

# 1b. Add embedding sidecar
docker compose up -d embedding-svc

# 1c. Add 8 new PostgreSQL instances
docker compose up -d \
  knowledge-db rag-db search-db ocr-db \
  workflow-db notif-db analytics-db audit-db

# 1d. Verify all new DBs are healthy
docker compose ps | grep -E "knowledge|rag|search|ocr|workflow|notif|analytics|audit"
```

---

## STEP 2: Run DB Migrations

```bash
# Each new service auto-runs migrations on startup (mounted in docker-compose)
# Or run manually:
for svc in knowledge-service rag-service search-service ocr-service \
           workflow-service notification-service analytics-service audit-service; do
  psql "postgresql://postgres:${DB_PASSWORD}@localhost:${PORT}/${DB}" \
    -f ./${svc}/migrations/001_init.sql
done
```

---

## STEP 3: Deploy New Services (one at a time)

```bash
# Build and start each new service, verify health before next

# 3a. Audit service first (others will log to it)
docker compose up -d --build audit-service
curl http://localhost:8093/health   # → {"status":"ok"}

# 3b. Knowledge service
docker compose up -d --build knowledge-service
curl http://localhost:8086/health

# 3c. RAG service
docker compose up -d --build rag-service
curl http://localhost:8087/health

# 3d. Search service
docker compose up -d --build search-service
curl http://localhost:8088/health

# 3e. OCR service
docker compose up -d --build ocr-service
curl http://localhost:8089/health

# 3f. Workflow service
docker compose up -d --build workflow-service
curl http://localhost:8090/health

# 3g. Notification service
docker compose up -d --build notification-service
curl http://localhost:8091/health

# 3h. Analytics service
docker compose up -d --build analytics-service
curl http://localhost:8092/health
```

---

## STEP 4: Upgrade Existing Services (zero downtime — rolling)

### 4a. Upgrade AI service (multi-LLM support)
```bash
# The new config.go is backward compatible (OPENAI_API_KEY still required)
# New vars are optional — Gemini/Claude only activate if keys provided
docker compose up -d --build ai-assistant-service
curl http://localhost:8085/health

# Smoke test: existing /ask still works
curl -X POST http://localhost:8000/api/v1/ask \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"question":"What is bail?","language":"en"}'
```

### 4b. Upgrade API Gateway (new routes + ABAC + MFA)
```bash
# Gateway upgrade is the most critical — test in staging first
docker compose up -d --build api-gateway
curl http://localhost:8000/health

# Verify existing routes still work
curl http://localhost:8000/api/v1/auth/login -X POST \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"password123"}'

# Verify new routes are accessible
curl http://localhost:8000/api/v1/knowledge/documents \
  -H "Authorization: Bearer $JWT"
```

---

## STEP 5: Seed Knowledge Base

```bash
# 5a. Upload existing legal documents to knowledge service
# Script to bulk-import existing documents from document-service
python scripts/seed_knowledge_base.py \
  --source-url http://localhost:8084 \
  --dest-url http://localhost:8086 \
  --jwt $ADMIN_JWT

# 5b. Trigger RAG indexing for all documents
curl -X POST http://localhost:8086/api/v1/knowledge/jobs \
  -H "Authorization: Bearer $ADMIN_JWT" \
  -H "Content-Type: application/json" \
  -d '{"document_id":"<uuid>","source_type":"url","source_path":"http://document-service:8084/..."}'

# 5c. Monitor indexing progress
watch -n 5 'curl -s http://localhost:8086/api/v1/knowledge/jobs/<job_id> | jq .status'
```

---

## STEP 6: Deploy Observability Stack

```bash
# Deploy Prometheus, Grafana, Loki, Jaeger
docker compose -f docker-compose.observability.yml up -d

# Verify
curl http://localhost:9090/-/healthy    # Prometheus
curl http://localhost:3001/api/health   # Grafana
curl http://localhost:16686/            # Jaeger UI
```

---

## STEP 7: Validation Checklist

```
□ All 15 services show healthy in docker compose ps
□ /health endpoint returns 200 for each service
□ Existing auth flow works (login → JWT → protected route)
□ Existing case CRUD works
□ Existing billing invoice creation works
□ New /api/v1/knowledge/documents POST works
□ New /api/v1/rag/retrieve POST returns chunks
□ /api/v1/ask with use_rag:true returns citations
□ ABAC blocks non-admin on /api/v1/audit
□ Audit log entry created for POST /api/v1/cases
□ Prometheus scraping all services
□ Grafana dashboard loading
```

---

## ROLLBACK PLAN

If new services cause issues, they can be taken offline independently:
```bash
# Take down specific new service (existing services unaffected)
docker compose stop knowledge-service rag-service

# API gateway will return 502 for those routes only
# All existing /auth, /cases, /billing routes continue working
```

For API gateway rollback (if ABAC causes issues):
```bash
# Revert the router.go change (remove ABAC/MFA from NoRoute chain)
# Keep the new service routes in registry.go
docker compose up -d --build api-gateway
```

---

## TIMELINE ESTIMATE

| Step | Duration | Risk |
|------|----------|------|
| Step 0: Env vars | 30 min | Low |
| Step 1: Infrastructure | 15 min | Low |
| Step 2: DB migrations | 10 min | Low |
| Step 3: New services | 45 min | Low |
| Step 4a: AI upgrade | 20 min | Medium |
| Step 4b: Gateway upgrade | 30 min | Medium |
| Step 5: Seed knowledge | 2-4 hours | Low |
| Step 6: Observability | 30 min | Low |
| Step 7: Validation | 60 min | Low |
| **Total** | **~6 hours** | **Medium** |

---

## DATA MIGRATION

### Existing documents → Knowledge Base
Documents already in document-service do NOT need migration.
The knowledge-service maintains its own catalog.
Run the seed script (Step 5) to selectively import important legal documents.

### Conversation history
Existing conversations in ai_db remain unchanged.
The upgraded AI service reads them with the same schema.

### No schema changes to existing DBs
auth_db, chamber_db, case_db, billing_db, document_db, ai_db
are NOT modified by this upgrade.
