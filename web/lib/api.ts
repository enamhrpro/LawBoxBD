import type {
  AuthResponse,
  LoginRequest,
  RegisterRequest,
  PlanFeature,
  UpdatePlanFeatureRequest,
  AIConversation,
  AIConversationDetail,
  AIMessage,
  AILanguage,
  Case,
  CaseDetail,
  CaseFilters,
  CreateCaseRequest,
  PaginatedResponse,
  Hearing,
  CreateHearingRequest,
  Invoice,
  InvoiceDetail,
  InvoiceStats,
  CreateInvoiceRequest,
  RecordPaymentRequest,
  Chamber,
  ChamberUser,
  CreateChamberRequest,
  CreateUserRequest,
  Subscription,
  CreateSubscriptionRequest,
  RenewSubscriptionRequest,
  PlatformEntry,
  PlatformSummary,
  StatementLine,
  DashboardData,
  Document,
} from '@/types';

// Reads the JWT token stored after login.
function getToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('lb_token');
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = getToken();

  const res = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(init.headers ?? {}),
    },
  });

  if (!res.ok) {
    let message = `Request failed (${res.status})`;
    try {
      const body = await res.json();
      message = body.error ?? body.message ?? message;
    } catch {
      // ignore parse errors
    }
    throw new Error(message);
  }

  // 204 No Content
  if (res.status === 204) return undefined as unknown as T;
  return res.json() as Promise<T>;
}

function qs(params?: Record<string, string | number | undefined | null>): string {
  if (!params) return '';
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v != null && v !== '') p.set(k, String(v));
  }
  const str = p.toString();
  return str ? `?${str}` : '';
}

// ── Auth ─────────────────────────────────────────────────────────────────────

export const auth = {
  login: (body: LoginRequest) =>
    request<AuthResponse>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify(body) }),

  register: (body: RegisterRequest) =>
    request<AuthResponse>('/api/v1/auth/register', { method: 'POST', body: JSON.stringify(body) }),

  profile: () =>
    request<{ data: { id: string; name: string; email: string; role: string } }>('/api/v1/auth/profile'),
};

// ── Cases ─────────────────────────────────────────────────────────────────────

export const cases = {
  list: (filters?: CaseFilters) =>
    request<PaginatedResponse<Case>>(`/api/v1/cases${qs(filters as Record<string, string>)}`),

  get: (id: string) =>
    request<CaseDetail>(`/api/v1/cases/${id}`),

  create: (body: CreateCaseRequest) =>
    request<Case>('/api/v1/cases', { method: 'POST', body: JSON.stringify(body) }),

  update: (id: string, body: Partial<CreateCaseRequest>) =>
    request<Case>(`/api/v1/cases/${id}`, { method: 'PUT', body: JSON.stringify(body) }),

  remove: (id: string) =>
    request<{ success: boolean; message: string }>(`/api/v1/cases/${id}`, { method: 'DELETE' }),
};

// ── Hearings ──────────────────────────────────────────────────────────────────

