package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"case-service/internal/db"
	"case-service/internal/model"
	"case-service/internal/repository"

	"github.com/google/uuid"
)

var ErrHearingNotFound = errors.New("hearing not found")

// RepoFactory lets the service create repositories bound to either *sql.DB
// or *sql.Tx, enabling transaction support without duplicating interfaces.
type CaseRepoFactory    func(db.Querier) repository.CaseRepository
type HearingRepoFactory func(db.Querier) repository.HearingRepository

type HearingService interface {
	Schedule(ctx context.Context, caseID, chamberID, createdBy string, req *model.CreateHearingRequest) (*model.Hearing, error)
	List(ctx context.Context, f *model.HearingFilter) ([]*model.Hearing, int, error)
	Update(ctx context.Context, id, chamberID string, req *model.UpdateHearingRequest) (*model.Hearing, error)
	Delete(ctx context.Context, id, chamberID string) error
}

type hearingService struct {
	db             *sql.DB
	newCaseRepo    CaseRepoFactory
	newHearingRepo HearingRepoFactory
}

func NewHearingService(database *sql.DB, ncr CaseRepoFactory, nhr HearingRepoFactory) HearingService {
	return &hearingService{db: database, newCaseRepo: ncr, newHearingRepo: nhr}
}

// Schedule creates a hearing inside a transaction and keeps
// cases.next_hearing_date in sync with the earliest upcoming hearing.
func (s *hearingService) Schedule(ctx context.Context, caseID, chamberID, createdBy string, req *model.CreateHearingRequest) (*model.Hearing, error) {
	var result *model.Hearing

	err := s.withTx(ctx, func(tx *sql.Tx) error {
		caseRepo := s.newCaseRepo(tx)
		hearingRepo := s.newHearingRepo(tx)

		c, err := caseRepo.FindByID(ctx, caseID)
		if err != nil {
			return err
		}
		if c == nil || c.ChamberID != chamberID {
			return ErrCaseNotFound
		}

		now := time.Now().UTC()
		h := &model.Hearing{
			ID:          uuid.New().String(),
			CaseID:      caseID,
			ChamberID:   chamberID,
			Title:       req.Title,
			ScheduledAt: req.ScheduledAt,
			Court:       req.Court,
			Room:        req.Room,
			Type:        req.Type,
			Purpose:     req.Purpose,
			Status:      model.HearingStatusScheduled,
			Notes:       req.Notes,
			CreatedBy:   createdBy,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		if err := hearingRepo.Create(ctx, h); err != nil {
			return err
		}

		if err := s.syncNextHearing(ctx, caseID, caseRepo, hearingRepo); err != nil {
			return err
		}

		result = h
		return nil
	})

	return result, err
}

func (s *hearingService) List(ctx context.Context, f *model.HearingFilter) ([]*model.Hearing, int, error) {
	f.Normalize()
	hearings, total, err := s.newHearingRepo(s.db).List(ctx, f)
	if hearings == nil {
		hearings = []*model.Hearing{}
	}
	return hearings, total, err
}

func (s *hearingService) Update(ctx context.Context, id, chamberID string, req *model.UpdateHearingRequest) (*model.Hearing, error) {
	hearingRepo := s.newHearingRepo(s.db)

	h, err := hearingRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if h == nil || h.ChamberID != chamberID {
		return nil, ErrHearingNotFound
	}

	if req.Title != "" {
		h.Title = req.Title
	}
	if req.ScheduledAt != nil {
		h.ScheduledAt = *req.ScheduledAt
	}
	if req.Court != "" {
		h.Court = req.Court
	}
	if req.Room != "" {
		h.Room = req.Room
	}
	if req.Type != "" {
		h.Type = req.Type
	}
	if req.Purpose != "" {
		h.Purpose = req.Purpose
	}
	if req.Status != "" {
		h.Status = req.Status
	}
	if req.Notes != "" {
		h.Notes = req.Notes
	}

	if err := hearingRepo.Update(ctx, h); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrHearingNotFound
		}
		return nil, err
	}

	// Resync case.next_hearing_date when schedule or status changes
	if req.Status != "" || req.ScheduledAt != nil {
		caseRepo := s.newCaseRepo(s.db)
		_ = s.syncNextHearing(ctx, h.CaseID, caseRepo, hearingRepo)
	}

	return h, nil
}

func (s *hearingService) Delete(ctx context.Context, id, chamberID string) error {
	hearingRepo := s.newHearingRepo(s.db)

	h, err := hearingRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if h == nil || h.ChamberID != chamberID {
		return ErrHearingNotFound
	}

	if err := hearingRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrHearingNotFound
		}
		return err
	}

	caseRepo := s.newCaseRepo(s.db)
	_ = s.syncNextHearing(ctx, h.CaseID, caseRepo, hearingRepo)

	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

// syncNextHearing updates cases.next_hearing_date to the earliest upcoming
// scheduled hearing, or NULL if none exist.
func (s *hearingService) syncNextHearing(
	ctx context.Context,
	caseID string,
	caseRepo repository.CaseRepository,
	hearingRepo repository.HearingRepository,
) error {
	earliest, err := hearingRepo.FindEarliestUpcoming(ctx, caseID)
	if err != nil {
		return err
	}
	var nextDate *time.Time
	if earliest != nil {
		nextDate = &earliest.ScheduledAt
	}
	return caseRepo.UpdateNextHearing(ctx, caseID, nextDate)
}

func (s *hearingService) withTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
