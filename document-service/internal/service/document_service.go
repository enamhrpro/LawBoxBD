package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"

	"document-service/internal/model"
	"document-service/internal/pdf"
	"document-service/internal/repository"
	"document-service/internal/storage"
	"document-service/internal/tmpl"

	"github.com/google/uuid"
)

var (
	ErrDocumentNotFound    = errors.New("document not found")
	ErrTemplateNotFound    = errors.New("template not found")
	ErrMissingRequiredVars = errors.New("missing required template variables")
)

type DocumentService interface {
	Generate(ctx context.Context, chamberID, userID string, req model.GenerateRequest) (*model.Document, error)
	Upload(ctx context.Context, chamberID, userID string, meta model.UploadMeta, fh *multipart.FileHeader) (*model.Document, error)
	GetByID(ctx context.Context, chamberID, id string) (*model.Document, error)
	List(ctx context.Context, chamberID string, f model.DocumentFilter) ([]*model.Document, int, error)
	Download(ctx context.Context, chamberID, id string) (*model.Document, io.ReadCloser, error)
	GeneratePDF(ctx context.Context, chamberID, id string) (*model.Document, io.Reader, error)
	Delete(ctx context.Context, chamberID, id string) error
}

type documentService struct {
	repo    repository.DocumentRepository
	engine  *tmpl.Engine
	store   storage.Store
	pdfGen  pdf.Generator
}

func NewDocumentService(
	repo repository.DocumentRepository,
	engine *tmpl.Engine,
	store storage.Store,
	pdfGen pdf.Generator,
) DocumentService {
	return &documentService{repo: repo, engine: engine, store: store, pdfGen: pdfGen}
}

func (s *documentService) Generate(ctx context.Context, chamberID, userID string, req model.GenerateRequest) (*model.Document, error) {
	info, ok := tmpl.GetInfo(req.TemplateName)
	if !ok {
		return nil, ErrTemplateNotFound
	}

	// Validate required variables
	for _, v := range info.Variables {
		if v.Required {
			if val, exists := req.Variables[v.Name]; !exists || val == "" || val == nil {
				return nil, fmt.Errorf("%w: %s", ErrMissingRequiredVars, v.Name)
			}
		}
	}

	content, err := s.engine.Render(req.TemplateName, req.Variables)
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}

	tmplName := req.TemplateName
	key, size, err := s.store.Save(chamberID, req.Name+".txt", "text/plain", bytes.NewReader([]byte(content)))
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}

	doc := &model.Document{
		ID:           uuid.New().String(),
		ChamberID:    chamberID,
		CaseID:       req.CaseID,
		Name:         req.Name,
		TemplateName: &tmplName,
		Content:      content,
		FilePath:     &key,
		MimeType:     "text/plain",
		SizeBytes:    size,
		Source:       model.DocSourceGenerated,
		CreatedBy:    userID,
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		_ = s.store.Delete(key)
		return nil, err
	}
	return doc, nil
}

func (s *documentService) Upload(ctx context.Context, chamberID, userID string, meta model.UploadMeta, fh *multipart.FileHeader) (*model.Document, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("open upload: %w", err)
	}
	defer f.Close()

	mimeType := fh.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	key, size, err := s.store.Save(chamberID, fh.Filename, mimeType, f)
	if err != nil {
		return nil, fmt.Errorf("store upload: %w", err)
	}

	doc := &model.Document{
		ID:        uuid.New().String(),
		ChamberID: chamberID,
		CaseID:    meta.CaseID,
		Name:      meta.Name,
		FilePath:  &key,
		MimeType:  mimeType,
		SizeBytes: size,
		Source:    model.DocSourceUploaded,
		CreatedBy: userID,
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		_ = s.store.Delete(key)
		return nil, err
	}
	return doc, nil
}

func (s *documentService) GetByID(ctx context.Context, chamberID, id string) (*model.Document, error) {
	doc, err := s.repo.FindByID(ctx, id, chamberID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrDocumentNotFound
	}
	return doc, err
}

func (s *documentService) List(ctx context.Context, chamberID string, f model.DocumentFilter) ([]*model.Document, int, error) {
	return s.repo.List(ctx, chamberID, f)
}

func (s *documentService) Download(ctx context.Context, chamberID, id string) (*model.Document, io.ReadCloser, error) {
	doc, err := s.GetByID(ctx, chamberID, id)
	if err != nil {
		return nil, nil, err
	}
	if doc.FilePath == nil {
		return nil, nil, fmt.Errorf("document has no stored file")
	}
	rc, err := s.store.Open(*doc.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("open file: %w", err)
	}
	return doc, rc, nil
}

func (s *documentService) GeneratePDF(ctx context.Context, chamberID, id string) (*model.Document, io.Reader, error) {
	doc, err := s.GetByID(ctx, chamberID, id)
	if err != nil {
		return nil, nil, err
	}

	content := doc.Content
	if content == "" && doc.FilePath != nil {
		rc, err := s.store.Open(*doc.FilePath)
		if err != nil {
			return nil, nil, err
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return nil, nil, err
		}
		content = string(data)
	}

	pdfReader, err := s.pdfGen.Generate(content)
	if err != nil {
		return nil, nil, fmt.Errorf("pdf: %w", err)
	}
	return doc, pdfReader, nil
}

func (s *documentService) Delete(ctx context.Context, chamberID, id string) error {
	doc, err := s.repo.FindByID(ctx, id, chamberID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrDocumentNotFound
	}
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id, chamberID); err != nil {
		return err
	}
	if doc.FilePath != nil {
		_ = s.store.Delete(*doc.FilePath)
	}
	return nil
}
