package model

import "time"

type DocumentSource string

const (
	DocSourceGenerated DocumentSource = "generated"
	DocSourceUploaded  DocumentSource = "uploaded"
)

type Document struct {
	ID           string         `json:"id"`
	ChamberID    string         `json:"chamber_id"`
	CaseID       *string        `json:"case_id,omitempty"`
	Name         string         `json:"name"`
	TemplateName *string        `json:"template_name,omitempty"`
	Content      string         `json:"content,omitempty"`
	FilePath     *string        `json:"file_path,omitempty"`
	MimeType     string         `json:"mime_type"`
	SizeBytes    int64          `json:"size_bytes"`
	Source       DocumentSource `json:"source"`
	CreatedBy    string         `json:"created_by"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type GenerateRequest struct {
	CaseID       *string                `json:"case_id"`
	TemplateName string                 `json:"template_name" binding:"required"`
	Name         string                 `json:"name"          binding:"required"`
	Variables    map[string]interface{} `json:"variables"     binding:"required"`
}

type UploadMeta struct {
	CaseID *string `form:"case_id"`
	Name   string  `form:"name" binding:"required"`
}
