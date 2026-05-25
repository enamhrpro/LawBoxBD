package jwt

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

// Claims mirrors what the auth-service issues.
// ChamberID is "" for masteradmin tokens.
type Claims struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role"`
	ChamberID string `json:"chamber_id"`
	jwt.RegisteredClaims
}

type Service interface {
	ValidateToken(tokenStr string) (*Claims, error)
}

type jwtService struct {
	secret string
}

func NewService(secret string) Service {
	return &jwtService{secret: secret}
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
