package model

// CaseFilter holds query-param driven filters for listing cases.
// Date fields use YYYY-MM-DD string format (parsed in repository layer).
type CaseFilter struct {
	ChamberID string `form:"chamber_id"`
	Status    string `form:"status"    binding:"omitempty,oneof=active pending closed adjourned"`
	Type      string `form:"type"      binding:"omitempty,oneof=Civil Criminal Commercial Family Writ"`
	Priority  string `form:"priority"  binding:"omitempty,oneof=low medium high"`
	ClientID  string `form:"client_id"`
	Search    string `form:"search"`
	DateFrom  string `form:"date_from"` // YYYY-MM-DD
	DateTo    string `form:"date_to"`   // YYYY-MM-DD
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

func (f *CaseFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
}

func (f *CaseFilter) Offset() int { return (f.Page - 1) * f.Limit }

// HearingFilter holds query-param driven filters for listing hearings.
type HearingFilter struct {
	CaseID    string `form:"case_id"`
	ChamberID string `form:"chamber_id"`
	Status    string `form:"status"   binding:"omitempty,oneof=scheduled completed adjourned cancelled"`
	Court     string `form:"court"`
	DateFrom  string `form:"date_from"` // YYYY-MM-DD
	DateTo    string `form:"date_to"`   // YYYY-MM-DD
	Upcoming  bool   `form:"upcoming"`  // true → only future scheduled hearings
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

func (f *HearingFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
}

func (f *HearingFilter) Offset() int { return (f.Page - 1) * f.Limit }
