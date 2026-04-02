package services

import (
	"context"
	"frontend-new/internal/grpc"
	"frontend-new/internal/models"
)

type AuthService struct {
	backendClient *grpc.BackendClient
}

func NewAuthService(backendClient *grpc.BackendClient) *AuthService {
	return &AuthService{
		backendClient: backendClient,
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*models.AuthResponse, error) {
	return s.backendClient.Login(ctx, username, password)
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (*models.AuthResponse, error) {
	return s.backendClient.Register(ctx, username, email, password)
}
