package retrieval

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
	"rag-service/internal/embedding"
	"rag-service/internal/model"
	"rag-service/internal/vector"
)

// HybridRetriever combines semantic (Qdrant) and BM25 (PostgreSQL) search.
type HybridRetriever struct {
	qdrant    *vector.QdrantClient
	embedder  *embedding.Client
	db        *sql.DB
	log       *zap.Logger
	topK      int
	threshold float64
}

func NewHybridRetriever(
	qdrant *vector.QdrantClient,
	embedder *embedding.Client,
	db *sql.DB,
	topK int,
	threshold float64,
	log *zap.Logger,
) *HybridRetriever {
	return &HybridRetriever{
		qdrant:    qdrant,
		embedder:  embedder,
		db:        db,
		log:       log,
		topK:      topK,
		threshold: threshold,
	}
}

// Retrieve runs the full hybrid retrieval pipeline.
func (h *HybridRetriever) Retrieve(ctx context.Context, req *model.RetrieveRequest) (*model.RetrieveResponse, error) {
	start := time.Now()

	topK := h.topK
	if req.TopK != nil && *req.TopK > 0 {
		topK = *req.TopK
	}
	threshold := h.threshold
	if req.ScoreThreshold != nil {
		threshold = *req.ScoreThreshold
	}

	var chunks []model.RetrievedChunk
	searchMode := "semantic"

	if req.UseHybrid {
		searchMode = "hybrid"
		semantic, bm25, err := h.hybridSearch(ctx, req.Query, topK, threshold, req.Filters)
		if err != nil {
			return nil, err
		}
		chunks = reciprocalRankFusion(semantic, bm25, topK)
	} else {
		semantic, err := h.semanticSearch(ctx, req.Query, topK, threshold, req.Filters)
		if err != nil {
			return nil, err
		}
		chunks = semantic
	}

	if req.UseRerank && len(chunks) > 1 {
		chunks = h.rerankByScore(chunks)
		searchMode += "+rerank"
	}

	return &model.RetrieveResponse{
		Query:      req.Query,
		Language:   req.Language,
		Chunks:     chunks,
		TotalFound: len(chunks),
		ModelUsed:  h.embedder.ModelName(),
		LatencyMs:  time.Since(start).Milliseconds(),
		SearchMode: searchMode,
	}, nil
}

