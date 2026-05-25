package model

import "time"

type AuditEntry struct {
	ID            string      `db:"id"              json:"id"`
	ActorID       *string     `db:"actor_id"        json:"actor_id,omitempty"`
	ActorEmail    *string     `db:"actor_email"     json:"actor_email,omitempty"`
	ActorRole     *string     `db:"actor_role"      json:"actor_role,omitempty"`
	ActorIP       *string     `db:"actor_ip"        json:"actor_ip,omitempty"`
	ChamberID     *string     `db:"chamber_id"      json:"chamber_id,omitempty"`
	Action        string      `db:"action"          json:"action"`
	ResourceType  *string     `db:"resource_type"   json:"resource_type,omitempty"`
	ResourceID    *string     `db:"resource_id"     json:"resource_id,omitempty"`
	RequestID     *string     `db:"request_id"      json:"request_id,omitempty"`
	Service       string      `db:"service"         json:"service"`
	Method        *string     `db:"method"          json:"method,omitempty"`
	Path          *string     `db:"path"            json:"path,omitempty"`
	Status        string      `db:"status"          json:"status"`
	StatusCode    *int        `db:"status_code"     json:"status_code,omitempty"`
	OldValues     interface{} `db:"old_values"      json:"old_values,omitempty"`
	NewValues     interface{} `db:"new_values"      json:"new_values,omitempty"`
	Metadata      interface{} `db:"metadata"        json:"metadata,omitempty"`
	PrevHash      *string     `db:"prev_hash"       json:"prev_hash,omitempty"`
	RowHash       *string     `db:"row_hash"        json:"row_hash,omitempty"`
	CreatedAt     time.Time   `db:"created_at"      json:"created_at"`
}

type LogAuditRequest struct {
	ActorID      *string     `json:"actor_id"`
	ActorEmail   *string     `json:"actor_email"`
	ActorRole    *string     `json:"actor_role"`
	ActorIP      *string     `json:"actor_ip"`
	ChamberID    *string     `json:"chamber_id"`
	Action       string      `json:"action"      binding:"required"`
	ResourceType *string     `json:"resource_type"`
	ResourceID   *string     `json:"resource_id"`
	RequestID    *string     `json:"request_id"`
	Service      string      `json:"service"     binding:"required"`
	Method       *string     `json:"method"`
	Path         *string     `json:"path"`
	Status       string      `json:"status"      binding:"required,oneof=success failure denied"`
	StatusCode   *int        `json:"status_code"`
	OldValues    interface{} `json:"old_values"`
	NewValues    interface{} `json:"new_values"`
	Metadata     interface{} `json:"metadata"`
}

type AuditQueryRequest struct {
	ChamberID    *string `form:"chamber_id"`
	ActorID      *string `form:"actor_id"`
	Action       *string `form:"action"`
	ResourceType *string `form:"resource_type"`
	ResourceID   *string `form:"resource_id"`
	Service      *string `form:"service"`
	Status       *string `form:"status"`
	DateFrom     *string `form:"date_from"`
	DateTo       *string `form:"date_to"`
	Page         int     `form:"page"`
	PageSize     int     `form:"page_size"`
}

type AuditQueryResponse struct {
	Entries  []*AuditEntry `json:"entries"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type SecurityEvent struct {
	ID          string     `db:"id"           json:"id"`
	AuditLogID  *string    `db:"audit_log_id" json:"audit_log_id,omitempty"`
	EventClass  string     `db:"event_class"  json:"event_class"`
	Severity    string     `db:"severity"     json:"severity"`
	ActorID     *string    `db:"actor_id"     json:"actor_id,omitempty"`
	ActorIP     *string    `db:"actor_ip"     json:"actor_ip,omitempty"`
	ChamberID   *string    `db:"chamber_id"   json:"chamber_id,omitempty"`
	Description string     `db:"description"  json:"description"`
	Context     interface{} `db:"context"     json:"context,omitempty"`
	IsResolved  bool       `db:"is_resolved"  json:"is_resolved"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
}

type LogSecurityEventRequest struct {
	AuditLogID  *string     `json:"audit_log_id"`
	EventClass  string      `json:"event_class"  binding:"required"`
	Severity    string      `json:"severity"     binding:"required,oneof=info low medium high critical"`
	ActorID     *string     `json:"actor_id"`
	ActorIP     *string     `json:"actor_ip"`
	ChamberID   *string     `json:"chamber_id"`
	Description string      `json:"description"  binding:"required"`
	Context     interface{} `json:"context"`
}
