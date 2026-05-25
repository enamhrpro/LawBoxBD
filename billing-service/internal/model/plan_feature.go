package model

import "time"

type PlanFeature struct {
	ID                  string    `json:"id"`
	Plan                string    `json:"plan"`
	MaxUsers            int       `json:"max_users"`
	MaxCases            int       `json:"max_cases"`
	AIMessagesPerMonth  int       `json:"ai_messages_per_month"`
	DocumentsPerMonth   int       `json:"documents_per_month"`
	AIEnabled           bool      `json:"ai_enabled"`
	BillingEnabled      bool      `json:"billing_enabled"`
	DocumentsEnabled    bool      `json:"documents_enabled"`
	AdvancedReports     bool      `json:"advanced_reports"`
	APIAccess           bool      `json:"api_access"`
	PrioritySupport     bool      `json:"priority_support"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// All fields are pointers so callers can do partial updates.
type UpdatePlanFeatureRequest struct {
	MaxUsers           *int  `json:"max_users"`
	MaxCases           *int  `json:"max_cases"`
	AIMessagesPerMonth *int  `json:"ai_messages_per_month"`
	DocumentsPerMonth  *int  `json:"documents_per_month"`
	AIEnabled          *bool `json:"ai_enabled"`
	BillingEnabled     *bool `json:"billing_enabled"`
	DocumentsEnabled   *bool `json:"documents_enabled"`
	AdvancedReports    *bool `json:"advanced_reports"`
	APIAccess          *bool `json:"api_access"`
	PrioritySupport    *bool `json:"priority_support"`
}
