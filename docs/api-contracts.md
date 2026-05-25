# LawBoxBD — API Contracts (v2 — Post-Upgrade)

Base URL: `http://localhost:8000/api/v1`
Auth: All endpoints except `/auth/*` require `Authorization: Bearer <jwt>`

---

## EXISTING ENDPOINTS (unchanged — backward compatible)

### Auth Service :8080
```
POST   /auth/register         Create user
POST   /auth/login            JWT login → { token, user }
POST   /auth/refresh          Refresh JWT
GET    /users/:id             Get user profile
PUT    /users/:id             Update user profile
```

### Chamber Service :8081
```
POST   /chambers              Create chamber
GET    /chambers/:id          Get chamber
PUT    /chambers/:id          Update chamber
GET    /chambers/:id/users    List chamber users
POST   /chambers/:id/users    Add user to chamber
```

### Case Service :8082
```
POST   /chambers/:id/cases            Create case
GET    /chambers/:id/cases            List cases (filter, search, paginate)
GET    /chambers/:id/cases/:cid       Get case detail
PUT    /chambers/:id/cases/:cid       Update case
DELETE /chambers/:id/cases/:cid       Delete case
POST   /chambers/:id/hearings         Schedule hearing
GET    /chambers/:id/hearings         List hearings
PUT    /chambers/:id/hearings/:hid    Update hearing
```

### Billing Service :8083
```
POST   /invoices                      Create invoice
GET    /invoices                      List invoices
GET    /invoices/:id                  Get invoice
PUT    /invoices/:id                  Update invoice
POST   /subscriptions                 Create subscription
GET    /subscriptions/:id             Get subscription
PUT    /subscriptions/:id             Update subscription
POST   /webhooks/stripe               Stripe webhook (public)
GET    /platform/plans                List plans
```

### Document Service :8084
```
POST   /chambers/:id/documents        Upload document
GET    /chambers/:id/documents        List documents
GET    /chambers/:id/documents/:did   Get document
DELETE /chambers/:id/documents/:did   Delete document
GET    /templates                     List templates
POST   /templates/:id/generate        Generate from template
```

### AI Service :8085
```
POST   /ask                           Ask a legal question
POST   /search                        Search (legacy)
POST   /conversations                 Create conversation
GET    /conversations                 List conversations
GET    /conversations/:id             Get conversation with messages
DELETE /conversations/:id             Delete conversation
```

---

## NEW ENDPOINTS (Phase 4 additions)

### Knowledge Service :8086
```
POST   /knowledge/documents           Ingest new legal document
         Body: { document_type, title, law_name, section_no, issue_date,
                 language, full_text, source_file_path, jurisdiction_id, court_id }
         Returns: LegalDocument

GET    /knowledge/documents           List documents
         Query: ?document_type=act&language=en&is_indexed=true&q=search&page=1&page_size=20
         Returns: { documents: [], total, page, page_size }

GET    /knowledge/documents/:id       Get document with metadata
         Returns: LegalDocument (full)

PATCH  /knowledge/documents/:id       Update document metadata
         Body: { title?, summary?, keywords?, status?, section_no? }

POST   /knowledge/jobs                Submit ingestion/indexing job
         Body: { document_id, source_type: "pdf|docx|markdown|url", source_path }
         Returns: IngestionJob { id, status: "pending" }

GET    /knowledge/jobs/:id            Get ingestion job status
         Returns: IngestionJob { id, status, stage, error_msg, completed_at }
```

