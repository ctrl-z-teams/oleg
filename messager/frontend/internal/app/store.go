package app

import (
	"sync"
	"time"

	"messager/frontend/internal/domain"
)

type Store struct {
	mu       sync.RWMutex
	chats    []domain.Chat
	messages map[string][]domain.Message
}

func NewStore() *Store {
	general := domain.Chat{ID: "general", Title: "General", UnreadCount: 0}
	random := domain.Chat{ID: "random", Title: "Random", UnreadCount: 0}

	return &Store{
		chats: []domain.Chat{general, random},
		messages: map[string][]domain.Message{
			"general": {
				{
					ID:        "seed-1",
					ChatID:    "general",
					Sender:    domain.User{ID: "bot", Username: "system", Online: true},
					Body:      "Добро пожаловать в демо-чат 👋",
					CreatedAt: time.Now().Add(-2 * time.Minute),
				},
			},
			"random": {},
		},
	}
}

func (s *Store) Chats() []domain.Chat {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Chat, len(s.chats))
	copy(out, s.chats)
	return out
}

func (s *Store) Messages(chatID string) []domain.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	msgs := s.messages[chatID]
	out := make([]domain.Message, len(msgs))
	copy(out, msgs)
	return out
}

func (s *Store) AppendMessage(chatID, body string) domain.Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := domain.Message{
		ID:        time.Now().Format(time.RFC3339Nano),
		ChatID:    chatID,
		Sender:    domain.User{ID: "me", Username: "you", Online: true},
		Body:      body,
		CreatedAt: time.Now(),
		Pending:   false,
	}

	s.messages[chatID] = append(s.messages[chatID], msg)
	return msg
}
