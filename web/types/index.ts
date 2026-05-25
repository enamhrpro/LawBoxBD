// ── Auth ─────────────────────────────────────────────────────────────────────

export type Role = 'masteradmin' | 'admin' | 'advocate' | 'clerk' | 'client' | 'accountant';

export interface AuthUser {
  id: string;
  name: string;
  email: string;
  role: Role;
  chamber_id?: string;
  created_at?: string;
}

export interface AuthResponse {
  token: string;
  user: AuthUser;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  name: string;
  email: string;
  password: string;
  role: Role;
}

// ── Cases ─────────────────────────────────────────────────────────────────────

export type CaseType = 'Civil' | 'Criminal' | 'Commercial' | 'Family' | 'Writ';
export type CaseStatus = 'active' | 'pending' | 'closed' | 'adjourned';
export type Priority = 'low' | 'medium' | 'high';

export interface Case {
  id: string;
  case_number: string;
  title: string;
  type: CaseType;
  status: CaseStatus;
  priority: Priority;
  client_id: string;
  chamber_id: string;
  lead_lawyer_id?: string;
  court: string;
  judge?: string;
  description?: string;
  filed_date?: string;
  next_hearing_date?: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface CaseDetail extends Case {
  hearings: Hearing[];
}

export interface CreateCaseRequest {
  title: string;
  type: CaseType;
  client_id: string;
  court: string;
  priority?: Priority;
  judge?: string;
  lead_lawyer_id?: string;
  filed_date?: string;
  next_hearing_date?: string;
  description?: string;
}

export interface CaseFilters {
  status?: CaseStatus;
  type?: CaseType;
  priority?: Priority;
  search?: string;
  page?: number;
  limit?: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  count: number;
  page?: number;
  limit?: number;
}

// ── Hearings ──────────────────────────────────────────────────────────────────

export type HearingType =
  | 'Mention'
  | 'Trial'
  | 'Arguments'
  | 'Judgment'
  | 'Bail'
  | 'Injunction'
  | 'Other';

export type HearingStatus = 'scheduled' | 'completed' | 'adjourned' | 'cancelled';

export interface Hearing {
  id: string;
  case_id: string;
  chamber_id: string;
  title: string;
  scheduled_at: string;
  court: string;
  room?: string;
  type: HearingType;
  purpose?: string;
  status: HearingStatus;
  notes?: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface CreateHearingRequest {
  title: string;
  scheduled_at: string;
  court: string;
  type: HearingType;
  room?: string;
  purpose?: string;
  notes?: string;
}

// ── AI Assistant ──────────────────────────────────────────────────────────────

export type AILanguage = 'en' | 'bn';

export interface AIMessage {
  id: string;
  conversation_id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  language: AILanguage;
  tokens: number;
  created_at: string;
}

export interface AIConversation {
  id: string;
  chamber_id: string;
  user_id: string;
  title: string;
  language: AILanguage;
  created_at: string;
  updated_at: string;
}

export interface AIConversationDetail extends AIConversation {
  messages: AIMessage[];
}

// ── Documents ─────────────────────────────────────────────────────────────────

export type DocumentSource = 'generated' | 'uploaded';

export interface Document {
  id: string;
  chamber_id: string;
  case_id?: string;
  name: string;
  template_name?: string;
  mime_type: string;
  size_bytes: number;
  source: DocumentSource;
  created_by: string;
  created_at: string;
  updated_at: string;
}

// ── Billing ───────────────────────────────────────────────────────────────────

export type InvoiceStatus = 'unpaid' | 'partial' | 'paid' | 'overdue' | 'cancelled';
export type PaymentMethod = 'cash' | 'bkash' | 'bank_transfer' | 'stripe' | 'card';

export interface InvoiceItem {
  description: string;
  quantity: number;
  unit_price: number;
  total: number;
}

export interface Invoice {
  id: string;
  invoice_number: string;
  case_id?: string;
  client_id: string;
  chamber_id: string;
  amount: number;
  paid: number;
  balance: number;
  status: InvoiceStatus;
  currency: string;
  due_date?: string;
  paid_date?: string;
  description?: string;
  notes?: string;
  items?: InvoiceItem[];
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface InvoiceDetail extends Invoice {
  payments?: Payment[];
}

export interface Payment {
  id: string;
  invoice_id: string;
  amount: number;
  method: PaymentMethod;
  reference?: string;
  notes?: string;
  paid_at: string;
}

export interface InvoiceStats {
  total_billed: number;
  total_paid: number;
  total_due: number;
  pending_count: number;
  overdue_count: number;
}

export interface CreateInvoiceRequest {
  client_id: string;
  case_id?: string;
  amount: number;
  due_date?: string;
  description: string;
  notes?: string;
  items?: InvoiceItem[];
}

export interface RecordPaymentRequest {
  amount: number;
  method: PaymentMethod;
  reference?: string;
  notes?: string;
  paid_at?: string;
}

// ── Plan Features ─────────────────────────────────────────────────────────────

export interface PlanFeature {
  id: string;
  plan: Plan;
  max_users: number;           // -1 = unlimited
  max_cases: number;           // -1 = unlimited
  ai_messages_per_month: number;
  documents_per_month: number;
  ai_enabled: boolean;
  billing_enabled: boolean;
  documents_enabled: boolean;
  advanced_reports: boolean;
  api_access: boolean;
  priority_support: boolean;
  created_at: string;
  updated_at: string;
}

export interface UpdatePlanFeatureRequest {
  max_users?: number;
  max_cases?: number;
  ai_messages_per_month?: number;
  documents_per_month?: number;
  ai_enabled?: boolean;
  billing_enabled?: boolean;
  documents_enabled?: boolean;
  advanced_reports?: boolean;
  api_access?: boolean;
  priority_support?: boolean;
}

// ── Chambers & Users ──────────────────────────────────────────────────────────

export type Plan = 'starter' | 'pro' | 'enterprise';
export type ChamberStatus = 'active' | 'suspended' | 'expired';

export interface Chamber {
  id: string;
  name: string;
  slug: string;
  plan: Plan;
  status: ChamberStatus;
  admin_email: string;
  phone?: string;
  address?: string;
  paid_until?: string;
  created_at: string;
  updated_at: string;
}

export interface ChamberUser {
  id: string;
  chamber_id: string;
  name: string;
  email: string;
  role: Role;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateChamberRequest {
  name: string;
  slug: string;
  plan: Plan;
  admin_email: string;
  phone?: string;
  address?: string;
}

export interface CreateUserRequest {
  name: string;
  email: string;
  password: string;
  role: Role;
}

// ── Subscriptions ─────────────────────────────────────────────────────────────

export type SubStatus = 'active' | 'expired' | 'suspended' | 'cancelled';
export type BillingCycle = 'monthly' | 'yearly';

export interface Subscription {
  id: string;
  chamber_id: string;
  plan: Plan;
  status: SubStatus;
  amount: number;
  currency: string;
  billing_cycle: BillingCycle;
  started_at: string;
  expires_at: string;
  auto_renew: boolean;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface CreateSubscriptionRequest {
  chamber_id: string;
  plan: Plan;
  billing_cycle: BillingCycle;
  auto_renew: boolean;
  method: 'cash' | 'bkash' | 'bank_transfer' | 'stripe' | 'card';
  reference?: string;
}

export interface RenewSubscriptionRequest {
  months: number;
  method: 'cash' | 'bkash' | 'bank_transfer' | 'stripe' | 'card';
  reference?: string;
}

// ── Platform Financials ───────────────────────────────────────────────────────

export type EntryType = 'income' | 'expense' | 'deposit' | 'receivable' | 'payable';

export interface PlatformEntry {
  id: string;
  type: EntryType;
  category: string;
  amount: number;
  description: string;
  reference: string;
  entry_date: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface PlatformSummary {
  total_income: number;
  total_expense: number;
  total_deposit: number;
  total_receivable: number;
  total_payable: number;
  net_income: number;
  gross_profit: number;
}

export interface StatementLine {
  period: string;
  income: number;
  expense: number;
  deposit: number;
  net_income: number;
}

// ── Dashboard ─────────────────────────────────────────────────────────────────

export interface DashboardStats {
  total_cases: number;
  active_cases: number;
  total_clients: number;
  today_hearings: number;
  total_billed: number;
  total_paid: number;
  total_due: number;
}

export interface DashboardData {
  stats: DashboardStats;
  upcoming_hearings: Hearing[];
  recent_cases: Case[];
}