### RAG Service :8087
```
POST   /rag/ingest                    Chunk + embed + index document text
         Body: {
           document_id: "uuid",
           content: "full text...",
           metadata: {
             source: "string",
             filename: "filename.pdf",
             document_title: "Evidence Act 1872",
             law_name: "Evidence Act",
             section_no: "Section 3",
             issue_date: "1872-01-01",
             chunk_index: 0,
             jurisdiction: "BD",
             court: "BD_SC",
             language: "en"
           },
           force_reindex: false
         }
         Returns: { document_id, chunk_count, indexed, model_used }

POST   /rag/retrieve                  Run hybrid RAG retrieval
         Body: {
           query: "What is hearsay evidence?",
           language: "en",
           top_k: 5,
           score_threshold: 0.6,
           use_hybrid: true,
           use_rerank: true,
           filters: {
             document_type: "act",
             jurisdiction: "BD",
             language: "en",
             date_from: "2000-01-01",
             date_to: "2024-12-31"
           }
         }
         Returns: {
           query, language,
           chunks: [{
             chunk_id, document_id, content, score, rerank_score, rank,
             metadata: { document_title, law_name, section_no, issue_date, ... }
           }],
           total_found, model_used, latency_ms, search_mode
         }
```

### Search Service :8088
```
POST   /legal-search/semantic         Semantic legal search
         Body: { query, language, filters, top_k }

POST   /legal-search/case-law         Case law search by citation / keyword
         Body: { query, case_number?, court?, date_range? }

POST   /legal-search/citations        Citation cross-reference lookup
         Body: { citation_text, document_id? }

GET    /legal-search/precedents       Get precedents for a case
         Query: ?case_id=uuid

POST   /legal-search/compare          Compare two judgments
         Body: { doc_a_id, doc_b_id }

GET    /legal-search/timeline/:doc_id  Law history timeline
         Returns: [{ event_type, event_date, description }]

POST   /legal-search/saved            Save a search
GET    /legal-search/saved            List saved searches
DELETE /legal-search/saved/:id        Delete saved search
```

### OCR Service :8089
```
POST   /ocr/jobs                      Submit OCR job
         Body (multipart/form-data):
           file: <binary>
           language_hint: "eng+ben"   (optional)
           engine: "tesseract"        (optional)
         OR Body (JSON):
           { source_file_path, mime_type, language_hint }
         Returns: OcrJob { id, status: "pending" }

GET    /ocr/jobs/:id                  Get OCR job status
         Returns: OcrJob

GET    /ocr/jobs/:id/text             Get extracted full text
         Returns: { pages: [{ page_number, raw_text, confidence }] }

GET    /ocr/jobs/:id/clauses          Get extracted clauses
         Returns: [{ clause_type, clause_text, risk_level, risk_notes, page_number }]

GET    /ocr/jobs/:id/entities         Get named entities
         Returns: [{ entity_type, value, normalized, page_number, confidence }]

POST   /ocr/jobs/:id/review           Trigger AI document review
         Body: { review_type: "risk_analysis|compliance|summary" }
         Returns: DocumentReview { result_summary, risk_score, result_detail }

POST   /ocr/compare                   Compare two document versions
         Body: { doc_a_job_id, doc_b_job_id }
         Returns: { diff_summary, additions, deletions, diff_json }
```

### Workflow Service :8090
```
POST   /workflows/templates           Create workflow template
GET    /workflows/templates           List templates
POST   /workflows/instances           Start workflow instance
         Body: { template_id, entity_type, entity_id, due_date }
         Returns: WorkflowInstance

GET    /workflows/instances           List instances
         Query: ?status=pending&entity_type=case

GET    /workflows/instances/:id       Get instance + steps
PUT    /workflows/instances/:id/steps/:step_id   Take action on step
         Body: { action: "approve|reject|review", comment }

POST   /tasks                         Create task
GET    /tasks                         List tasks (mine / chamber)
GET    /tasks/:id                     Get task
PUT    /tasks/:id                     Update task
DELETE /tasks/:id                     Delete task

GET    /sla/rules                     List SLA rules
POST   /sla/rules                     Create SLA rule
GET    /sla/events                    Get SLA breach events
```

