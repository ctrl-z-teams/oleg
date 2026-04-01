package auth

import (
	"context"
	"sync"
	"time"

	"messager/frontend/internal/domain"
	"messager/frontend/internal/repository"
)

type SessionManager struct {
	mu      sync.RWMutex
	storage repository.Storage
	session domain.Session
}

func NewSessionManager(storage repository.Storage) *SessionManager {
	return &SessionManager{storage: storage}
}

func (m *SessionManager) Restore(ctx context.Context) (domain.Session, bool) {
	s, err := m.storage.LoadSession(ctx)
	if err != nil || !s.Valid(time.Now()) {
		return domain.Session{}, false
	}
	m.mu.Lock()
	m.session = s
	m.mu.Unlock()
	return s, true
}

func (m *SessionManager) Set(ctx context.Context, s domain.Session) error {
	m.mu.Lock()
	m.session = s
	m.mu.Unlock()
	if s.RememberMe {
		return m.storage.SaveSession(ctx, s)
	}
	return nil
}

func (m *SessionManager) Current() domain.Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.session
}

func (m *SessionManager) Clear(ctx context.Context) error {
	m.mu.Lock()
	m.session = domain.Session{}
	m.mu.Unlock()
	return m.storage.ClearSession(ctx)
}
