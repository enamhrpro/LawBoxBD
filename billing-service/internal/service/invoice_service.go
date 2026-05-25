package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"billing-service/internal/db"
	"billing-service/internal/model"
	"billing-service/internal/payment"
	"billing-service/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrInvoiceNotFound      = errors.New("invoice not found")
	ErrInvoiceCancelled     = errors.New("invoice is cancelled")
	ErrAlreadyPaid          = errors.New("invoice is already fully paid")
	ErrPaymentExceedsBalance = errors.New("payment amount exceeds outstanding balance")
)

type InvoiceRepoFactory func(db.Querier) repository.InvoiceRepository
type PaymentRepoFactory func(db.Querier) repository.PaymentRepository

type InvoiceService interface {
	Create(ctx context.Context, chamberID, createdBy string, req *model.CreateInvoiceRequest) (*model.Invoice, error)
	GetByID(ctx context.Context, id, chamberID string) (*model.InvoiceDetail, error)
	List(ctx context.Context, f *model.InvoiceFilter) ([]*model.Invoice, int, error)
	Stats(ctx context.Context, chamberID string) (*model.InvoiceStats, error)
	Update(ctx context.Context, id, chamberID string, req *model.UpdateInvoiceRequest) (*model.Invoice, error)
	RecordPayment(ctx context.Context, invoiceID, chamberID, recordedBy string, req *model.RecordPaymentRequest) (*model.Payment, error)
	Delete(ctx context.Context, id, chamberID string) error
}

type invoiceService struct {
	db             *sql.DB
	newInvoiceRepo InvoiceRepoFactory
	newPaymentRepo PaymentRepoFactory
	providers      *payment.Registry
}

func NewInvoiceService(
	database *sql.DB,
	nir InvoiceRepoFactory,
	npr PaymentRepoFactory,
	providers *payment.Registry,
) InvoiceService {
	return &invoiceService{
		db:             database,
		newInvoiceRepo: nir,
		newPaymentRepo: npr,
		providers:      providers,
	}
}

