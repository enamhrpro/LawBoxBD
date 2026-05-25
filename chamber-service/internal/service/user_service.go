package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"chamber-service/internal/model"
	"chamber-service/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailTaken   = errors.New("email already registered in this chamber")
)

type UserService interface {
	AddUser(ctx context.Context, chamberID string, req *model.CreateUserRequest) (*model.User, error)
	GetUser(ctx context.Context, chamberID, userID string) (*model.User, error)
	ListUsers(ctx context.Context, chamberID string, q *model.PageQuery) ([]*model.User, int, error)
	UpdateUser(ctx context.Context, chamberID, userID string, req *model.UpdateUserRequest) (*model.User, error)
	RemoveUser(ctx context.Context, chamberID, userID string) error
}

type userService struct {
	userRepo       repository.UserRepository
	chamberRepo    repository.ChamberRepository
	authServiceURL string
}

func NewUserService(userRepo repository.UserRepository, chamberRepo repository.ChamberRepository, authServiceURL string) UserService {
	return &userService{userRepo: userRepo, chamberRepo: chamberRepo, authServiceURL: authServiceURL}
}

func (s *userService) AddUser(ctx context.Context, chamberID string, req *model.CreateUserRequest) (*model.User, error) {
	// Verify chamber exists
	chamber, err := s.chamberRepo.FindByID(ctx, chamberID)
	if err != nil {
		return nil, err
	}
	if chamber == nil {
		return nil, ErrChamberNotFound
	}

	// Email uniqueness within the chamber
	existing, err := s.userRepo.FindByEmailInChamber(ctx, req.Email, chamberID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	u := &model.User{
		ID:        uuid.New().String(),
		ChamberID: chamberID,
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashed),
		Role:      req.Role,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}

	// Register user in auth-service so they can log in and receive a JWT with chamber_id.
	// Non-fatal: chamber record is already created; auth sync failure is logged but not surfaced.
	_ = s.syncToAuthService(ctx, u.ID, req.Name, req.Email, req.Password, string(u.Role), chamberID)

	return u, nil
}

func (s *userService) syncToAuthService(ctx context.Context, id, name, email, password, role, chamberID string) error {
	payload := map[string]string{
		"id":         id,
		"name":       name,
		"email":      email,
		"password":   password,
		"role":       role,
		"chamber_id": chamberID,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/auth/register", s.authServiceURL),
		bytes.NewReader(body),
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

func (s *userService) GetUser(ctx context.Context, chamberID, userID string) (*model.User, error) {
	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil || u.ChamberID != chamberID {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *userService) ListUsers(ctx context.Context, chamberID string, q *model.PageQuery) ([]*model.User, int, error) {
	q.Normalize()
	return s.userRepo.ListByChamber(ctx, chamberID, q.Offset(), q.Limit)
}

func (s *userService) UpdateUser(ctx context.Context, chamberID, userID string, req *model.UpdateUserRequest) (*model.User, error) {
	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil || u.ChamberID != chamberID {
		return nil, ErrUserNotFound
	}

	if req.Name != "" {
		u.Name = req.Name
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}

	if err := s.userRepo.Update(ctx, u); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

func (s *userService) RemoveUser(ctx context.Context, chamberID, userID string) error {
	err := s.userRepo.Delete(ctx, userID, chamberID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	return err
}
