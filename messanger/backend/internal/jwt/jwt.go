package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type UserClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret           string
	expirationHours  int
	checkerJWTSecret string
}

func NewManager(secret string, expirationHours int, checkerJWTSecret string) *Manager {
	return &Manager{
		secret:           secret,
		expirationHours:  expirationHours,
		checkerJWTSecret: checkerJWTSecret,
	}
}

// GenerateToken creates a JWT token for a user
func (m *Manager) GenerateToken(userID uuid.UUID, username string) (string, error) {
	claims := UserClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(m.expirationHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "messenger-service",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secret))
}

// ValidateToken validates a user JWT token
func (m *Manager) ValidateToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// CheckerJWTPayload represents the payload from checker service
type CheckerJWTPayload struct {
	MessageID   string      `json:"message_id"`
	CheckerID   string      `json:"checker_id"`
	SenderID    string      `json:"sender_id"`
	RecipientID string      `json:"recipient_id"`
	Content     interface{} `json:"content"`
	Comment     string      `json:"comment"`
	jwt.RegisteredClaims
}

// ValidateCheckerJWT validates JWT from checker service
func (m *Manager) ValidateCheckerJWT(tokenString string) (*CheckerJWTPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CheckerJWTPayload{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.checkerJWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse checker JWT: %w", err)
	}

	if claims, ok := token.Claims.(*CheckerJWTPayload); ok && token.Valid {
		// Verify issuer
		if claims.Issuer != "checker-service" {
			return nil, fmt.Errorf("invalid issuer: expected checker-service, got %s", claims.Issuer)
		}

		// Check expiration
		if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
			return nil, fmt.Errorf("checker JWT expired")
		}

		return claims, nil
	}

	return nil, fmt.Errorf("invalid checker JWT")
}
