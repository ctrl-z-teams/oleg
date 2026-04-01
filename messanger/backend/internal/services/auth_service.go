package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/jwt"
	"github.com/zevsus/messenger/internal/models"
	"github.com/zevsus/messenger/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userStore  *store.UserStore
	jwtManager *jwt.Manager
}

func NewAuthService(userStore *store.UserStore, jwtManager *jwt.Manager) *AuthService {
	return &AuthService{
		userStore:  userStore,
		jwtManager: jwtManager,
	}
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (*models.User, string, error) {
	// Check if user already exists
	existingUser, _ := s.userStore.GetByUsername(ctx, username)
	if existingUser != nil {
		return nil, "", models.ErrUserAlreadyExists
	}

	existingUser, _ = s.userStore.GetByEmail(ctx, email)
	if existingUser != nil {
		return nil, "", models.ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	// Create user
	now := time.Now()
	user := &models.User{
		ID:           uuid.New(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userStore.Create(ctx, user); err != nil {
		return nil, "", err
	}

	// Generate token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*models.User, string, error) {
	// Get user
	user, err := s.userStore.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", models.ErrInvalidCredentials
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", models.ErrInvalidCredentials
	}

	// Generate token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
