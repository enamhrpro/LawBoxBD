package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role"`
	ChamberID string `json:"chamber_id"`
	jwt.RegisteredClaims
}

type Service interface {
	GenerateToken(userID, role, chamberID string) (string, error)
	ValidateToken(tokenStr string) (*Claims, error)
}

type jwtService struct {
	secret     string
	expiration time.Duration
}

func NewService(secret string, expHours int) Service {
	return &jwtService{
		secret:     secret,
		expiration: time.Duration(expHours) * time.Hour,
	}
}

func (s *jwtService) GenerateToken(userID, role, chamberID string) (string, error) {
	claims := &Claims{
		UserID:    userID,
		Role:      role,
		ChamberID: chamberID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

func (s *jwtService) ValidateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