func (s *invoiceService) Create(ctx context.Context, chamberID, createdBy string, req *model.CreateInvoiceRequest) (*model.Invoice, error) {
	invoiceRepo := s.newInvoiceRepo(s.db)

	number, err := invoiceRepo.NextInvoiceNumber(ctx, time.Now().Year())
	if err != nil {
		return nil, err
	}

	itemsJSON := json.RawMessage("[]")
	if len(req.Items) > 0 {
		b, err := json.Marshal(req.Items)
		if err != nil {
			return nil, err
		}
		itemsJSON = b
	}

	now := time.Now().UTC()
	inv := &model.Invoice{
		ID:            uuid.New().String(),
		InvoiceNumber: number,
		CaseID:        req.CaseID,
		ClientID:      req.ClientID,
		ChamberID:     chamberID,
		Amount:        round(req.Amount),
		Paid:          0,
		Balance:       round(req.Amount),
		Status:        model.InvoiceStatusUnpaid,
		Currency:      model.DefaultCurrency,
		DueDate:       req.DueDate,
		Description:   req.Description,
		Items:         itemsJSON,
		Notes:         req.Notes,
		CreatedBy:     createdBy,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := invoiceRepo.Create(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *invoiceService) GetByID(ctx context.Context, id, chamberID string) (*model.InvoiceDetail, error) {
	invoiceRepo := s.newInvoiceRepo(s.db)
	paymentRepo := s.newPaymentRepo(s.db)

	inv, err := invoiceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if inv == nil || (chamberID != "" && inv.ChamberID != chamberID) {
		return nil, ErrInvoiceNotFound
	}

	payments, err := paymentRepo.ListByInvoice(ctx, id)
	if err != nil {
		return nil, err
	}
	if payments == nil {
		payments = []*model.Payment{}
	}

	return &model.InvoiceDetail{Invoice: inv, Payments: payments}, nil
}

func (s *invoiceService) List(ctx context.Context, f *model.InvoiceFilter) ([]*model.Invoice, int, error) {
	f.Normalize()
	invs, total, err := s.newInvoiceRepo(s.db).List(ctx, f)
	if invs == nil {
		invs = []*model.Invoice{}
	}
	return invs, total, err
}

func (s *invoiceService) Stats(ctx context.Context, chamberID string) (*model.InvoiceStats, error) {
	return s.newInvoiceRepo(s.db).Stats(ctx, chamberID)
}

func (s *invoiceService) Update(ctx context.Context, id, chamberID string, req *model.UpdateInvoiceRequest) (*model.Invoice, error) {
	invoiceRepo := s.newInvoiceRepo(s.db)

	inv, err := invoiceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if inv == nil || inv.ChamberID != chamberID {
		return nil, ErrInvoiceNotFound
	}

	if req.DueDate != nil {
		inv.DueDate = req.DueDate
	}
	if req.Description != "" {
		inv.Description = req.Description
	}
	if req.Notes != "" {
		inv.Notes = req.Notes
	}
	if req.Status != "" {
		inv.Status = req.Status
	}

	if err := invoiceRepo.Update(ctx, inv); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}
	return inv, nil
}

// RecordPayment atomically creates a Payment record and updates the Invoice
// paid amount + status in a single transaction.
func (s *invoiceService) RecordPayment(
	ctx context.Context,
	invoiceID, chamberID, recordedBy string,
	req *model.RecordPaymentRequest,
) (*model.Payment, error) {
	var result *model.Payment

	err := s.withTx(ctx, func(tx *sql.Tx) error {
		invoiceRepo := s.newInvoiceRepo(tx)
		paymentRepo := s.newPaymentRepo(tx)

		inv, err := invoiceRepo.FindByID(ctx, invoiceID)
		if err != nil {
			return err
		}
		if inv == nil || inv.ChamberID != chamberID {
			return ErrInvoiceNotFound
		}
		if inv.Status == model.InvoiceStatusCancelled {
			return ErrInvoiceCancelled
		}
		if inv.Status == model.InvoiceStatusPaid {
			return ErrAlreadyPaid
		}

		remaining := round(inv.Amount - inv.Paid)
		payAmount := round(req.Amount)
		if payAmount > remaining+0.001 {
			return ErrPaymentExceedsBalance
		}

		// Call payment provider for intent tracking
		provider := s.providers.ForMethod(string(req.Method))
		intent, err := provider.CreateIntent(ctx, &payment.IntentRequest{
			Amount:      payAmount,
			Currency:    model.DefaultCurrency,
			Description: inv.Description,
			InvoiceID:   invoiceID,
			Metadata: map[string]string{
				"chamber_id": chamberID,
				"reference":  req.Reference,
			},
		})
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		paidAt := now
		if req.PaidAt != nil {
			paidAt = *req.PaidAt
		}

		p := &model.Payment{
			ID:         uuid.New().String(),
			InvoiceID:  invoiceID,
			ChamberID:  chamberID,
			Amount:     payAmount,
			Method:     req.Method,
			Reference:  req.Reference,
			IntentID:   intent.IntentID,
			Status:     model.PaymentStatusCompleted,
			Notes:      req.Notes,
			PaidAt:     paidAt,
			RecordedBy: recordedBy,
			CreatedAt:  now,
		}

		if err := paymentRepo.Create(ctx, p); err != nil {
			return err
		}

		// Recompute invoice totals
		newPaid := round(inv.Paid + payAmount)
		newStatus := computeStatus(newPaid, inv.Amount)
		var newPaidDate *time.Time
		if newStatus == model.InvoiceStatusPaid {
			t := paidAt
			newPaidDate = &t
		}

		if err := invoiceRepo.UpdatePayment(ctx, invoiceID, newPaid, newStatus, newPaidDate); err != nil {
			return err
		}

		result = p
		return nil
	})

	return result, err
}

func (s *invoiceService) Delete(ctx context.Context, id, chamberID string) error {
	invoiceRepo := s.newInvoiceRepo(s.db)

	inv, err := invoiceRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if inv == nil || inv.ChamberID != chamberID {
		return ErrInvoiceNotFound
	}

	if err := invoiceRepo.Delete(ctx, id); errors.Is(err, sql.ErrNoRows) {
		return ErrInvoiceNotFound
	} else {
		return err
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func computeStatus(paid, amount float64) model.InvoiceStatus {
	switch {
	case paid <= 0:
		return model.InvoiceStatusUnpaid
	case paid >= amount-0.001:
		return model.InvoiceStatusPaid
	default:
		return model.InvoiceStatusPartial
	}
}

func round(v float64) float64 { return math.Round(v*100) / 100 }

func (s *invoiceService) withTx(ctx context.Context, fn func(*sql.Tx) error) error {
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
