package model

import "time"

type CaseType   string
type CaseStatus string
type Priority   string

const (
	TypeCivil      CaseType = "Civil"
	TypeCriminal   CaseType = "Criminal"
	TypeCommercial CaseType = "Commercial"
	TypeFamily     CaseType = "Family"
	TypeWrit       CaseType = "Writ"

	StatusActive   CaseStatus = "active"
	StatusPending  CaseStatus = "pending"
	StatusClosed   CaseStatus = "closed"
	StatusAdjourned CaseStatus = "adjourned"

	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

type Case struct {
	ID              string     `json:"id"`
	CaseNumber      string     `json:"case_number"`
	Title           string     `json:"title"`
	Type            CaseType   `json:"type"`
	Status          CaseStatus `json:"status"`
	Priority        Priority   `json:"priority"`
	ClientID        string     `json:"client_id"`
	ChamberID       string     `json:"chamber_id"`
	LeadLawyerID    *string    `json:"lead_lawyer_id"`
	Court           string     `json:"court"`
	Judge           string     `json:"judge"`
	FiledDate       *time.Time `json:"filed_date"`
	NextHearingDate *time.Time `json:"next_hearing_date"`
	Description     string     `json:"description"`
	CreatedBy       string     `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CaseDetail struct {
	*Case
	Hearings []*Hearing `json:"hearings"`
}

type CreateCaseRequest struct {
	Title        string     `json:"title"          binding:"required,min=3,max=255"`
	Type         CaseType   `json:"type"           binding:"required,oneof=Civil Criminal Commercial Family Writ"`
	Priority     Priority   `json:"priority"       binding:"omitempty,oneof=low medium high"`
	ClientID     string     `json:"client_id"      binding:"required"`
	LeadLawyerID *string    `json:"lead_lawyer_id"`
	Court        string     `json:"court"`
	Judge        string     `json:"judge"`
	FiledDate    *time.Time `json:"filed_date"`
	Description  string     `json:"description"`
}

type UpdateCaseRequest struct {
	Title           string     `json:"title"             binding:"omitempty,min=3,max=255"`
	Type            CaseType   `json:"type"              binding:"omitempty,oneof=Civil Criminal Commercial Family Writ"`
	Status          CaseStatus `json:"status"            binding:"omitempty,oneof=active pending closed adjourned"`
	Priority        Priority   `json:"priority"          binding:"omitempty,oneof=low medium high"`
	LeadLawyerID    *string    `json:"lead_lawyer_id"`
	Court           string     `json:"court"`
	Judge           string     `json:"judge"`
	NextHearingDate *time.Time `json:"next_hearing_date"`
	Description     string     `json:"description"`
}
