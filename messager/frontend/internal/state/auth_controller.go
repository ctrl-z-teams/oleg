package state

import (
	"context"
	"strings"
	"sync"

	"messager/frontend/internal/domain"
	"messager/frontend/internal/services"
)

type AuthState struct {
	Session         *domain.Session
	ValidationError string
}

type AuthController struct {
	mu     sync.RWMutex
	svc    services.AuthService
	state  AuthState
	onSync func(AuthState)
}

func NewAuthController(svc services.AuthService) *AuthController {
	return &AuthController{svc: svc}
}

func (c *AuthController) SetOnChange(fn func(AuthState)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onSync = fn
}

func (c *AuthController) Snapshot() AuthState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *AuthController) SignIn(ctx context.Context, username, password string) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if username == "" || password == "" {
		c.mu.Lock()
		c.state.ValidationError = "Please fill in username and password"
		c.mu.Unlock()
		c.emit()
		return
	}

	if err := c.svc.SignIn(ctx, username, password); err != nil {
		c.mu.Lock()
		c.state.ValidationError = err.Error()
		c.mu.Unlock()
		c.emit()
		return
	}

	c.mu.Lock()
	c.state.Session = &domain.Session{Username: username}
	c.state.ValidationError = ""
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) SignOut(ctx context.Context) {
	_ = c.svc.SignOut(ctx)
	c.mu.Lock()
	c.state.Session = nil
	c.state.ValidationError = ""
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) emit() {
	c.mu.RLock()
	fn := c.onSync
	snapshot := c.state
	c.mu.RUnlock()
	if fn != nil {
		fn(snapshot)
	}
}
