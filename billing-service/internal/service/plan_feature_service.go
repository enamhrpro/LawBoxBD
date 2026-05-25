package service

import (
	"context"

	"billing-service/internal/model"
	"billing-service/internal/repository"
)

type PlanFeatureService interface {
	GetAll(ctx context.Context) ([]*model.PlanFeature, error)
	GetByPlan(ctx context.Context, plan string) (*model.PlanFeature, error)
	Update(ctx context.Context, plan string, req *model.UpdatePlanFeatureRequest) (*model.PlanFeature, error)
}

type planFeatureService struct {
	repo repository.PlanFeatureRepository
}

func NewPlanFeatureService(repo repository.PlanFeatureRepository) PlanFeatureService {
	return &planFeatureService{repo: repo}
}

func (s *planFeatureService) GetAll(ctx context.Context) ([]*model.PlanFeature, error) {
	return s.repo.FindAll(ctx)
}

func (s *planFeatureService) GetByPlan(ctx context.Context, plan string) (*model.PlanFeature, error) {
	return s.repo.FindByPlan(ctx, plan)
}

func (s *planFeatureService) Update(ctx context.Context, plan string, req *model.UpdatePlanFeatureRequest) (*model.PlanFeature, error) {
	return s.repo.Update(ctx, plan, req)
}
