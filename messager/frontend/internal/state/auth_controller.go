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
	Mode            domain.AuthMode
	ValidationError string
}

type AuthController struct {
	mu     sync.RWMutex
	svc    services.AuthService
	state  AuthState
	onSync func(AuthState)
}

func NewAuthController(svc services.AuthService) *AuthController {
	return &AuthController{svc: svc, state: AuthState{Mode: domain.AuthModeLogin}}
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

func (c *AuthController) SetMode(mode domain.AuthMode) {
	c.mu.Lock()
	if c.state.Mode == mode {
		c.mu.Unlock()
		return
	}
	c.state.Mode = mode
	c.state.ValidationError = ""
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) SignIn(ctx context.Context, usernameOrEmail, password string) {
	usernameOrEmail = strings.TrimSpace(usernameOrEmail)
	password = strings.TrimSpace(password)

	if usernameOrEmail == "" || password == "" {
		c.setError("Please fill in username/email and password")
		return
	}

	if err := c.svc.SignIn(ctx, usernameOrEmail, password); err != nil {
		c.setError(err.Error())
		return
	}

	c.mu.Lock()
	c.state.Session = &domain.Session{Username: usernameOrEmail}
	c.state.ValidationError = ""
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) Register(ctx context.Context, displayName, email, password, confirmPassword string) {
	displayName = strings.TrimSpace(displayName)
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	confirmPassword = strings.TrimSpace(confirmPassword)

	if displayName == "" || email == "" || password == "" || confirmPassword == "" {
		c.setError("Please fill in all registration fields")
		return
	}
	if !strings.Contains(email, "@") {
		c.setError("Please enter a valid email")
		return
	}
	if password != confirmPassword {
		c.setError("Password and confirmation do not match")
		return
	}

	if err := c.svc.Register(ctx, displayName, email, password); err != nil {
		c.setError(err.Error())
		return
	}

	// user-friendly behavior: successful registration signs user in immediately.
	c.mu.Lock()
	c.state.Session = &domain.Session{Username: email}
	c.state.ValidationError = ""
	c.state.Mode = domain.AuthModeLogin
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) SignOut(ctx context.Context) {
	_ = c.svc.SignOut(ctx)
	c.mu.Lock()
	c.state.Session = nil
	c.state.ValidationError = ""
	c.state.Mode = domain.AuthModeLogin
	c.mu.Unlock()
	c.emit()
}

func (c *AuthController) setError(err string) {
	c.mu.Lock()
	c.state.ValidationError = err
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
