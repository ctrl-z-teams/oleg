package memory

import (
	"context"
	"errors"
	"sync"

	"messager/frontend/internal/domain"
)

type Storage struct {
	mu       sync.RWMutex
	messages map[string][]domain.Message
	session  *domain.Session
	chats    []domain.Chat
}

func NewStorage() *Storage {
	return &Storage{messages: map[string][]domain.Message{}}
}

func (s *Storage) SaveMessage(_ context.Context, msg domain.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := s.messages[msg.ChatID]
	for i := range arr {
		if arr[i].ID == msg.ID {
			arr[i] = msg
			s.messages[msg.ChatID] = arr
			return nil
		}
	}
	s.messages[msg.ChatID] = append(arr, msg)
	return nil
}

func (s *Storage) GetMessages(_ context.Context, chatID string, offset, limit int) ([]domain.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	arr := append([]domain.Message(nil), s.messages[chatID]...)
	if offset < 0 {
		offset = 0
	}
	if offset > len(arr) {
		return []domain.Message{}, nil
	}
	end := len(arr)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	return arr[offset:end], nil
}

func (s *Storage) SaveSession(_ context.Context, session domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copySession := session
	s.session = &copySession
	return nil
}

func (s *Storage) LoadSession(context.Context) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.session == nil {
		return domain.Session{}, errors.New("session not found")
	}
	return *s.session, nil
}

func (s *Storage) ClearSession(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.session = nil
	return nil
}

func (s *Storage) SaveChats(_ context.Context, chats []domain.Chat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chats = append([]domain.Chat(nil), chats...)
	return nil
}

func (s *Storage) LoadChats(context.Context) ([]domain.Chat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Chat(nil), s.chats...), nil
}
