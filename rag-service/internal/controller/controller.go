package controller

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"rag-service/internal/chunker"
	"rag-service/internal/config"
	"rag-service/internal/embedding"
	"rag-service/internal/model"
	"rag-service/internal/retrieval"
	"rag-service/internal/vector"
)

type Controller struct {
	cfg       *config.Config
	chunker   *chunker.Chunker
	embedder  *embedding.Client
	qdrant    *vector.QdrantClient
	retriever *retrieval.HybridRetriever
	db        *sql.DB
	log       *zap.Logger
}

func New(cfg *config.Config, db *sql.DB, log *zap.Logger) *Controller {
	emb := embedding.NewClient(cfg.EmbeddingURL, cfg.EmbeddingModel)
	qdr := vector.NewQdrantClient(cfg.QdrantURL, cfg.QdrantCollection)
	chk := chunker.New(cfg.ChunkSize, cfg.ChunkOverlap)
	ret := retrieval.NewHybridRetriever(qdr, emb, db, cfg.TopK, cfg.ScoreThreshold, log)

	return &Controller{
		cfg:       cfg,
		chunker:   chk,
		embedder:  emb,
		qdrant:    qdr,
		retriever: ret,
		db:        db,
		log:       log,
	}
}

func (c *Controller) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok", "service": "rag-service"})
}

// Ingest accepts raw document content, chunks it, embeds it, and upserts into Qdrant.
func (c *Controller) Ingest(ctx *gin.Context) {
	var req model.IngestRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chunks := c.chunker.Split(req.Content)
	if len(chunks) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "content produced no chunks"})
		return
	}

	texts := make([]string, len(chunks))
	for i, ch := range chunks {
		texts[i] = ch.Content
	}

	vecs, err := c.embedder.Embed(ctx.Request.Context(), texts)
	if err != nil {
		c.log.Error("embed failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "embedding failed"})
		return
	}

	points := make([]model.QdrantPoint, 0, len(chunks))
	for i, ch := range chunks {
		meta := req.Metadata
		meta.ChunkIndex = ch.Index
		meta.Source = ch.Content

		points = append(points, model.QdrantPoint{
			ID:      vector.NewPointID(),
			Vector:  vecs[i],
			Payload: meta,
		})
	}

	if err := c.qdrant.UpsertPoints(ctx.Request.Context(), points); err != nil {
		c.log.Error("qdrant upsert failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "vector indexing failed"})
		return
	}

	// Also index in BM25 table
	c.indexBM25(ctx, req.DocumentID, chunks)

	ctx.JSON(http.StatusOK, model.IngestResponse{
		DocumentID: req.DocumentID,
		ChunkCount: len(chunks),
		Indexed:    true,
		ModelUsed:  c.cfg.EmbeddingModel,
	})
}

// Retrieve runs hybrid RAG retrieval.
func (c *Controller) Retrieve(ctx *gin.Context) {
	var req model.RetrieveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := c.retriever.Retrieve(ctx.Request.Context(), &req)
	if err != nil {
		c.log.Error("retrieve failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "retrieval failed"})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (c *Controller) indexBM25(ctx *gin.Context, documentID string, chunks []chunker.TextChunk) {
	for _, ch := range chunks {
		_, err := c.db.ExecContext(ctx.Request.Context(),
			`INSERT INTO bm25_index (id, document_id, chunk_index, content, created_at, updated_at)
			 VALUES (gen_random_uuid(), $1, $2, $3, now(), now())
			 ON CONFLICT DO NOTHING`,
			documentID, ch.Index, ch.Content,
		)
		if err != nil {
			c.log.Warn("bm25 index insert failed", zap.Error(err), zap.Int("chunk", ch.Index))
		}
	}
}
