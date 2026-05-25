package ragclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 300 * time.Second}, // large docs can take time
	}
}

type Metadata struct {
	DocumentTitle string `json:"document_title"`
	Filename      string `json:"filename"`
	LawName       string `json:"law_name,omitempty"`
	SectionNo     string `json:"section_no,omitempty"`
	Language      string `json:"language"`
	DocumentID    string `json:"document_id"`
	DocumentType  string `json:"document_type,omitempty"`
}

type IngestRequest struct {
	DocumentID   string   `json:"document_id"`
	Content      string   `json:"content"`
	Metadata     Metadata `json:"metadata"`
	ForceReindex bool     `json:"force_reindex"`
}

type IngestResponse struct {
	DocumentID string `json:"document_id"`
	ChunkCount int    `json:"chunk_count"`
	Indexed    bool   `json:"indexed"`
	ModelUsed  string `json:"model_used"`
}

func (c *Client) Ingest(ctx context.Context, req *IngestRequest) (*IngestResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal ingest request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/api/v1/rag/ingest", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("rag-service unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&errBody) //nolint:errcheck
		return nil, fmt.Errorf("rag-service returned %d: %s", resp.StatusCode, errBody.Error)
	}

	var result IngestResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode ingest response: %w", err)
	}
	return &result, nil
}
