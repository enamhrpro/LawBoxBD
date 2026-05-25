package model

import "time"

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

// Payment is an individual transaction that partially or fully settles an invoice.
type Payment struct {
	ID         string        `json:"id"`
	InvoiceID  string        `json:"invoice_id"`
	ChamberID  string        `json:"chamber_id"`
	Amount     float64       `json:"amount"`
	Method     PaymentMethod `json:"method"`
	Reference  string        `json:"reference"`  // bKash TrxID, bank ref, Stripe PI ID…
	IntentID   string        `json:"intent_id"`  // Stripe payment-intent ID
	Status     PaymentStatus `json:"status"`
	Notes      string        `json:"notes"`
	PaidAt     time.Time     `json:"paid_at"`
	RecordedBy string        `json:"recorded_by"`
	CreatedAt  time.Time     `json:"created_at"`
}
