package services

import "context"

type AuthService interface {
	SignIn(ctx context.Context, usernameOrEmail, password string) error
	Register(ctx context.Context, displayName, email, password string) error
	SignOut(ctx context.Context) error
}
