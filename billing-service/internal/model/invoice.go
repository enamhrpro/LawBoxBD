package model

import (
	"encoding/json"
	"time"
)

type InvoiceStatus string
type PaymentMethod string

const (
	InvoiceStatusUnpaid    InvoiceStatus = "unpaid"
	InvoiceStatusPartial   InvoiceStatus = "partial"
	InvoiceStatusPaid      InvoiceStatus = "paid"
	InvoiceStatusOverdue   InvoiceStatus = "overdue"
	InvoiceStatusCancelled InvoiceStatus = "cancelled"

	MethodCash         PaymentMethod = "cash"
	MethodBkash        PaymentMethod = "bkash"
	MethodBankTransfer PaymentMethod = "bank_transfer"
	MethodStripe       PaymentMethod = "stripe"
	MethodCard         PaymentMethod = "card"

	DefaultCurrency = "BDT"
)

// InvoiceItem is one line on the invoice (stored as JSONB).
type InvoiceItem struct {
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	Total       float64 `json:"total"`
}

type Invoice struct {
	ID            string          `json:"id"`
	InvoiceNumber string          `json:"invoice_number"`
	CaseID        *string         `json:"case_id"`
	ClientID      string          `json:"client_id"`
	ChamberID     string          `json:"chamber_id"`
	Amount        float64         `json:"amount"`
	Paid          float64         `json:"paid"`
	Balance       float64         `json:"balance"` // computed: Amount - Paid
	Status        InvoiceStatus   `json:"status"`
	Currency      string          `json:"currency"`
	DueDate       *time.Time      `json:"due_date"`
	PaidDate      *time.Time      `json:"paid_date"`
	Description   string          `json:"description"`
	Items         json.RawMessage `json:"items"` // []InvoiceItem as JSONB
	Notes         string          `json:"notes"`
	CreatedBy     string          `json:"created_by"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type InvoiceDetail struct {
	*Invoice
	Payments []*Payment `json:"payments"`
}

type InvoiceStats struct {
	TotalBilled  float64 `json:"total_billed"`
	TotalPaid    float64 `json:"total_paid"`
	TotalDue     float64 `json:"total_due"`
	PendingCount int     `json:"pending_count"` // unpaid + partial
	OverdueCount int     `json:"overdue_count"`
}

type CreateInvoiceRequest struct {
	CaseID      *string       `json:"case_id"`
	ClientID    string        `json:"client_id"   binding:"required"`
	Amount      float64       `json:"amount"      binding:"required,gt=0"`
	DueDate     *time.Time    `json:"due_date"`
	Description string        `json:"description" binding:"required"`
	Items       []InvoiceItem `json:"items"`
	Notes       string        `json:"notes"`
}

type UpdateInvoiceRequest struct {
	DueDate     *time.Time    `json:"due_date"`
	Description string        `json:"description"`
	Notes       string        `json:"notes"`
	Status      InvoiceStatus `json:"status" binding:"omitempty,oneof=unpaid partial paid overdue cancelled"`
}

type RecordPaymentRequest struct {
	Amount    float64       `json:"amount"    binding:"required,gt=0"`
	Method    PaymentMethod `json:"method"    binding:"required,oneof=cash bkash bank_transfer stripe card"`
	Reference string        `json:"reference"`
	Notes     string        `json:"notes"`
	PaidAt    *time.Time    `json:"paid_at"`
}
