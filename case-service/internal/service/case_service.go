package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"case-service/internal/model"
	"case-service/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrCaseNotFound = errors.New("case not found")
	ErrForbidden    = errors.New("forbidden")
)

type CaseService interface {
	Create(ctx context.Context, chamberID, createdBy string, req *model.CreateCaseRequest) (*model.Case, error)
	GetByID(ctx context.Context, id, chamberID string) (*model.CaseDetail, error)
	List(ctx context.Context, f *model.CaseFilter) ([]*model.Case, int, error)
	Update(ctx context.Context, id, chamberID string, req *model.UpdateCaseRequest) (*model.Case, error)
	Delete(ctx context.Context, id, chamberID string) error
}

type caseService struct {
	caseRepo    repository.CaseRepository
	hearingRepo repository.HearingRepository
}

func NewCaseService(cr repository.CaseRepository, hr repository.HearingRepository) CaseService {
	return &caseService{caseRepo: cr, hearingRepo: hr}
}

func (s *caseService) Create(ctx context.Context, chamberID, createdBy string, req *model.CreateCaseRequest) (*model.Case, error) {
	caseNumber, err := s.caseRepo.NextCaseNumber(ctx, time.Now().Year())
	if err != nil {
		return nil, err
	}

	priority := req.Priority
	if priority == "" {
		priority = model.PriorityMedium
	}

	now := time.Now().UTC()
	c := &model.Case{
		ID:           uuid.New().String(),
		CaseNumber:   caseNumber,
		Title:        req.Title,
		Type:         req.Type,
		Status:       model.StatusPending,
		Priority:     priority,
		ClientID:     req.ClientID,
		ChamberID:    chamberID,
		LeadLawyerID: req.LeadLawyerID,
		Court:        req.Court,
		Judge:        req.Judge,
		FiledDate:    req.FiledDate,
		Description:  req.Description,
		CreatedBy:    createdBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.caseRepo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *caseService) GetByID(ctx context.Context, id, chamberID string) (*model.CaseDetail, error) {
	c, err := s.caseRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// chamberID == "" means masteradmin — bypass tenant check
	if c == nil || (chamberID != "" && c.ChamberID != chamberID) {
		return nil, ErrCaseNotFound
	}

	hearings, err := s.hearingRepo.ListByCaseID(ctx, id)
	if err != nil {
		return nil, err
	}
	if hearings == nil {
		hearings = []*model.Hearing{}
	}

	return &model.CaseDetail{Case: c, Hearings: hearings}, nil
}

func (s *caseService) List(ctx context.Context, f *model.CaseFilter) ([]*model.Case, int, error) {
	f.Normalize()
	cases, total, err := s.caseRepo.List(ctx, f)
	if cases == nil {
		cases = []*model.Case{}
	}
	return cases, total, err
}

func (s *caseService) Update(ctx context.Context, id, chamberID string, req *model.UpdateCaseRequest) (*model.Case, error) {
	c, err := s.caseRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil || c.ChamberID != chamberID {
		return nil, ErrCaseNotFound
	}

	if req.Title != "" {
		c.Title = req.Title
	}
	if req.Type != "" {
		c.Type = req.Type
	}
	if req.Status != "" {
		c.Status = req.Status
	}
	if req.Priority != "" {
		c.Priority = req.Priority
	}
	if req.LeadLawyerID != nil {
		c.LeadLawyerID = req.LeadLawyerID
	}
	if req.Court != "" {
		c.Court = req.Court
	}
	if req.Judge != "" {
		c.Judge = req.Judge
	}
	if req.Description != "" {
		c.Description = req.Description
	}
	if req.NextHearingDate != nil {
		c.NextHearingDate = req.NextHearingDate
	}

	if err := s.caseRepo.Update(ctx, c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCaseNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *caseService) Delete(ctx context.Context, id, chamberID string) error {
	c, err := s.caseRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if c == nil || c.ChamberID != chamberID {
		return ErrCaseNotFound
	}

	if err := s.caseRepo.Delete(ctx, id); errors.Is(err, sql.ErrNoRows) {
		return ErrCaseNotFound
	} else {
		return err
	}
}
