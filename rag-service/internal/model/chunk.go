package model

import "time"

// ChunkMetadata mirrors the Qdrant payload fields.
type ChunkMetadata struct {
	Source        string `json:"source"`
	Filename      string `json:"filename"`
	DocumentTitle string `json:"document_title"`
	LawName       string `json:"law_name,omitempty"`
	SectionNo     string `json:"section_no,omitempty"`
	IssueDate     string `json:"issue_date,omitempty"`
	ChunkIndex    int    `json:"chunk_index"`
	Jurisdiction  string `json:"jurisdiction,omitempty"`
	Court         string `json:"court,omitempty"`
	Language      string `json:"language"`
	DocumentID    string `json:"document_id"`
}

type Chunk struct {
	ID          string        `json:"id"`
	DocumentID  string        `json:"document_id"`
	ChunkIndex  int           `json:"chunk_index"`
	Content     string        `json:"content"`
	TokenCount  int           `json:"token_count"`
	Metadata    ChunkMetadata `json:"metadata"`
	QdrantPoint string        `json:"qdrant_point_id,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
}

// ── Ingestion request/response ────────────────────────────────────────────────

type IngestRequest struct {
	DocumentID    string        `json:"document_id"   binding:"required"`
	Content       string        `json:"content"       binding:"required"`
	Metadata      ChunkMetadata `json:"metadata"      binding:"required"`
	ForceReindex  bool          `json:"force_reindex"`
}

type IngestResponse struct {
	DocumentID  string `json:"document_id"`
	ChunkCount  int    `json:"chunk_count"`
	Indexed     bool   `json:"indexed"`
	ModelUsed   string `json:"model_used"`
}

// ── Retrieval request/response ────────────────────────────────────────────────

type RetrieveRequest struct {
	Query          string   `json:"query"          binding:"required,min=3"`
	ChamberID      *string  `json:"chamber_id"`
	Language       string   `json:"language"`
	TopK           *int     `json:"top_k"`
	ScoreThreshold *float64 `json:"score_threshold"`
	Filters        *Filters `json:"filters"`
	UseHybrid      bool     `json:"use_hybrid"`
	UseRerank      bool     `json:"use_rerank"`
}

type Filters struct {
	DocumentType string `json:"document_type,omitempty"`
	Jurisdiction string `json:"jurisdiction,omitempty"`
	Court        string `json:"court,omitempty"`
	Language     string `json:"language,omitempty"`
	DateFrom     string `json:"date_from,omitempty"`
	DateTo       string `json:"date_to,omitempty"`
}

type RetrievedChunk struct {
	ChunkID     string        `json:"chunk_id"`
	DocumentID  string        `json:"document_id"`
	Content     string        `json:"content"`
	Score       float64       `json:"score"`
	RerankScore *float64      `json:"rerank_score,omitempty"`
	Rank        int           `json:"rank"`
	Metadata    ChunkMetadata `json:"metadata"`
}

type RetrieveResponse struct {
	Query       string           `json:"query"`
	Language    string           `json:"language"`
	Chunks      []RetrievedChunk `json:"chunks"`
	TotalFound  int              `json:"total_found"`
	ModelUsed   string           `json:"model_used"`
	LatencyMs   int64            `json:"latency_ms"`
	SearchMode  string           `json:"search_mode"` // semantic | hybrid | bm25
}

// ── Qdrant types ──────────────────────────────────────────────────────────────

type QdrantPoint struct {
	ID      string        `json:"id"`
	Vector  []float32     `json:"vector"`
	Payload ChunkMetadata `json:"payload"`
}

type QdrantSearchRequest struct {
	Vector      []float32              `json:"vector"`
	Limit       int                    `json:"limit"`
	ScoreThresh float64                `json:"score_threshold"`
	Filter      map[string]interface{} `json:"filter,omitempty"`
	WithPayload bool                   `json:"with_payload"`
}

type QdrantSearchResult struct {
	ID      string        `json:"id"`
	Score   float64       `json:"score"`
	Payload ChunkMetadata `json:"payload"`
}

// ── Embedding types ───────────────────────────────────────────────────────────

type EmbedRequest struct {
	Texts  []string `json:"texts"`
	Model  string   `json:"model"`
}

type EmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Model      string      `json:"model"`
	Dimensions int         `json:"dimensions"`
}
