package model

import "time"

type HearingType   string
type HearingStatus string

const (
	HearingTypeMention    HearingType = "Mention"
	HearingTypeTrial      HearingType = "Trial"
	HearingTypeArguments  HearingType = "Arguments"
	HearingTypeJudgment   HearingType = "Judgment"
	HearingTypeBail       HearingType = "Bail"
	HearingTypeInjunction HearingType = "Injunction"
	HearingTypeOther      HearingType = "Other"

	HearingStatusScheduled HearingStatus = "scheduled"
	HearingStatusCompleted HearingStatus = "completed"
	HearingStatusAdjourned HearingStatus = "adjourned"
	HearingStatusCancelled HearingStatus = "cancelled"
)

type Hearing struct {
	ID          string        `json:"id"`
	CaseID      string        `json:"case_id"`
	ChamberID   string        `json:"chamber_id"`
	Title       string        `json:"title"`
	ScheduledAt time.Time     `json:"scheduled_at"`
	Court       string        `json:"court"`
	Room        string        `json:"room"`
	Type        HearingType   `json:"type"`
	Purpose     string        `json:"purpose"`
	Status      HearingStatus `json:"status"`
	Notes       string        `json:"notes"`
	CreatedBy   string        `json:"created_by"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type CreateHearingRequest struct {
	Title       string      `json:"title"        binding:"required,min=2,max=255"`
	ScheduledAt time.Time   `json:"scheduled_at" binding:"required"`
	Court       string      `json:"court"        binding:"required"`
	Room        string      `json:"room"`
	Type        HearingType `json:"type"         binding:"required,oneof=Mention Trial Arguments Judgment Bail Injunction Other"`
	Purpose     string      `json:"purpose"`
	Notes       string      `json:"notes"`
}

type UpdateHearingRequest struct {
	Title       string        `json:"title"        binding:"omitempty,min=2,max=255"`
	ScheduledAt *time.Time    `json:"scheduled_at"`
	Court       string        `json:"court"`
	Room        string        `json:"room"`
	Type        HearingType   `json:"type"         binding:"omitempty,oneof=Mention Trial Arguments Judgment Bail Injunction Other"`
	Purpose     string        `json:"purpose"`
	Status      HearingStatus `json:"status"       binding:"omitempty,oneof=scheduled completed adjourned cancelled"`
	Notes       string        `json:"notes"`
}
