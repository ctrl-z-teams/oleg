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
	contacts := []domain.Chat{
		{ID: "alice", Title: "Alice Johnson", UnreadCount: 0},
		{ID: "bob", Title: "Bob Smith", UnreadCount: 0},
		{ID: "maria", Title: "Maria Petrova", UnreadCount: 0},
	}

	return &Store{
		chats:    contacts,
		checker:  MockChecker{},
		messages: seedMessages(),
	}
}

func seedMessages() map[string][]domain.Message {
	return map[string][]domain.Message{
		"alice": []domain.Message{
			newSeedMessage("seed-1", "alice", domain.User{ID: "alice", Username: "Alice", Online: true}, "Привет! Готова обсудить дизайн мессенджера.", domain.DeliveryStageContactRead, -2*time.Minute),
		},
		"bob": []domain.Message{
			newSeedMessage("seed-2", "bob", domain.User{ID: "me", Username: "you", Online: true}, "Bob, отправил тебе MVP билд.", domain.DeliveryStageContactSent, -5*time.Minute),
		},
		"maria": []domain.Message{},
	}
}

func newSeedMessage(id, chatID string, sender domain.User, body string, stage domain.DeliveryStage, offset time.Duration) domain.Message {
	return domain.Message{
		ID:     id,
		ChatID: chatID,
		Sender: sender,
		Body:   body,
		Delivery: domain.MessageDelivery{
			Stage: stage,
		},
		CreatedAt: time.Now().Add(offset),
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
	}

	s.messages[chatID] = append(s.messages[chatID], msg)
	return msg
}
