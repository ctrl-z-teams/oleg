package app

import (
	"strings"
	"sync"
	"time"

	"messager/frontend/internal/domain"
)

type Checker interface {
	Approve(text string) (bool, string)
}

type MockChecker struct{}

func (MockChecker) Approve(text string) (bool, string) {
	blockedWords := []string{"spam", "scam", "ban"}
	lower := strings.ToLower(text)
	for _, w := range blockedWords {
		if strings.Contains(lower, w) {
			return false, "checker не одобрил сообщение: найден запрещенный паттерн"
		}
	}
	return true, ""
}

type Store struct {
	mu       sync.RWMutex
	chats    []domain.Chat
	messages map[string][]domain.Message
	checker  Checker
}

func NewStore() *Store {
	alice := domain.Chat{ID: "alice", Title: "Alice Johnson", UnreadCount: 0}
	bob := domain.Chat{ID: "bob", Title: "Bob Smith", UnreadCount: 0}
	maria := domain.Chat{ID: "maria", Title: "Maria Petrova", UnreadCount: 0}

	return &Store{
		chats:   []domain.Chat{alice, bob, maria},
		checker: MockChecker{},
		messages: map[string][]domain.Message{
			"alice": {
				{
					ID:     "seed-1",
					ChatID: "alice",
					Sender: domain.User{ID: "alice", Username: "Alice", Online: true},
					Body:   "Привет! Готова обсудить дизайн мессенджера.",
					Delivery: domain.MessageDelivery{
						Stage: domain.DeliveryStageContactRead,
					},
					CreatedAt: time.Now().Add(-2 * time.Minute),
				},
			},
			"bob": {
				{
					ID:     "seed-2",
					ChatID: "bob",
					Sender: domain.User{ID: "me", Username: "you", Online: true},
					Body:   "Bob, отправил тебе MVP билд.",
					Delivery: domain.MessageDelivery{
						Stage: domain.DeliveryStageContactSent,
					},
					CreatedAt: time.Now().Add(-5 * time.Minute),
				},
			},
			"maria": {},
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

	now := time.Now()
	msg := domain.Message{
		ID:        now.Format(time.RFC3339Nano),
		ChatID:    chatID,
		Sender:    domain.User{ID: "me", Username: "you", Online: true},
		Body:      body,
		CreatedAt: now,
		Delivery:  domain.MessageDelivery{Stage: domain.DeliveryStageCheckerDelivered},
	}

	approved, reason := s.checker.Approve(body)
	if !approved {
		msg.Delivery.CheckerDenied = true
		msg.Delivery.ErrorText = reason
		s.messages[chatID] = append(s.messages[chatID], msg)
		return msg
	}

	msg.Delivery.Stage = domain.DeliveryStageCheckerApproved
	msg.Delivery.Stage = domain.DeliveryStageContactSent
	if len(body)%2 == 0 {
		msg.Delivery.Stage = domain.DeliveryStageContactRead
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
