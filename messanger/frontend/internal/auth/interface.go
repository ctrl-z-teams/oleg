package auth

import (
	"context"
	"messager/frontend/internal/domain"
)

type Service interface {
	Login(ctx context.Context, username, password string, remember bool) (domain.Session, error)
	Register(ctx context.Context, username, password, displayName string) (domain.Session, error)
	Logout(ctx context.Context) error
	RefreshSession(ctx context.Context) (domain.Session, error)
}
