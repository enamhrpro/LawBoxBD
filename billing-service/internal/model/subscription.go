package model

import "time"

type SubscriptionPlan   string
type SubscriptionStatus string
type BillingCycle       string

const (
	PlanStarter    SubscriptionPlan = "starter"
	PlanPro        SubscriptionPlan = "pro"
	PlanEnterprise SubscriptionPlan = "enterprise"

	SubStatusActive    SubscriptionStatus = "active"
	SubStatusExpired   SubscriptionStatus = "expired"
	SubStatusSuspended SubscriptionStatus = "suspended"
	SubStatusCancelled SubscriptionStatus = "cancelled"

	CycleMonthly BillingCycle = "monthly"
	CycleYearly  BillingCycle = "yearly"
)

// PlanPrice stores monthly and yearly BDT amounts per plan tier.
type PlanPrice struct {
	Monthly float64
	Yearly  float64
}

var PlanPrices = map[SubscriptionPlan]PlanPrice{
	PlanStarter:    {Monthly: 999, Yearly: 9990},
	PlanPro:        {Monthly: 2499, Yearly: 24990},
	PlanEnterprise: {Monthly: 5999, Yearly: 59990},
}

type Subscription struct {
	ID           string             `json:"id"`
	ChamberID    string             `json:"chamber_id"`
	Plan         SubscriptionPlan   `json:"plan"`
	Status       SubscriptionStatus `json:"status"`
	Amount       float64            `json:"amount"`
	Currency     string             `json:"currency"`
	BillingCycle BillingCycle       `json:"billing_cycle"`
	StartedAt    time.Time          `json:"started_at"`
	ExpiresAt    time.Time          `json:"expires_at"`
	AutoRenew    bool               `json:"auto_renew"`
	CreatedBy    string             `json:"created_by"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// SubscriptionPayment records each renewal/payment against a subscription.
type SubscriptionPayment struct {
	ID             string           `json:"id"`
	SubscriptionID string           `json:"subscription_id"`
	ChamberID      string           `json:"chamber_id"`
	Amount         float64          `json:"amount"`
	Plan           SubscriptionPlan `json:"plan"`
	Months         int              `json:"months"`
	Method         PaymentMethod    `json:"method"`
	Reference      string           `json:"reference"`
	ValidFrom      time.Time        `json:"valid_from"`
	ValidUntil     time.Time        `json:"valid_until"`
	RecordedBy     string           `json:"recorded_by"`
	CreatedAt      time.Time        `json:"created_at"`
}

type CreateSubscriptionRequest struct {
	ChamberID    string           `json:"chamber_id"    binding:"required"`
	Plan         SubscriptionPlan `json:"plan"          binding:"required,oneof=starter pro enterprise"`
	BillingCycle BillingCycle     `json:"billing_cycle" binding:"required,oneof=monthly yearly"`
	AutoRenew    bool             `json:"auto_renew"`
	Method       PaymentMethod    `json:"method"        binding:"required,oneof=cash bkash bank_transfer stripe card"`
	Reference    string           `json:"reference"`
}

type RenewSubscriptionRequest struct {
	Months    int           `json:"months"    binding:"required,min=1,max=12"`
	Method    PaymentMethod `json:"method"    binding:"required,oneof=cash bkash bank_transfer stripe card"`
	Reference string        `json:"reference"`
}