### Notification Service :8091
```
POST   /notifications/send            Send immediate notification
         Body: {
           user_id, event_type, channels: ["email","sms"],
           template_vars: { case_number: "LB-2024-001" },
           language: "en"
         }

POST   /notifications/schedule        Schedule future notification
         Body: { user_id, event_type, channels, scheduled_at, entity_id, template_vars }

DELETE /notifications/schedule/:id    Cancel scheduled notification
GET    /notifications                 List notifications for user
         Query: ?user_id=uuid&status=sent

GET    /notifications/preferences/:user_id   Get notification preferences
PUT    /notifications/preferences/:user_id   Update preferences
         Body: { email_enabled, sms_enabled, push_enabled, whatsapp_enabled }

POST   /notifications/devices         Register device push token
         Body: { user_id, token, platform: "ios|android|web" }
DELETE /notifications/devices/:token  Deregister device
```

### Analytics Service :8092
```
POST   /analytics/events              Track raw event
         Body: { event_type, entity_type?, entity_id?, properties, session_id }

GET    /analytics/dashboard           Get dashboard KPIs
         Query: ?chamber_id=uuid&date_from=2024-01-01&date_to=2024-12-31

GET    /analytics/cases               Case analytics
         Query: ?chamber_id&date_from&date_to

GET    /analytics/revenue             Revenue analytics
         Query: ?chamber_id&date_from&date_to

GET    /analytics/ai-tokens           AI token usage analytics
         Query: ?chamber_id&model&date_from&date_to

GET    /analytics/users               User activity analytics

GET    /analytics/platform            Platform-wide metrics (super_admin only)

GET    /analytics/widgets             Get dashboard widget configs
POST   /analytics/widgets             Create widget (admin)
PUT    /analytics/widgets/:id         Update widget
DELETE /analytics/widgets/:id         Remove widget
```

### Audit Service :8093 (admin/super_admin only + MFA)
```
POST   /audit/log                     Write audit entry (service-to-service)
         Body: { actor_id, action, resource_type, resource_id,
                 service, status: "success|failure|denied", ... }
         Returns: AuditEntry { id, row_hash, created_at }

GET    /audit/log                     Query audit log
         Query: ?chamber_id&actor_id&action&resource_type&
                service&status&date_from&date_to&page&page_size
         Returns: { entries: [], total, page, page_size }

POST   /audit/security                Log security event
         Body: { event_class, severity, description, actor_id, actor_ip, context }

GET    /audit/security                List security events
         Query: ?severity=high&is_resolved=false

GET    /audit/compliance/:type        Generate compliance report
         Path: type = gdpr_export|access_log|change_history|security_summary
         Query: ?date_from&date_to&chamber_id
```

---

## UPGRADED AI ENDPOINT BEHAVIOR

### POST /ask (upgraded — backward compatible)
```
Request (same as before, extended):
{
  "conversation_id": "uuid|null",
  "question": "What are bail conditions under CrPC?",
  "language": "en|bn",

  // NEW optional fields:
  "use_rag": true,           // enable RAG retrieval (default: config)
  "llm_provider": "openai|gemini|claude",  // override provider
  "llm_model": "gpt-4o",    // override model
  "top_k": 5,               // RAG chunks to retrieve
  "filters": {              // RAG filters
    "document_type": "act",
    "jurisdiction": "BD"
  }
}

Response (same structure, extended):
{
  "conversation_id": "uuid",
  "message": {
    "id": "uuid",
    "role": "assistant",
    "content": "...",
    "language": "en",
    "tokens": 450,
    "created_at": "..."
  },

  // NEW response fields:
  "provider": "openai",
  "model": "gpt-4o-mini",
  "rag_chunks_used": 3,
  "citations": [
    {
      "document_title": "Evidence Act 1872",
      "law_name": "Evidence Act",
      "section_no": "Section 115",
      "issue_date": "1872-01-01",
      "jurisdiction": "BD"
    }
  ]
}
```

---

## COMMON RESPONSE PATTERNS

### Error response
```json
{ "error": "description", "request_id": "uuid" }
```

### Pagination
```json
{
  "data": [],
  "total": 100,
  "page": 1,
  "page_size": 20
}
```

### Audit headers (auto-added by gateway)
```
X-Request-ID: uuid
X-Response-Time: 45ms
```
