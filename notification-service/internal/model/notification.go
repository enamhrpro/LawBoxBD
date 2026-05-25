package model

import "time"

type SendNotificationRequest struct {
	ChamberID    *string            `json:"chamber_id"`
	UserID       string             `json:"user_id"    binding:"required"`
	EventType    string             `json:"event_type" binding:"required"`
	Channels     []string           `json:"channels"   binding:"required"` // email | sms | push | whatsapp | in_app
	TemplateVars map[string]string  `json:"template_vars"`
	Language     string             `json:"language"`
	Metadata     map[string]interface{} `json:"metadata"`
}

type ScheduleNotificationRequest struct {
	ChamberID    *string            `json:"chamber_id"`
	UserID       string             `json:"user_id"      binding:"required"`
	EventType    string             `json:"event_type"   binding:"required"`
	EntityID     *string            `json:"entity_id"`
	Channels     []string           `json:"channels"     binding:"required"`
	TemplateVars map[string]string  `json:"template_vars"`
	Language     string             `json:"language"`
	ScheduledAt  time.Time          `json:"scheduled_at" binding:"required"`
}

type Notification struct {
	ID             string     `db:"id"              json:"id"`
	ChamberID      *string    `db:"chamber_id"      json:"chamber_id,omitempty"`
	UserID         string     `db:"user_id"         json:"user_id"`
	EventType      string     `db:"event_type"      json:"event_type"`
	Channel        string     `db:"channel"         json:"channel"`
	Recipient      string     `db:"recipient"       json:"recipient"`
	Subject        *string    `db:"subject"         json:"subject,omitempty"`
	Body           string     `db:"body"            json:"body"`
	Status         string     `db:"status"          json:"status"`
	Provider       *string    `db:"provider"        json:"provider,omitempty"`
	ProviderMsgID  *string    `db:"provider_msg_id" json:"provider_msg_id,omitempty"`
	ErrorMsg       *string    `db:"error_msg"       json:"error_msg,omitempty"`
	AttemptCount   int        `db:"attempt_count"   json:"attempt_count"`
	SentAt         *time.Time `db:"sent_at"         json:"sent_at,omitempty"`
	CreatedAt      time.Time  `db:"created_at"      json:"created_at"`
}

type UserPreference struct {
	ID               string     `db:"id"                json:"id"`
	UserID           string     `db:"user_id"           json:"user_id"`
	ChamberID        string     `db:"chamber_id"        json:"chamber_id"`
	EmailEnabled     bool       `db:"email_enabled"     json:"email_enabled"`
	SMSEnabled       bool       `db:"sms_enabled"       json:"sms_enabled"`
	PushEnabled      bool       `db:"push_enabled"      json:"push_enabled"`
	WhatsAppEnabled  bool       `db:"whatsapp_enabled"  json:"whatsapp_enabled"`
	InAppEnabled     bool       `db:"in_app_enabled"    json:"in_app_enabled"`
	CreatedAt        time.Time  `db:"created_at"        json:"created_at"`
}

type UpdatePreferencesRequest struct {
	EmailEnabled     *bool `json:"email_enabled"`
	SMSEnabled       *bool `json:"sms_enabled"`
	PushEnabled      *bool `json:"push_enabled"`
	WhatsAppEnabled  *bool `json:"whatsapp_enabled"`
	InAppEnabled     *bool `json:"in_app_enabled"`
}
