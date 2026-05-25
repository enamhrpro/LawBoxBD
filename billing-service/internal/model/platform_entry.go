package model

import "time"

type EntryType string

const (
	EntryIncome     EntryType = "income"
	EntryExpense    EntryType = "expense"
	EntryDeposit    EntryType = "deposit"
	EntryReceivable EntryType = "receivable"
	EntryPayable    EntryType = "payable"
)

type PlatformEntry struct {
	ID          string    `json:"id"`
	Type        EntryType `json:"type"`
	Category    string    `json:"category"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	Reference   string    `json:"reference"`
	EntryDate   time.Time `json:"entry_date"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreatePlatformEntryRequest struct {
	Type        EntryType `json:"type"        binding:"required,oneof=income expense deposit receivable payable"`
	Category    string    `json:"category"    binding:"required,min=2,max=100"`
	Amount      float64   `json:"amount"      binding:"required,gt=0"`
	Description string    `json:"description"`
	Reference   string    `json:"reference"`
	EntryDate   string    `json:"entry_date"  binding:"required"` // YYYY-MM-DD
}

type UpdatePlatformEntryRequest struct {
	Type        EntryType `json:"type"        binding:"omitempty,oneof=income expense deposit receivable payable"`
	Category    string    `json:"category"    binding:"omitempty,min=2,max=100"`
	Amount      float64   `json:"amount"      binding:"omitempty,gt=0"`
	Description string    `json:"description"`
	Reference   string    `json:"reference"`
	EntryDate   string    `json:"entry_date"`
}

type PlatformEntryFilter struct {
	Type      string `form:"type"`
	Category  string `form:"category"`
	DateFrom  string `form:"date_from"`
	DateTo    string `form:"date_to"`
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
}

type PlatformSummary struct {
	TotalIncome     float64 `json:"total_income"`
	TotalExpense    float64 `json:"total_expense"`
	TotalDeposit    float64 `json:"total_deposit"`
	TotalReceivable float64 `json:"total_receivable"`
	TotalPayable    float64 `json:"total_payable"`
	NetIncome       float64 `json:"net_income"`
	GrossProfit     float64 `json:"gross_profit"`
}

type StatementLine struct {
	Period    string  `json:"period"`
	Income    float64 `json:"income"`
	Expense   float64 `json:"expense"`
	Deposit   float64 `json:"deposit"`
	NetIncome float64 `json:"net_income"`
}
