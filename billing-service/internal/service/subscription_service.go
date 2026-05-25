package service

import (
	"context"
	"errors"
	"time"

	"billing-service/internal/model"
	"billing-service/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrAlreadyCancelled     = errors.New("subscription is already cancelled")
	ErrActivePlanExists     = errors.New("chamber already has an active subscription")
)

type SubscriptionService interface {
	Create(ctx context.Context, createdBy string, req *model.CreateSubscriptionRequest) (*model.Subscription, error)
	CreateTrial(ctx context.Context, chamberID string, days int) (*model.Subscription, error)
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	GetByChamber(ctx context.Context, chamberID string) (*model.Subscription, error)
	List(ctx context.Context, f *model.SubscriptionFilter) ([]*model.Subscription, int, error)
	Renew(ctx context.Context, id, chamberID, recordedBy string, req *model.RenewSubscriptionRequest) (*model.SubscriptionPayment, error)
	Cancel(ctx context.Context, id, chamberID string) error
}

type subscriptionService struct {
	subRepo     repository.SubscriptionRepository
	subPayRepo  repository.SubPaymentRepository
}

func NewSubscriptionService(sr repository.SubscriptionRepository, spr repository.SubPaymentRepository) SubscriptionService {
	return &subscriptionService{subRepo: sr, subPayRepo: spr}
}

func (s *subscriptionService) Create(ctx context.Context, createdBy string, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	// Prevent duplicate active subscriptions per chamber
	existing, err := s.subRepo.FindActiveByChamber(ctx, req.ChamberID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrActivePlanExists
	}

	prices, ok := model.PlanPrices[req.Plan]
	if !ok {
		return nil, errors.New("unknown plan")
	}

	now := time.Now().UTC()
	var amount float64
	var expiresAt time.Time

	if req.BillingCycle == model.CycleYearly {
		amount = prices.Yearly
		expiresAt = now.AddDate(1, 0, 0)
	} else {
		amount = prices.Monthly
		expiresAt = now.AddDate(0, 1, 0)
	}

	sub := &model.Subscription{
		ID:           uuid.New().String(),
		ChamberID:    req.ChamberID,
		Plan:         req.Plan,
		Status:       model.SubStatusActive,
		Amount:       amount,
		Currency:     model.DefaultCurrency,
		BillingCycle: req.BillingCycle,
		StartedAt:    now,
		ExpiresAt:    expiresAt,
		AutoRenew:    req.AutoRenew,
		CreatedBy:    createdBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.subRepo.Create(ctx, sub); err != nil {
		return nil, err
	}

	// Record the initial payment
	months := 1
	if req.BillingCycle == model.CycleYearly {
		months = 12
	}
	sp := &model.SubscriptionPayment{
		ID:             uuid.New().String(),
		SubscriptionID: sub.ID,
		ChamberID:      req.ChamberID,
		Amount:         amount,
		Plan:           req.Plan,
		Months:         months,
		Method:         req.Method,
		Reference:      req.Reference,
		ValidFrom:      now,
		ValidUntil:     expiresAt,
		RecordedBy:     createdBy,
		CreatedAt:      now,
	}
	_ = s.subPayRepo.Create(ctx, sp) // non-fatal: subscription already committed

	return sub, nil
}

func (s *subscriptionService) CreateTrial(ctx context.Context, chamberID string, days int) (*model.Subscription, error) {
	existing, err := s.subRepo.FindActiveByChamber(ctx, chamberID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil // idempotent — return existing active sub
	}

	if days <= 0 {
		days = 30
	}

	now := time.Now().UTC()
	sub := &model.Subscription{
		ID:           uuid.New().String(),
		ChamberID:    chamberID,
		Plan:         model.PlanStarter,
		Status:       model.SubStatusActive,
		Amount:       0,
		Currency:     model.DefaultCurrency,
		BillingCycle: model.CycleMonthly,
		StartedAt:    now,
		ExpiresAt:    now.AddDate(0, 0, days),
		AutoRenew:    false,
		CreatedBy:    "system",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.subRepo.Create(ctx, sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	sub, err := s.subRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, ErrSubscriptionNotFound
	}
	return sub, nil
}

func (s *subscriptionService) GetByChamber(ctx context.Context, chamberID string) (*model.Subscription, error) {
	sub, err := s.subRepo.FindActiveByChamber(ctx, chamberID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, ErrSubscriptionNotFound
	}
	return sub, nil
}

func (s *subscriptionService) List(ctx context.Context, f *model.SubscriptionFilter) ([]*model.Subscription, int, error) {
	f.Normalize()
	subs, total, err := s.subRepo.List(ctx, f)
	if subs == nil {
		subs = []*model.Subscription{}
	}
	return subs, total, err
}

func (s *subscriptionService) Renew(ctx context.Context, id, chamberID, recordedBy string, req *model.RenewSubscriptionRequest) (*model.SubscriptionPayment, error) {
	sub, err := s.subRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if sub == nil || sub.ChamberID != chamberID {
		return nil, ErrSubscriptionNotFound
	}
	if sub.Status == model.SubStatusCancelled {
		return nil, ErrAlreadyCancelled
	}

	prices := model.PlanPrices[sub.Plan]
	unitPrice := prices.Monthly
	if sub.BillingCycle == model.CycleYearly {
		unitPrice = prices.Yearly / 12
	}
	amount := round(unitPrice * float64(req.Months))

	// Extend from current expiry (or now if already expired)
	base := sub.ExpiresAt
	if base.Before(time.Now().UTC()) {
		base = time.Now().UTC()
	}
	newExpiry := base.AddDate(0, req.Months, 0)

	if err := s.subRepo.Renew(ctx, id, newExpiry); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	sp := &model.SubscriptionPayment{
		ID:             uuid.New().String(),
		SubscriptionID: id,
		ChamberID:      chamberID,
		Amount:         amount,
		Plan:           sub.Plan,
		Months:         req.Months,
		Method:         req.Method,
		Reference:      req.Reference,
		ValidFrom:      base,
		ValidUntil:     newExpiry,
		RecordedBy:     recordedBy,
		CreatedAt:      now,
	}
	if err := s.subPayRepo.Create(ctx, sp); err != nil {
		return nil, err
	}

	return sp, nil
}

func (s *subscriptionService) Cancel(ctx context.Context, id, chamberID string) error {
	sub, err := s.subRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if sub == nil || sub.ChamberID != chamberID {
		return ErrSubscriptionNotFound
	}
	if sub.Status == model.SubStatusCancelled {
		return ErrAlreadyCancelled
	}
	return s.subRepo.UpdateStatus(ctx, id, model.SubStatusCancelled)
}
