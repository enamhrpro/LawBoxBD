package model

type DocumentFilter struct {
	PageQuery
	CaseID   string `form:"case_id"`
	Source   string `form:"source"`
	MimeType string `form:"mime_type"`
	Search   string `form:"search"`
}