func (h *HybridRetriever) semanticSearch(ctx context.Context, query string, topK int, threshold float64, filters *model.Filters) ([]model.RetrievedChunk, error) {
	vec, err := h.embedder.EmbedOne(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	qdrantFilter := buildQdrantFilter(filters)
	results, err := h.qdrant.Search(ctx, vec, topK, threshold, qdrantFilter)
	if err != nil {
		return nil, fmt.Errorf("qdrant search: %w", err)
	}

	chunks := make([]model.RetrievedChunk, 0, len(results))
	for i, r := range results {
		chunks = append(chunks, model.RetrievedChunk{
			ChunkID:    r.ID,
			DocumentID: r.Payload.DocumentID,
			Content:    r.Payload.Source,
			Score:      r.Score,
			Rank:       i + 1,
			Metadata:   r.Payload,
		})
	}
	return chunks, nil
}

func (h *HybridRetriever) bm25Search(ctx context.Context, query string, topK int, filters *model.Filters) ([]model.RetrievedChunk, error) {
	where := "tsvector_col @@ plainto_tsquery($1)"
	args := []interface{}{query, topK}

	rows, err := h.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT chunk_id, document_id, content,
		       ts_rank(tsvector_col, plainto_tsquery($1)) AS score
		FROM bm25_index
		WHERE %s
		ORDER BY score DESC
		LIMIT $2`, where), args...)
	if err != nil {
		return nil, fmt.Errorf("bm25 search: %w", err)
	}
	defer rows.Close()

	var chunks []model.RetrievedChunk
	rank := 1
	for rows.Next() {
		var c model.RetrievedChunk
		var chunkID, docID *string
		if err := rows.Scan(&chunkID, &docID, &c.Content, &c.Score); err != nil {
			continue
		}
		if chunkID != nil {
			c.ChunkID = *chunkID
		}
		if docID != nil {
			c.DocumentID = *docID
		}
		c.Rank = rank
		rank++
		chunks = append(chunks, c)
	}
	return chunks, nil
}

func (h *HybridRetriever) hybridSearch(ctx context.Context, query string, topK int, threshold float64, filters *model.Filters) ([]model.RetrievedChunk, []model.RetrievedChunk, error) {
	semantic, err := h.semanticSearch(ctx, query, topK*2, threshold, filters)
	if err != nil {
		return nil, nil, err
	}
	bm25, err := h.bm25Search(ctx, query, topK*2, filters)
	if err != nil {
		h.log.Warn("bm25 search failed, falling back to semantic only", zap.Error(err))
		return semantic, nil, nil
	}
	return semantic, bm25, nil
}

// reciprocalRankFusion merges semantic and BM25 results using RRF algorithm.
// k=60 is the standard constant.
func reciprocalRankFusion(semantic, bm25 []model.RetrievedChunk, topK int) []model.RetrievedChunk {
	const k = 60.0
	scores := map[string]float64{}
	byID := map[string]model.RetrievedChunk{}

	for i, c := range semantic {
		scores[c.ChunkID] += 1.0 / (k + float64(i+1))
		byID[c.ChunkID] = c
	}
	for i, c := range bm25 {
		scores[c.ChunkID] += 1.0 / (k + float64(i+1))
		if _, ok := byID[c.ChunkID]; !ok {
			byID[c.ChunkID] = c
		}
	}

	type scored struct {
		id    string
		score float64
	}
	var ranked []scored
	for id, s := range scores {
		ranked = append(ranked, scored{id, s})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })

	result := make([]model.RetrievedChunk, 0, topK)
	for i, r := range ranked {
		if i >= topK {
			break
		}
		c := byID[r.id]
		c.Score = r.score
		c.Rank = i + 1
		result = append(result, c)
	}
	return result
}

// rerankByScore sorts by combined score (semantic + BM25 weighted).
func (h *HybridRetriever) rerankByScore(chunks []model.RetrievedChunk) []model.RetrievedChunk {
	sort.Slice(chunks, func(i, j int) bool {
		return chunks[i].Score > chunks[j].Score
	})
	for i := range chunks {
		s := chunks[i].Score
		chunks[i].RerankScore = &s
		chunks[i].Rank = i + 1
	}
	return chunks
}

func buildQdrantFilter(f *model.Filters) map[string]interface{} {
	if f == nil {
		return nil
	}
	must := []map[string]interface{}{}

	addMatch := func(field, value string) {
		if value != "" {
			must = append(must, map[string]interface{}{
				"key":   field,
				"match": map[string]interface{}{"value": value},
			})
		}
	}

	addMatch("document_type", f.DocumentType)
	addMatch("jurisdiction",  f.Jurisdiction)
	addMatch("court",         f.Court)
	addMatch("language",      f.Language)

	if f.DateFrom != "" || f.DateTo != "" {
		r := map[string]interface{}{}
		if f.DateFrom != "" {
			r["gte"] = f.DateFrom
		}
		if f.DateTo != "" {
			r["lte"] = f.DateTo
		}
		must = append(must, map[string]interface{}{"key": "issue_date", "range": r})
	}

	if len(must) == 0 {
		return nil
	}
	return map[string]interface{}{"must": must}
}

// cosineSimilarity computes cosine similarity between two equal-length vectors.
func cosineSimilarity(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// contextCompress trims chunks to fit within a max token budget.
func ContextCompress(chunks []model.RetrievedChunk, maxTokens int) []model.RetrievedChunk {
	total := 0
	var out []model.RetrievedChunk
	for _, c := range chunks {
		tokens := len(strings.Fields(c.Content))
		if total+tokens > maxTokens {
			break
		}
		total += tokens
		out = append(out, c)
	}
	return out
}
