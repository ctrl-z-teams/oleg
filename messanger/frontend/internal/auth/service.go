package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"messager/frontend/internal/domain"
	"messager/frontend/internal/repository"
)

type Service interface {
	Login(ctx context.Context, username, password string, rememberMe bool) (domain.Session, error)
	Register(ctx context.Context, username, password, displayName string) (domain.Session, error)
	Logout(ctx context.Context) error
	RefreshSession(ctx context.Context) (domain.Session, error)
}

type MockAuthService struct{ storage repository.Storage }

func NewMockAuthService(storage repository.Storage) *MockAuthService {
	return &MockAuthService{storage: storage}
}

func (s *MockAuthService) Login(ctx context.Context, username, password string, rememberMe bool) (domain.Session, error) {
	if username == "" || password == "" {
		return domain.Session{}, errors.New("username and password are required")
	}
	session := domain.Session{User: domain.User{ID: "me", Username: username, DisplayName: username, Status: "online"}, AccessToken: fmt.Sprintf("access-%d", time.Now().UnixNano()), RefreshToken: fmt.Sprintf("refresh-%d", time.Now().UnixNano()), ExpiresAt: time.Now().Add(4 * time.Hour), RememberMe: rememberMe}
	if rememberMe {
		_ = s.storage.SaveSession(ctx, session)
	}
	return session, nil
}

func (s *MockAuthService) Register(ctx context.Context, username, password, displayName string) (domain.Session, error) {
	if displayName == "" {
		displayName = username
	}
	return s.Login(ctx, username, password, true)
}

func (s *MockAuthService) Logout(ctx context.Context) error { return s.storage.ClearSession(ctx) }

func (s *MockAuthService) RefreshSession(ctx context.Context) (domain.Session, error) {
	session, err := s.storage.LoadSession(ctx)
	if err != nil {
		return domain.Session{}, err
	}
	session.AccessToken = fmt.Sprintf("access-%d", time.Now().UnixNano())
	session.ExpiresAt = time.Now().Add(4 * time.Hour)
	_ = s.storage.SaveSession(ctx, session)
	return session, nil
}
