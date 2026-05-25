// Package processor runs a background goroutine that picks up pending
// ingestion jobs, extracts text from uploaded files, and sends the text
// to the rag-service for chunking, embedding, and vector indexing.
package processor

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"
	"knowledge-service/internal/extractor"
	"knowledge-service/internal/ragclient"
	"knowledge-service/internal/repository"
)

const (
	pollInterval = 5 * time.Second
	batchSize    = 3  // process up to 3 jobs per tick
	minTextLen   = 20 // reject extracted text shorter than this
)

type Processor struct {
	repo      *repository.Repository
	rag       *ragclient.Client
	log       *zap.Logger
}

func New(repo *repository.Repository, rag *ragclient.Client, log *zap.Logger) *Processor {
	return &Processor{repo: repo, rag: rag, log: log}
}

// Run polls for pending jobs until ctx is cancelled. Designed to run in a goroutine.
func (p *Processor) Run(ctx context.Context) {
	p.log.Info("job processor started", zap.Duration("poll_interval", pollInterval))
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.log.Info("job processor stopped")
			return
		case <-ticker.C:
			p.processBatch(ctx)
		}
	}
}

func (p *Processor) processBatch(ctx context.Context) {
	jobs, err := p.repo.GetPendingJobs(ctx, batchSize)
	if err != nil {
		p.log.Error("fetch pending jobs", zap.Error(err))
		return
	}
	for _, job := range jobs {
		p.processOne(ctx, job)
	}
}

func (p *Processor) processOne(ctx context.Context, job *repository.PendingJob) {
	log := p.log.With(
		zap.String("job_id", job.ID),
		zap.String("doc_id", job.DocumentID),
		zap.String("type", job.SourceType),
	)
	log.Info("processing ingestion job")

	// ── Step 1: Extract text ─────────────────────────────────────────────────
	text, err := extractor.ExtractText(job.SourcePath)
	if err != nil {
		log.Error("text extraction failed", zap.Error(err))
		p.fail(ctx, job.ID, "text extraction failed: "+err.Error())
		return
	}

	text = strings.TrimSpace(text)
	if len(text) < minTextLen {
		p.fail(ctx, job.ID, "extracted text is empty or too short — check the file")
		return
	}

	log.Info("text extracted", zap.Int("chars", len(text)))

	// ── Step 2: Send to rag-service ──────────────────────────────────────────
	filename := job.Filename
	if filename == "" {
		filename = job.SourcePath
	}

	result, err := p.rag.Ingest(ctx, &ragclient.IngestRequest{
		DocumentID: job.DocumentID,
		Content:    text,
		Metadata: ragclient.Metadata{
			DocumentTitle: job.Title,
			Filename:      filename,
			LawName:       job.LawName,
			SectionNo:     job.SectionNo,
			Language:      job.Language,
			DocumentID:    job.DocumentID,
			DocumentType:  job.DocumentType,
		},
		ForceReindex: false,
	})
	if err != nil {
		log.Error("rag ingest failed", zap.Error(err))
		p.fail(ctx, job.ID, "rag ingest failed: "+err.Error())
		return
	}

	// ── Step 3: Mark success ─────────────────────────────────────────────────
	if err := p.repo.UpdateJobStatus(ctx, job.ID, "completed", ""); err != nil {
		log.Error("mark job completed", zap.Error(err))
	}
	if err := p.repo.MarkIndexed(ctx, job.DocumentID, result.ChunkCount, result.ModelUsed); err != nil {
		log.Error("mark document indexed", zap.Error(err))
	}

	log.Info("ingestion completed",
		zap.Int("chunks", result.ChunkCount),
		zap.String("model", result.ModelUsed),
	)
}

func (p *Processor) fail(ctx context.Context, jobID, reason string) {
	if err := p.repo.UpdateJobStatus(ctx, jobID, "failed", reason); err != nil {
		p.log.Error("mark job failed", zap.String("job_id", jobID), zap.Error(err))
	}
}
