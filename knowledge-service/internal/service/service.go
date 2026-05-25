package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"knowledge-service/internal/config"
	"knowledge-service/internal/model"
	"knowledge-service/internal/repository"
)

type Service struct {
	repo *repository.Repository
	cfg  *config.Config
	log  *zap.Logger
}

func New(repo *repository.Repository, cfg *config.Config, log *zap.Logger) *Service {
	return &Service{repo: repo, cfg: cfg, log: log}
}

func (s *Service) CreateDocument(ctx context.Context, req *model.CreateDocumentRequest) (*model.LegalDocument, error) {
	doc, err := s.repo.CreateDocument(ctx, req)
	if err != nil {
		s.log.Error("create document failed", zap.Error(err))
		return nil, fmt.Errorf("create document: %w", err)
	}
	s.log.Info("document created", zap.String("id", doc.ID), zap.String("title", doc.Title))
	return doc, nil
}

func (s *Service) GetDocument(ctx context.Context, id string) (*model.LegalDocument, error) {
	doc, err := s.repo.GetDocument(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get document: %w", err)
	}
	if doc == nil {
		return nil, nil
	}
	return doc, nil
}

func (s *Service) ListDocuments(ctx context.Context, req *model.DocumentListRequest) (*model.DocumentListResponse, error) {
	docs, total, err := s.repo.ListDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	return &model.DocumentListResponse{
		Documents: docs,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}, nil
}

func (s *Service) SubmitIngestionJob(ctx context.Context, req *model.IngestionJobRequest) (*model.IngestionJob, error) {
	// Verify document exists
	doc, err := s.repo.GetDocument(ctx, req.DocumentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("document not found: %s", req.DocumentID)
	}

	job, err := s.repo.CreateIngestionJob(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("create ingestion job: %w", err)
	}

	s.log.Info("ingestion job queued",
		zap.String("job_id", job.ID),
		zap.String("doc_id", req.DocumentID),
		zap.String("type", req.SourceType),
	)
	return job, nil
}

func (s *Service) GetIngestionJob(ctx context.Context, id string) (*model.IngestionJob, error) {
	return s.repo.GetIngestionJob(ctx, id)
}
