package file

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"messager/frontend/internal/domain"
)

type snapshot struct {
	Messages map[string][]domain.Message `json:"messages"`
	Session  *domain.Session             `json:"session"`
	Chats    []domain.Chat               `json:"chats"`
}

type Storage struct {
	mu   sync.Mutex
	path string
}

func NewStorage(path string) *Storage { return &Storage{path: path} }

func (s *Storage) load() (snapshot, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return snapshot{Messages: map[string][]domain.Message{}}, nil
		}
		return snapshot{}, err
	}
	var snap snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return snapshot{}, err
	}
	if snap.Messages == nil {
		snap.Messages = map[string][]domain.Message{}
	}
	return snap, nil
}

func (s *Storage) save(snap snapshot) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

func (s *Storage) SaveMessage(_ context.Context, msg domain.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return err
	}
	snap.Messages[msg.ChatID] = append(snap.Messages[msg.ChatID], msg)
	return s.save(snap)
}
func (s *Storage) GetMessages(_ context.Context, chatID string, offset, limit int) ([]domain.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return nil, err
	}
	arr := snap.Messages[chatID]
	if offset > len(arr) {
		return []domain.Message{}, nil
	}
	end := len(arr)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	return append([]domain.Message(nil), arr[offset:end]...), nil
}
func (s *Storage) SaveSession(_ context.Context, session domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return err
	}
	cp := session
	snap.Session = &cp
	return s.save(snap)
}
func (s *Storage) LoadSession(context.Context) (domain.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return domain.Session{}, err
	}
	if snap.Session == nil {
		return domain.Session{}, errors.New("session not found")
	}
	return *snap.Session, nil
}
func (s *Storage) ClearSession(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return err
	}
	snap.Session = nil
	return s.save(snap)
}
func (s *Storage) SaveChats(_ context.Context, chats []domain.Chat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return err
	}
	snap.Chats = append([]domain.Chat(nil), chats...)
	return s.save(snap)
}
func (s *Storage) LoadChats(context.Context) ([]domain.Chat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.load()
	if err != nil {
		return nil, err
	}
	return append([]domain.Chat(nil), snap.Chats...), nil
}
