package mock

import (
	"context"
	"errors"
	"strings"
	"sync"
)

type authUser struct {
	displayName string
	email       string
	password    string
}

type AuthService struct {
	mu    sync.RWMutex
	users map[string]authUser
}

func NewAuthService() *AuthService {
	service := &AuthService{users: make(map[string]authUser)}
	service.users["demo@messenger.local"] = authUser{displayName: "Demo User", email: "demo@messenger.local", password: "demo123"}
	return service
}

func (a *AuthService) SignIn(_ context.Context, usernameOrEmail, password string) error {
	usernameOrEmail = strings.TrimSpace(strings.ToLower(usernameOrEmail))
	password = strings.TrimSpace(password)
	if usernameOrEmail == "" || password == "" {
		return errors.New("username/email and password are required")
	}

	a.mu.RLock()
	user, ok := a.users[usernameOrEmail]
	a.mu.RUnlock()
	if !ok || user.password != password {
		return errors.New("invalid credentials")
	}
	return nil
}

func (a *AuthService) Register(_ context.Context, displayName, email, password string) error {
	displayName = strings.TrimSpace(displayName)
	email = strings.TrimSpace(strings.ToLower(email))
	password = strings.TrimSpace(password)

	if displayName == "" || email == "" || password == "" {
		return errors.New("all fields are required")
	}
	if !strings.Contains(email, "@") {
		return errors.New("email format is invalid")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.users[email]; exists {
		return errors.New("user with this email already exists")
	}
	a.users[email] = authUser{displayName: displayName, email: email, password: password}
	return nil
}

func (a *AuthService) SignOut(context.Context) error {
	return nil
}
