package service

import (
	"context"
	"errors"
	"time"

	"auth-service/internal/model"
	"auth-service/internal/repository"
	jwtpkg "auth-service/pkg/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService interface {
	Register(ctx context.Context, req *model.RegisterRequest) (*model.AuthResponse, error)
	Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error)
	GetProfile(ctx context.Context, userID string) (*model.User, error)
	SetUserChamber(ctx context.Context, userID, chamberID string) error
}

type authService struct {
	userRepo repository.UserRepository
	jwtSvc   jwtpkg.Service
}

func NewAuthService(userRepo repository.UserRepository, jwtSvc jwtpkg.Service) AuthService {
	return &authService{
		userRepo: userRepo,
		jwtSvc:   jwtSvc,
	}
}

func (s *authService) Register(ctx context.Context, req *model.RegisterRequest) (*model.AuthResponse, error) {
	existing, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	id := req.ID
	if id == "" {
		id = uuid.New().String()
	}

	user := &model.User{
		ID:        id,
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashed),
		Role:      role,
		ChamberID: req.ChamberID,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := s.jwtSvc.GenerateToken(user.ID, user.Role, user.ChamberID)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: user}, nil
}

func (s *authService) Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwtSvc.GenerateToken(user.ID, user.Role, user.ChamberID)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: user}, nil
}

func (s *authService) GetProfile(ctx context.Context, userID string) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *authService) SetUserChamber(ctx context.Context, userID, chamberID string) error {
	return s.userRepo.UpdateChamberID(ctx, userID, chamberID)
}
