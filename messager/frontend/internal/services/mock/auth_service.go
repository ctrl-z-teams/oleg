package mock

import (
	"context"
	"errors"
	"strings"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (a *AuthService) SignIn(_ context.Context, username, password string) error {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return errors.New("username and password are required")
	}
	return nil
}

func (a *AuthService) SignOut(context.Context) error {
	return nil
}
