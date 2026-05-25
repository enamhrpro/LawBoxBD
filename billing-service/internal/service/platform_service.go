package service

import (
	"context"

	"billing-service/internal/model"
	"billing-service/internal/repository"
)

type PlatformService interface {
	Create(ctx context.Context, req *model.CreatePlatformEntryRequest, userID string) (*model.PlatformEntry, error)
	Get(ctx context.Context, id string) (*model.PlatformEntry, error)
	List(ctx context.Context, f *model.PlatformEntryFilter) ([]*model.PlatformEntry, int, error)
	Update(ctx context.Context, id string, req *model.UpdatePlatformEntryRequest) (*model.PlatformEntry, error)
	Delete(ctx context.Context, id string) error
	Summary(ctx context.Context, dateFrom, dateTo string) (*model.PlatformSummary, error)
	Statement(ctx context.Context, dateFrom, dateTo, groupBy string) ([]*model.StatementLine, error)
}

type platformService struct {
	repo repository.PlatformEntryRepository
}

func NewPlatformService(repo repository.PlatformEntryRepository) PlatformService {
	return &platformService{repo: repo}
}

func (s *platformService) Create(ctx context.Context, req *model.CreatePlatformEntryRequest, userID string) (*model.PlatformEntry, error) {
	return s.repo.Create(ctx, req, userID)
}

func (s *platformService) Get(ctx context.Context, id string) (*model.PlatformEntry, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *platformService) List(ctx context.Context, f *model.PlatformEntryFilter) ([]*model.PlatformEntry, int, error) {
	return s.repo.List(ctx, f)
}

func (s *platformService) Update(ctx context.Context, id string, req *model.UpdatePlatformEntryRequest) (*model.PlatformEntry, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *platformService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *platformService) Summary(ctx context.Context, dateFrom, dateTo string) (*model.PlatformSummary, error) {
	return s.repo.Summary(ctx, dateFrom, dateTo)
}

func (s *platformService) Statement(ctx context.Context, dateFrom, dateTo, groupBy string) ([]*model.StatementLine, error) {
	return s.repo.Statement(ctx, dateFrom, dateTo, groupBy)
}
