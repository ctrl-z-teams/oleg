package usecase

import (
	"context"
	"fmt"

	"github.com/zevsus/messenger/internal/domain"
	"github.com/zevsus/messenger/internal/infrastructure/jwt"
	"github.com/zevsus/messenger/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	userRepo   repository.UserRepository
	jwtManager *jwt.Manager
}

func NewAuthUseCase(userRepo repository.UserRepository, jwtManager *jwt.Manager) *AuthUseCase {
	return &AuthUseCase{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (uc *AuthUseCase) Register(ctx context.Context, username, email, password string) (*domain.User, string, error) {
	// Check if user already exists
	existingUser, _ := uc.userRepo.GetByUsername(ctx, username)
	if existingUser != nil {
		return nil, "", fmt.Errorf("username already exists")
	}

	existingUser, _ = uc.userRepo.GetByEmail(ctx, email)
	if existingUser != nil {
		return nil, "", fmt.Errorf("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := domain.NewUser(username, email, string(hashedPassword))
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	// Generate token
	token, err := uc.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, username, password string) (*domain.User, string, error) {
	// Get user
	user, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	// Generate token
	token, err := uc.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}
