package model

type InvoiceFilter struct {
	ChamberID string `form:"chamber_id"`
	CaseID    string `form:"case_id"`
	ClientID  string `form:"client_id"`
	Status    string `form:"status"  binding:"omitempty,oneof=unpaid partial paid overdue cancelled"`
	DateFrom  string `form:"date_from"` // YYYY-MM-DD (due_date range)
	DateTo    string `form:"date_to"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

func (f *InvoiceFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
}
func (f *InvoiceFilter) Offset() int { return (f.Page - 1) * f.Limit }

type SubscriptionFilter struct {
	ChamberID string `form:"chamber_id"`
	Plan      string `form:"plan"   binding:"omitempty,oneof=starter pro enterprise"`
	Status    string `form:"status" binding:"omitempty,oneof=active expired suspended cancelled"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

func (f *SubscriptionFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
}
func (f *SubscriptionFilter) Offset() int { return (f.Page - 1) * f.Limit }
