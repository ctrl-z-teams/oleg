package services

import "context"

type AuthService interface {
	SignIn(ctx context.Context, username, password string) error
	SignOut(ctx context.Context) error
}