export const hearings = {
  list: (params?: { status?: string; upcoming?: boolean; page?: number; limit?: number }) =>
    request<PaginatedResponse<Hearing>>(`/api/v1/hearings${qs(params as Record<string, string>)}`),

  create: (caseId: string, body: CreateHearingRequest) =>
    request<{ data: Hearing }>(`/api/v1/cases/${caseId}/hearings`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  update: (id: string, body: Partial<CreateHearingRequest>) =>
    request<{ data: Hearing }>(`/api/v1/hearings/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),

  remove: (id: string) =>
    request<{ success: boolean }>(`/api/v1/hearings/${id}`, { method: 'DELETE' }),
};

// ── Billing ───────────────────────────────────────────────────────────────────

export const billing = {
  list: (params?: { status?: string; client_id?: string; page?: number; limit?: number }) =>
    request<PaginatedResponse<Invoice>>(`/api/v1/invoices${qs(params as Record<string, string>)}`),

  stats: () =>
    request<InvoiceStats>('/api/v1/invoices/stats'),

  get: (id: string) =>
    request<{ data: InvoiceDetail }>(`/api/v1/invoices/${id}`),

  create: (body: CreateInvoiceRequest) =>
    request<{ data: Invoice }>('/api/v1/invoices', { method: 'POST', body: JSON.stringify(body) }),

  update: (id: string, body: Partial<CreateInvoiceRequest>) =>
    request<{ data: Invoice }>(`/api/v1/invoices/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),

  recordPayment: (id: string, body: RecordPaymentRequest) =>
    request<{ data: Invoice }>(`/api/v1/invoices/${id}/pay`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  remove: (id: string) =>
    request<{ success: boolean }>(`/api/v1/invoices/${id}`, { method: 'DELETE' }),
};

// ── Chambers ──────────────────────────────────────────────────────────────────

export const chambers = {
  list: (params?: { page?: number; limit?: number }) =>
    request<PaginatedResponse<Chamber>>(`/api/v1/chambers${qs(params as Record<string, string>)}`),

  get: (id: string) =>
    request<{ data: Chamber }>(`/api/v1/chambers/${id}`),

  create: (body: CreateChamberRequest) =>
    request<{ data: Chamber }>('/api/v1/chambers', { method: 'POST', body: JSON.stringify(body) }),

  setup: (body: { firm_name: string; admin_name: string; email: string; phone?: string }) =>
    request<Chamber>('/api/v1/chambers/setup', { method: 'POST', body: JSON.stringify(body) }),

  update: (id: string, body: Partial<CreateChamberRequest>) =>
    request<{ data: Chamber }>(`/api/v1/chambers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),

  remove: (id: string) =>
    request<{ success: boolean }>(`/api/v1/chambers/${id}`, { method: 'DELETE' }),

  users: {
    list: (chamberId: string) =>
      request<{ data: ChamberUser[] }>(`/api/v1/chambers/${chamberId}/users`),

    create: (chamberId: string, body: CreateUserRequest) =>
      request<{ data: ChamberUser }>(`/api/v1/chambers/${chamberId}/users`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),

    update: (chamberId: string, userId: string, body: Partial<CreateUserRequest & { is_active?: boolean }>) =>
      request<{ data: ChamberUser }>(`/api/v1/chambers/${chamberId}/users/${userId}`, {
        method: 'PUT',
        body: JSON.stringify(body),
      }),

    remove: (chamberId: string, userId: string) =>
      request<{ success: boolean }>(`/api/v1/chambers/${chamberId}/users/${userId}`, {
        method: 'DELETE',
      }),
  },
};

// ── Subscriptions ─────────────────────────────────────────────────────────────

export const subscriptions = {
  current: () =>
    request<Subscription>('/api/v1/subscriptions/chamber'),

  list: (params?: { page?: number; limit?: number; chamber_id?: string }) =>
    request<PaginatedResponse<Subscription>>(`/api/v1/subscriptions${qs(params as Record<string, string>)}`),

  create: (body: CreateSubscriptionRequest) =>
    request<Subscription>('/api/v1/subscriptions', { method: 'POST', body: JSON.stringify(body) }),

  renew: (id: string, body: RenewSubscriptionRequest) =>
    request<Subscription>(`/api/v1/subscriptions/${id}/renew`, { method: 'POST', body: JSON.stringify(body) }),

  cancel: (id: string) =>
    request<Subscription>(`/api/v1/subscriptions/${id}/cancel`, { method: 'POST', body: JSON.stringify({}) }),
};

// ── AI Assistant ──────────────────────────────────────────────────────────────

export const ai = {
  ask: (question: string, conversationId?: string, language: AILanguage = 'en', provider?: string, ragEnabled?: boolean) =>
    request<{ conversation_id: string; message: AIMessage }>('/api/v1/ask', {
      method: 'POST',
      body: JSON.stringify({ question, conversation_id: conversationId, language, provider, rag_enabled: ragEnabled }),
    }),

  listConversations: (params?: { page?: number; limit?: number }) =>
    request<{ data: AIConversation[]; total: number; page: number; limit: number; total_pages: number }>(
      `/api/v1/conversations${qs(params as Record<string, string>)}`
    ),

  getConversation: (id: string) =>
    request<AIConversationDetail>(`/api/v1/conversations/${id}`),

  deleteConversation: (id: string) =>
    request<void>(`/api/v1/conversations/${id}`, { method: 'DELETE' }),
};

// ── Documents ─────────────────────────────────────────────────────────────────

export const documents = {
  list: (chamberId: string, params?: { case_id?: string; source?: string; page?: number; limit?: number }) =>
    request<PaginatedResponse<Document>>(`/api/v1/chambers/${chamberId}/documents${qs(params as Record<string, string>)}`),

  get: (chamberId: string, id: string) =>
    request<Document>(`/api/v1/chambers/${chamberId}/documents/${id}`),

  remove: (chamberId: string, id: string) =>
    request<void>(`/api/v1/chambers/${chamberId}/documents/${id}`, { method: 'DELETE' }),

  download: async (chamberId: string, id: string, filename: string) => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('lb_token') : null;
    const res = await fetch(`/api/v1/chambers/${chamberId}/documents/${id}/download`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!res.ok) throw new Error(`Download failed (${res.status})`);
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  },

  upload: (chamberId: string, file: File, name: string, caseId?: string) => {
    const form = new FormData();
    form.append('file', file);
    form.append('name', name);
    if (caseId) form.append('case_id', caseId);
    const token = typeof window !== 'undefined' ? localStorage.getItem('lb_token') : null;
    return fetch(`/api/v1/chambers/${chamberId}/documents/upload`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    }).then(async (res) => {
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.error ?? `Upload failed (${res.status})`);
      }
      return res.json() as Promise<Document>;
    });
  },
};

// ── Plan Features ─────────────────────────────────────────────────────────────

export const plans = {
  list: () =>
    request<PlanFeature[]>('/api/v1/plans'),

  get: (plan: string) =>
    request<PlanFeature>(`/api/v1/plans/${plan}`),

  update: (plan: string, body: UpdatePlanFeatureRequest) =>
    request<PlanFeature>(`/api/v1/plans/${plan}`, { method: 'PUT', body: JSON.stringify(body) }),
};

// ── Platform Financials ───────────────────────────────────────────────────────

type EntryParams = { type?: string; category?: string; date_from?: string; date_to?: string; page?: number; limit?: number };

export const platform = {
  summary: (params?: { date_from?: string; date_to?: string }) =>
    request<PlatformSummary>(`/api/v1/platform/summary${qs(params as Record<string, string>)}`),

  statement: (params?: { date_from?: string; date_to?: string; group_by?: string }) =>
    request<{ data: StatementLine[]; group_by: string }>(`/api/v1/platform/statement${qs(params as Record<string, string>)}`),

  list: (params?: EntryParams) =>
    request<PaginatedResponse<PlatformEntry>>(`/api/v1/platform/entries${qs(params as Record<string, string>)}`),

  create: (body: Omit<PlatformEntry, 'id' | 'created_by' | 'created_at' | 'updated_at'>) =>
    request<PlatformEntry>('/api/v1/platform/entries', { method: 'POST', body: JSON.stringify(body) }),

  update: (id: string, body: Partial<Omit<PlatformEntry, 'id' | 'created_by' | 'created_at' | 'updated_at'>>) =>
    request<PlatformEntry>(`/api/v1/platform/entries/${id}`, { method: 'PUT', body: JSON.stringify(body) }),

  remove: (id: string) =>
    request<void>(`/api/v1/platform/entries/${id}`, { method: 'DELETE' }),
};

// ── Knowledge Service ─────────────────────────────────────────────────────────

export const knowledge = {
  list: (params?: { document_type?: string; language?: string; is_indexed?: boolean; q?: string; page?: number; page_size?: number }) =>
    request<{ documents: KnowledgeDocument[]; total: number; page: number; page_size: number }>(
      `/api/v1/knowledge/documents${qs(params as Record<string, string>)}`
    ),

  get: (id: string) =>
    request<KnowledgeDocument>(`/api/v1/knowledge/documents/${id}`),

  create: (body: CreateKnowledgeDocumentRequest) =>
    request<KnowledgeDocument>('/api/v1/knowledge/documents', { method: 'POST', body: JSON.stringify(body) }),

  upload: (file: File, meta: { title?: string; document_type?: string; language?: string; law_name?: string; section_no?: string; summary?: string }) => {
    const form = new FormData();
    form.append('file', file);
    if (meta.title)         form.append('title', meta.title);
    if (meta.document_type) form.append('document_type', meta.document_type);
    if (meta.language)      form.append('language', meta.language);
    if (meta.law_name)      form.append('law_name', meta.law_name);
    if (meta.section_no)    form.append('section_no', meta.section_no);
    if (meta.summary)       form.append('summary', meta.summary);
    const token = typeof window !== 'undefined' ? localStorage.getItem('lb_token') : null;
    return fetch('/api/v1/knowledge/documents/upload', {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    }).then(async (res) => {
      if (!res.ok) { const b = await res.json().catch(() => ({})); throw new Error(b.error ?? `Upload failed (${res.status})`); }
      return res.json() as Promise<{ document: KnowledgeDocument; job: IngestionJob }>;
    });
  },

  submitJob: (body: { document_id: string; source_type: string; source_path: string }) =>
    request<IngestionJob>('/api/v1/knowledge/jobs', { method: 'POST', body: JSON.stringify(body) }),

  getJob: (id: string) =>
    request<IngestionJob>(`/api/v1/knowledge/jobs/${id}`),
};

// ── RAG Service ───────────────────────────────────────────────────────────────

export const rag = {
  retrieve: (body: RAGRetrieveRequest) =>
    request<RAGRetrieveResponse>('/api/v1/rag/retrieve', { method: 'POST', body: JSON.stringify(body) }),
};

// ── Legal Search ──────────────────────────────────────────────────────────────

export const legalSearch = {
  semantic: (body: { query: string; language?: string; top_k?: number; filters?: Record<string, string> }) =>
    request<RAGRetrieveResponse>('/api/v1/legal-search/semantic', { method: 'POST', body: JSON.stringify(body) }),

  caseLaw: (body: { query: string; court?: string; date_from?: string; date_to?: string }) =>
    request<{ results: LegalSearchResult[]; total: number }>('/api/v1/legal-search/case-law', { method: 'POST', body: JSON.stringify(body) }),

  savedSearches: () =>
    request<{ saved_searches: SavedSearch[] }>('/api/v1/legal-search/saved'),

  saveSearch: (body: { name: string; query_text: string; query_type: string }) =>
    request<SavedSearch>('/api/v1/legal-search/saved', { method: 'POST', body: JSON.stringify(body) }),

  deleteSaved: (id: string) =>
    request<void>(`/api/v1/legal-search/saved/${id}`, { method: 'DELETE' }),
};

// ── OCR Service ───────────────────────────────────────────────────────────────

export const ocr = {
  submitJob: (file: File, languageHint = 'eng+ben') => {
    const form = new FormData();
    form.append('file', file);
    form.append('language_hint', languageHint);
    const token = typeof window !== 'undefined' ? localStorage.getItem('lb_token') : null;
    return fetch('/api/v1/ocr/jobs', {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    }).then(async (res) => {
      if (!res.ok) { const b = await res.json().catch(() => ({})); throw new Error(b.error ?? `OCR failed (${res.status})`); }
      return res.json() as Promise<OCRJob>;
    });
  },

  getJob: (id: string) => request<OCRJob>(`/api/v1/ocr/jobs/${id}`),

  getText: (id: string) =>
    request<{ pages: OCRPage[] }>(`/api/v1/ocr/jobs/${id}/text`),

  getClauses: (id: string) =>
    request<{ clauses: ExtractedClause[] }>(`/api/v1/ocr/jobs/${id}/clauses`),

  getEntities: (id: string) =>
    request<{ entities: ExtractedEntity[] }>(`/api/v1/ocr/jobs/${id}/entities`),

  requestReview: (id: string, reviewType: string) =>
    request<DocumentReview>(`/api/v1/ocr/jobs/${id}/review`, { method: 'POST', body: JSON.stringify({ review_type: reviewType }) }),
};

// ── Workflow Service ──────────────────────────────────────────────────────────

export const workflows = {
  listInstances: (params?: { status?: string; entity_type?: string }) =>
    request<{ instances: WorkflowInstance[]; total: number }>(
      `/api/v1/workflows/instances${qs(params as Record<string, string>)}`
    ),

  getInstance: (id: string) => request<WorkflowInstance>(`/api/v1/workflows/instances/${id}`),

  listTasks: (params?: { status?: string; assigned_to?: string }) =>
    request<{ tasks: Task[]; total: number }>(`/api/v1/tasks${qs(params as Record<string, string>)}`),

  createTask: (body: CreateTaskRequest) =>
    request<Task>('/api/v1/tasks', { method: 'POST', body: JSON.stringify(body) }),

  updateTask: (id: string, body: Partial<CreateTaskRequest & { status: string }>) =>
    request<Task>(`/api/v1/tasks/${id}`, { method: 'PUT', body: JSON.stringify(body) }),

  deleteTask: (id: string) =>
    request<void>(`/api/v1/tasks/${id}`, { method: 'DELETE' }),
};

// ── Analytics Service ─────────────────────────────────────────────────────────

export const analytics = {
  dashboard: (params?: { date_from?: string; date_to?: string }) =>
    request<AnalyticsDashboard>(`/api/v1/analytics/dashboard${qs(params as Record<string, string>)}`),

  cases: (params?: { date_from?: string; date_to?: string }) =>
    request<CaseAnalytics>(`/api/v1/analytics/cases${qs(params as Record<string, string>)}`),

  revenue: (params?: { date_from?: string; date_to?: string }) =>
    request<RevenueAnalytics>(`/api/v1/analytics/revenue${qs(params as Record<string, string>)}`),

  aiTokens: (params?: { model?: string; date_from?: string; date_to?: string }) =>
    request<AITokenAnalytics[]>(`/api/v1/analytics/ai-tokens${qs(params as Record<string, string>)}`),

  trackEvent: (body: { event_type: string; entity_type?: string; entity_id?: string; properties?: Record<string, unknown> }) =>
    request<void>('/api/v1/analytics/events', { method: 'POST', body: JSON.stringify(body) }),
};

// ── Audit Service ─────────────────────────────────────────────────────────────

export const audit = {
  query: (params?: { action?: string; resource_type?: string; service?: string; status?: string; date_from?: string; date_to?: string; page?: number; page_size?: number }) =>
    request<{ entries: AuditEntry[]; total: number; page: number; page_size: number }>(
      `/api/v1/audit/log${qs(params as Record<string, string>)}`
    ),

  securityEvents: (params?: { severity?: string; is_resolved?: boolean }) =>
    request<{ events: SecurityEvent[]; total: number }>(
      `/api/v1/audit/security${qs(params as Record<string, string>)}`
    ),
};

// ── New Types (inline for this file) ─────────────────────────────────────────

export interface KnowledgeDocument {
  id: string; chamber_id?: string; document_type: string;
  title: string; law_name?: string; section_no?: string;
  issue_date?: string; language: string; status: string;
  is_indexed: boolean; chunk_count: number;
  source_filename?: string; source_file_path?: string;
  summary?: string; keywords?: string[];
  created_at: string; updated_at: string;
}

export interface CreateKnowledgeDocumentRequest {
  document_type: string; title: string; law_name?: string;
  section_no?: string; issue_date?: string; language: string;
  full_text?: string; summary?: string; keywords?: string[];
  source_file_path?: string; source_filename?: string;
  jurisdiction_id?: string; court_id?: string;
}

export interface IngestionJob {
  id: string; document_id?: string; status: string;
  source_type: string; source_path: string; error_msg?: string;
  started_at?: string; completed_at?: string; created_at: string;
}

export interface RAGRetrieveRequest {
  query: string; language?: string; top_k?: number;
  score_threshold?: number; use_hybrid?: boolean; use_rerank?: boolean;
  filters?: { document_type?: string; jurisdiction?: string; language?: string };
}

export interface RAGRetrieveResponse {
  query: string; language: string; chunks: RAGChunk[];
  total_found: number; model_used: string; latency_ms: number; search_mode: string;
}

export interface RAGChunk {
  chunk_id: string; document_id: string; content: string;
  score: number; rerank_score?: number; rank: number;
  metadata: { document_title: string; law_name?: string; section_no?: string; issue_date?: string; language: string; jurisdiction?: string; court?: string };
}

export interface LegalSearchResult {
  id: string; title: string; law_name?: string; section_no?: string;
  score: number; snippet: string; document_type: string; language: string;
}

export interface SavedSearch {
  id: string; name: string; query_text: string; query_type: string; created_at: string;
}

export interface OCRJob {
  id: string; status: string; source_filename: string; page_count?: number;
  confidence_avg?: number; error_msg?: string; created_at: string; completed_at?: string;
}

export interface OCRPage { page_number: number; raw_text: string; confidence: number; }
export interface ExtractedClause { clause_type: string; clause_text: string; risk_level: string; risk_notes?: string; page_number?: number; }
export interface ExtractedEntity { entity_type: string; value: string; normalized?: string; confidence?: number; }
export interface DocumentReview { review_type: string; result_summary: string; risk_score?: number; result_detail?: Record<string, unknown>; created_at: string; }

export interface WorkflowInstance {
  id: string; entity_type: string; entity_id: string; status: string;
  current_step: number; total_steps: number; due_date?: string; created_at: string;
}

export interface Task {
  id: string; title: string; description?: string; assigned_to?: string;
  priority: string; status: string; due_date?: string; case_id?: string; created_at: string;
}

export interface CreateTaskRequest {
  title: string; description?: string; assigned_to?: string;
  priority?: string; due_date?: string; case_id?: string;
}

export interface AnalyticsDashboard {
  total_cases: number; active_cases: number; total_revenue: number;
  ai_tokens_used: number; active_users: number; pending_tasks: number;
}

export interface CaseAnalytics {
  total_cases: number; active_cases: number; closed_cases: number;
  avg_case_days?: number; by_type?: Record<string, number>; snapshot_date: string;
}

export interface RevenueAnalytics {
  total_invoiced: number; total_paid: number; total_overdue: number;
  collection_rate?: number; snapshot_date: string;
}

export interface AITokenAnalytics {
  model: string; prompt_tokens: number; completion_tokens: number;
  total_tokens: number; request_count: number; estimated_cost_usd?: number; snapshot_date: string;
}

export interface AuditEntry {
  id: string; actor_id?: string; actor_email?: string; actor_role?: string;
  action: string; resource_type?: string; resource_id?: string;
  service: string; method?: string; path?: string;
  status: string; status_code?: number; row_hash?: string; created_at: string;
}

export interface SecurityEvent {
  id: string; event_class: string; severity: string; actor_id?: string;
  description: string; is_resolved: boolean; created_at: string;
}

// ── Dashboard ─────────────────────────────────────────────────────────────────

function withTimeout<T>(promise: Promise<T>, ms: number): Promise<T> {
  return Promise.race([
    promise,
    new Promise<never>((_, reject) =>
      setTimeout(() => reject(new Error('Request timed out')), ms)
    ),
  ]);
}

// Aggregates stats from multiple services since there's no single /dashboard endpoint
// in the microservices architecture.
export async function fetchDashboard(): Promise<DashboardData> {
  const [casesRes, hearingsRes, billingStatsRes] = await Promise.allSettled([
    withTimeout(cases.list({ limit: 5 }), 5000),
    withTimeout(hearings.list({ upcoming: true, limit: 5 }), 5000),
    withTimeout(billing.stats(), 5000),
  ]);

  const recentCases = casesRes.status === 'fulfilled' ? casesRes.value.data : [];
  const upcomingHearings = hearingsRes.status === 'fulfilled' ? hearingsRes.value.data : [];
  const bStats =
    billingStatsRes.status === 'fulfilled' ? billingStatsRes.value : null;

  const activeCases = recentCases.filter((c) => c.status === 'active').length;

  return {
    stats: {
      total_cases: casesRes.status === 'fulfilled' ? casesRes.value.count : 0,
      active_cases: activeCases,
      total_clients: 0,
      today_hearings: upcomingHearings.length,
      total_billed: bStats?.total_billed ?? 0,
      total_paid: bStats?.total_paid ?? 0,
      total_due: bStats?.total_due ?? 0,
    },
    upcoming_hearings: upcomingHearings,
    recent_cases: recentCases,
  };
}
