package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"chamber-service/internal/model"
	"chamber-service/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrChamberNotFound = errors.New("chamber not found")
	ErrSlugTaken       = errors.New("chamber slug already taken")
)

type ChamberService interface {
	Create(ctx context.Context, req *model.CreateChamberRequest) (*model.Chamber, error)
	GetByID(ctx context.Context, id string) (*model.Chamber, error)
	List(ctx context.Context, q *model.PageQuery) ([]*model.Chamber, int, error)
	Update(ctx context.Context, id string, req *model.UpdateChamberRequest) (*model.Chamber, error)
	Delete(ctx context.Context, id string) error
	Setup(ctx context.Context, userID, userEmail, userName, userRole string, req *model.SetupChamberRequest) (*model.Chamber, error)
}

type chamberService struct {
	repo              repository.ChamberRepository
	userRepo          repository.UserRepository
	authServiceURL    string
	billingServiceURL string
}

func NewChamberService(repo repository.ChamberRepository, userRepo repository.UserRepository, authServiceURL, billingServiceURL string) ChamberService {
	return &chamberService{repo: repo, userRepo: userRepo, authServiceURL: authServiceURL, billingServiceURL: billingServiceURL}
}

func (s *chamberService) Create(ctx context.Context, req *model.CreateChamberRequest) (*model.Chamber, error) {
	existing, err := s.repo.FindBySlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrSlugTaken
	}

	now := time.Now().UTC()
	c := &model.Chamber{
		ID:         uuid.New().String(),
		Name:       req.Name,
		Slug:       req.Slug,
		Plan:       req.Plan,
		Status:     model.StatusActive,
		AdminEmail: req.AdminEmail,
		Phone:      req.Phone,
		Address:    req.Address,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *chamberService) GetByID(ctx context.Context, id string) (*model.Chamber, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrChamberNotFound
	}
	return c, nil
}

func (s *chamberService) List(ctx context.Context, q *model.PageQuery) ([]*model.Chamber, int, error) {
	q.Normalize()
	return s.repo.List(ctx, q.Offset(), q.Limit)
}

func (s *chamberService) Update(ctx context.Context, id string, req *model.UpdateChamberRequest) (*model.Chamber, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrChamberNotFound
	}

	if req.Name != "" {
		c.Name = req.Name
	}
	if req.Plan != "" {
		c.Plan = req.Plan
	}
	if req.Status != "" {
		c.Status = req.Status
	}
	if req.Phone != "" {
		c.Phone = req.Phone
	}
	if req.Address != "" {
		c.Address = req.Address
	}

	if err := s.repo.Update(ctx, c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrChamberNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *chamberService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrChamberNotFound
	}
	return err
}

// Setup is the self-service onboarding path: a newly-registered admin creates
// their own chamber. It creates the chamber, adds the caller as a member in
// chamber_db, and updates the caller's chamber_id in auth-service so subsequent
// logins carry the correct tenant context in the JWT.
func (s *chamberService) Setup(ctx context.Context, userID, userEmail, userName, userRole string, req *model.SetupChamberRequest) (*model.Chamber, error) {
	slug := uniqueSlug(req.FirmName)

	// Ensure slug is not taken; append random suffix if it is.
	if existing, _ := s.repo.FindBySlug(ctx, slug); existing != nil {
		slug = slug + "-" + uuid.New().String()[:6]
	}

	now := time.Now().UTC()
	c := &model.Chamber{
		ID:         uuid.New().String(),
		Name:       req.FirmName,
		Slug:       slug,
		Plan:       model.PlanStarter,
		Status:     model.StatusActive,
		AdminEmail: userEmail,
		Phone:      req.Phone,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}

	// Create user record in chamber_db so the roster shows the founder.
	u := &model.User{
		ID:        userID,
		ChamberID: c.ID,
		Name:      userName,
		Email:     userEmail,
		Password:  "managed-by-auth-service",
		Role:      model.Role(userRole),
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// Best-effort: ignore if record already exists.
	_ = s.userRepo.Create(ctx, u)

	// Update auth-service so the next JWT has the correct chamber_id.
	_ = s.patchAuthChamber(ctx, userID, c.ID)

	// Provision 30-day free trial in billing-service.
	_ = s.createTrialSubscription(ctx, c.ID)

	return c, nil
}

var nonAlphanumRe = regexp.MustCompile(`[^a-z0-9]+`)

func uniqueSlug(name string) string {
	s := strings.ToLower(name)
	s = nonAlphanumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func (s *chamberService) createTrialSubscription(ctx context.Context, chamberID string) error {
	payload, _ := json.Marshal(map[string]interface{}{"chamber_id": chamberID, "trial_days": 30})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/internal/subscriptions/trial", s.billingServiceURL),
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (s *chamberService) patchAuthChamber(ctx context.Context, userID, chamberID string) error {
	payload, _ := json.Marshal(map[string]string{"chamber_id": chamberID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch,
		fmt.Sprintf("%s/api/v1/auth/users/%s/chamber", s.authServiceURL, userID),
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
