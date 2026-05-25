package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"rag-service/internal/model"
)

// QdrantClient wraps Qdrant REST API.
type QdrantClient struct {
	baseURL    string
	collection string
	httpClient *http.Client
}

func NewQdrantClient(baseURL, collection string) *QdrantClient {
	return &QdrantClient{
		baseURL:    baseURL,
		collection: collection,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// UpsertPoints inserts or updates points in Qdrant.
func (q *QdrantClient) UpsertPoints(ctx context.Context, points []model.QdrantPoint) error {
	type qdrantPoint struct {
		ID      string                 `json:"id"`
		Vector  []float32              `json:"vector"`
		Payload map[string]interface{} `json:"payload"`
	}
	type upsertBody struct {
		Points []qdrantPoint `json:"points"`
	}

	qPoints := make([]qdrantPoint, 0, len(points))
	for _, p := range points {
		payload, _ := payloadFromMetadata(p.Payload)
		qPoints = append(qPoints, qdrantPoint{
			ID:      p.ID,
			Vector:  p.Vector,
			Payload: payload,
		})
	}

	body := upsertBody{Points: qPoints}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/collections/%s/points", q.baseURL, q.collection)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("qdrant upsert: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("qdrant upsert returned %d", resp.StatusCode)
	}
	return nil
}

// Search performs vector similarity search.
func (q *QdrantClient) Search(ctx context.Context, vector []float32, topK int, threshold float64, filter map[string]interface{}) ([]model.QdrantSearchResult, error) {
	type searchBody struct {
		Vector      []float32              `json:"vector"`
		Limit       int                    `json:"limit"`
		ScoreThresh float64                `json:"score_threshold,omitempty"`
		Filter      map[string]interface{} `json:"filter,omitempty"`
		WithPayload bool                   `json:"with_payload"`
	}

	body := searchBody{
		Vector:      vector,
		Limit:       topK,
		ScoreThresh: threshold,
		Filter:      filter,
		WithPayload: true,
	}
	b, _ := json.Marshal(body)

	url := fmt.Sprintf("%s/collections/%s/points/search", q.baseURL, q.collection)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("qdrant search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("qdrant search returned %d", resp.StatusCode)
	}

	type searchResp struct {
		Result []struct {
			ID      string                 `json:"id"`
			Score   float64                `json:"score"`
			Payload map[string]interface{} `json:"payload"`
		} `json:"result"`
	}

	var sr searchResp
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, err
	}

	results := make([]model.QdrantSearchResult, 0, len(sr.Result))
	for _, r := range sr.Result {
		meta := metadataFromPayload(r.Payload)
		results = append(results, model.QdrantSearchResult{
			ID:      r.ID,
			Score:   r.Score,
			Payload: meta,
		})
	}
	return results, nil
}

// EnsureCollection creates the collection if it doesn't exist.
func (q *QdrantClient) EnsureCollection(ctx context.Context, vectorSize int) error {
	type vectorParams struct {
		Size     int    `json:"size"`
		Distance string `json:"distance"`
	}
	type body struct {
		Vectors vectorParams `json:"vectors"`
	}

	b, _ := json.Marshal(body{Vectors: vectorParams{Size: vectorSize, Distance: "Cosine"}})
	url := fmt.Sprintf("%s/collections/%s", q.baseURL, q.collection)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// 200 = created, 409 = already exists — both are fine
	return nil
}

func NewPointID() string {
	return uuid.New().String()
}

func payloadFromMetadata(m model.ChunkMetadata) (map[string]interface{}, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var out map[string]interface{}
	err = json.Unmarshal(b, &out)
	return out, err
}

func metadataFromPayload(p map[string]interface{}) model.ChunkMetadata {
	b, _ := json.Marshal(p)
	var m model.ChunkMetadata
	_ = json.Unmarshal(b, &m)
	return m
}
