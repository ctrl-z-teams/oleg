package services

import (
	"context"
	"fmt"
	"time"

	"messager/frontend/internal/domain"
	grpcclient "messager/frontend/internal/grpc"
	"messager/frontend/internal/repository"
)

type RealAuthService struct {
	backendClient *grpcclient.BackendClient
	storage       repository.Storage
}

func NewRealAuthService(backendClient *grpcclient.BackendClient, storage repository.Storage) *RealAuthService {
	return &RealAuthService{
		backendClient: backendClient,
		storage:       storage,
	}
}

func (s *RealAuthService) Login(ctx context.Context, username, password string, remember bool) (domain.Session, error) {
	resp, err := s.backendClient.Login(ctx, username, password)
	if err != nil {
		return domain.Session{}, fmt.Errorf("login failed: %w", err)
	}

	if resp.User == nil {
		return domain.Session{}, fmt.Errorf("invalid response: user is nil")
	}

	session := domain.Session{
		User: domain.User{
			ID:          resp.User.Id,
			Username:    resp.User.Username,
			DisplayName: resp.User.DisplayName,
			Email:       resp.User.Email,
			Bio:         resp.User.Bio,
			AvatarURL:   resp.User.AvatarUrl,
			Status:      "online",
		},
		AccessToken:  resp.AccessToken,
		RefreshToken: "",
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		RememberMe:   remember,
	}

	if remember {
		_ = s.storage.SaveSession(ctx, session)
	}

	return session, nil
}

func (s *RealAuthService) Register(ctx context.Context, username, password, displayName string) (domain.Session, error) {
	// Use username as email for now (backend requires email)
	email := username + "@example.com"

	resp, err := s.backendClient.Register(ctx, username, email, password)
	if err != nil {
		return domain.Session{}, fmt.Errorf("register failed: %w", err)
	}

	if resp.User == nil {
		return domain.Session{}, fmt.Errorf("invalid response: user is nil")
	}

	session := domain.Session{
		User: domain.User{
			ID:          resp.User.Id,
			Username:    resp.User.Username,
			DisplayName: resp.User.DisplayName,
			Email:       resp.User.Email,
			Bio:         resp.User.Bio,
			AvatarURL:   resp.User.AvatarUrl,
			Status:      "online",
		},
		AccessToken:  resp.AccessToken,
		RefreshToken: "",
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		RememberMe:   true,
	}

	_ = s.storage.SaveSession(ctx, session)

	return session, nil
}

func (s *RealAuthService) Logout(ctx context.Context) error {
	return s.storage.ClearSession(ctx)
}

func (s *RealAuthService) RefreshSession(ctx context.Context) (domain.Session, error) {
	session, err := s.storage.LoadSession(ctx)
	if err != nil {
		return domain.Session{}, err
	}

	// For now, just return the existing session
	// In a real implementation, we would call backend to refresh the token
	return session, nil
}
