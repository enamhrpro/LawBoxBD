package model

import "time"

type LegalDocument struct {
	ID              string     `db:"id"               json:"id"`
	ChamberID       *string    `db:"chamber_id"       json:"chamber_id,omitempty"`
	DocumentType    string     `db:"document_type"    json:"document_type"`
	JurisdictionID  *string    `db:"jurisdiction_id"  json:"jurisdiction_id,omitempty"`
	CourtID         *string    `db:"court_id"         json:"court_id,omitempty"`
	CategoryID      *string    `db:"category_id"      json:"category_id,omitempty"`
	Title           string     `db:"title"            json:"title"`
	LawName         *string    `db:"law_name"         json:"law_name,omitempty"`
	ActNumber       *string    `db:"act_number"       json:"act_number,omitempty"`
	SectionNo       *string    `db:"section_no"       json:"section_no,omitempty"`
	IssueDate       *time.Time `db:"issue_date"       json:"issue_date,omitempty"`
	EffectiveDate   *time.Time `db:"effective_date"   json:"effective_date,omitempty"`
	Language        string     `db:"language"         json:"language"`
	Status          string     `db:"status"           json:"status"`
	FullText        *string    `db:"full_text"        json:"full_text,omitempty"`
	Summary         *string    `db:"summary"          json:"summary,omitempty"`
	Keywords        []string   `db:"keywords"         json:"keywords,omitempty"`
	SourceFilePath  *string    `db:"source_file_path" json:"source_file_path,omitempty"`
	SourceFilename  *string    `db:"source_filename"  json:"source_filename,omitempty"`
	Checksum        *string    `db:"checksum"         json:"checksum,omitempty"`
	IsIndexed       bool       `db:"is_indexed"       json:"is_indexed"`
	IndexedAt       *time.Time `db:"indexed_at"       json:"indexed_at,omitempty"`
	ChunkCount      int        `db:"chunk_count"      json:"chunk_count"`
	EmbeddingModel  *string    `db:"embedding_model"  json:"embedding_model,omitempty"`
	CreatedAt       time.Time  `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"       json:"updated_at"`
}

type CreateDocumentRequest struct {
	ChamberID      *string    `json:"chamber_id"`
	DocumentType   string     `json:"document_type"  binding:"required,oneof=statute case_law act judgment regulation circular treaty ordinance"`
	JurisdictionID *string    `json:"jurisdiction_id"`
	CourtID        *string    `json:"court_id"`
	CategoryID     *string    `json:"category_id"`
	Title          string     `json:"title"          binding:"required,min=3,max=500"`
	LawName        *string    `json:"law_name"`
	ActNumber      *string    `json:"act_number"`
	SectionNo      *string    `json:"section_no"`
	IssueDate      *time.Time `json:"issue_date"`
	EffectiveDate  *time.Time `json:"effective_date"`
	Language       string     `json:"language"       binding:"required,oneof=en bn bi"`
	FullText       *string    `json:"full_text"`
	Summary        *string    `json:"summary"`
	Keywords       []string   `json:"keywords"`
	SourceFilePath *string    `json:"source_file_path"`
	SourceFilename *string    `json:"source_filename"`
}

type UpdateDocumentRequest struct {
	Title         *string    `json:"title"`
	Summary       *string    `json:"summary"`
	Keywords      []string   `json:"keywords"`
	Status        *string    `json:"status"`
	SectionNo     *string    `json:"section_no"`
	IssueDate     *time.Time `json:"issue_date"`
	EffectiveDate *time.Time `json:"effective_date"`
}

type DocumentListRequest struct {
	ChamberID    *string `form:"chamber_id"`
	DocumentType *string `form:"document_type"`
	Language     *string `form:"language"`
	IsIndexed    *bool   `form:"is_indexed"`
	Query        *string `form:"q"`
	Page         int     `form:"page"`
	PageSize     int     `form:"page_size"`
}

type DocumentListResponse struct {
	Documents []*LegalDocument `json:"documents"`
	Total     int              `json:"total"`
	Page      int              `json:"page"`
	PageSize  int              `json:"page_size"`
}

type IngestionJobRequest struct {
	DocumentID string `json:"document_id" binding:"required"`
	SourceType string `json:"source_type" binding:"required,oneof=pdf docx txt markdown url db"`
	SourcePath string `json:"source_path" binding:"required"`
}

type IngestionJob struct {
	ID          string     `db:"id"           json:"id"`
	DocumentID  *string    `db:"document_id"  json:"document_id,omitempty"`
	Status      string     `db:"status"       json:"status"`
	SourceType  string     `db:"source_type"  json:"source_type"`
	SourcePath  string     `db:"source_path"  json:"source_path"`
	ErrorMsg    *string    `db:"error_msg"    json:"error_msg,omitempty"`
	StartedAt   *time.Time `db:"started_at"   json:"started_at,omitempty"`
	CompletedAt *time.Time `db:"completed_at" json:"completed_at,omitempty"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
}

type LegalEntity struct {
	ID          string    `db:"id"          json:"id"`
	DocumentID  string    `db:"document_id" json:"document_id"`
	EntityType  string    `db:"entity_type" json:"entity_type"`
	Value       string    `db:"value"       json:"value"`
	Context     *string   `db:"context"     json:"context,omitempty"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
}
