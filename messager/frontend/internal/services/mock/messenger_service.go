package mock

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"messager/frontend/internal/domain"
)

type MessengerService struct {
	mu          sync.RWMutex
	chats       []domain.Chat
	messages    map[string][]domain.Message
	subscribers map[int]chan domain.MessageUpdate
	nextSubID   int
}

func NewMessengerService() *MessengerService {
	now := time.Now()
	return &MessengerService{
		chats: []domain.Chat{
			{ID: "chat-design", Title: "Design Team", Subtitle: "UI review in 20 min", UnreadCount: 2},
			{ID: "chat-product", Title: "Product", Subtitle: "Roadmap draft ready", UnreadCount: 0},
			{ID: "chat-ops", Title: "Ops", Subtitle: "Staging is green", UnreadCount: 0},
		},
		messages: map[string][]domain.Message{
			"chat-design": {
				{ID: "m-1", ChatID: "chat-design", SenderID: "u-anna", SenderName: "Anna", Text: "Давайте выровняем отступы и состояние пустого чата.", CreatedAt: now.Add(-28 * time.Minute), UpdatedAt: now.Add(-28 * time.Minute), CheckerStatus: domain.CheckerPassed, DeliveryStatus: domain.DeliveryRead},
				{ID: "m-2", ChatID: "chat-design", SenderID: "me", SenderName: "You", Text: "Сделаю сегодня и подготовлю финальный UI слой под интеграцию backend/checker.", CreatedAt: now.Add(-24 * time.Minute), UpdatedAt: now.Add(-24 * time.Minute), IsOutgoing: true, CheckerStatus: domain.CheckerPassed, DeliveryStatus: domain.DeliveryRead},
			},
			"chat-product": {
				{ID: "m-3", ChatID: "chat-product", SenderID: "u-roman", SenderName: "Roman", Text: "Нужен production-ready desktop client без backend на этом этапе.", CreatedAt: now.Add(-56 * time.Minute), UpdatedAt: now.Add(-56 * time.Minute), CheckerStatus: domain.CheckerPassed, DeliveryStatus: domain.DeliveryDelivered},
			},
			"chat-ops": {},
		},
		subscribers: make(map[int]chan domain.MessageUpdate),
	}
}

func (s *MessengerService) ListChats(context.Context) ([]domain.Chat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Chat, len(s.chats))
	copy(out, s.chats)
	return out, nil
}

func (s *MessengerService) ListMessages(_ context.Context, chatID string) ([]domain.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	messages := s.messages[chatID]
	out := make([]domain.Message, len(messages))
	copy(out, messages)
	return out, nil
}

func (s *MessengerService) SendMessage(_ context.Context, chatID, text string) (domain.Message, error) {
	s.mu.Lock()
	message := domain.Message{
		ID:             fmt.Sprintf("m-%d", time.Now().UnixNano()),
		ChatID:         chatID,
		SenderID:       "me",
		SenderName:     "You",
		Text:           text,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		IsOutgoing:     true,
		CheckerStatus:  domain.CheckerPending,
		DeliveryStatus: domain.DeliveryPending,
	}
	s.messages[chatID] = append(s.messages[chatID], message)
	s.mu.Unlock()

	go s.simulatePipeline(message)
	return message, nil
}

func (s *MessengerService) SubscribeMessageUpdates(_ context.Context) (<-chan domain.MessageUpdate, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.nextSubID
	s.nextSubID++
	ch := make(chan domain.MessageUpdate, 16)
	s.subscribers[id] = ch

	cancel := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if subscriber, ok := s.subscribers[id]; ok {
			delete(s.subscribers, id)
			close(subscriber)
		}
	}

	return ch, cancel
}

func (s *MessengerService) simulatePipeline(message domain.Message) {
	if strings.Contains(strings.ToLower(message.Text), "blocked") {
		time.Sleep(900 * time.Millisecond)
		s.applyUpdate(domain.MessageUpdate{
			ChatID:        message.ChatID,
			MessageID:     message.ID,
			CheckerStatus: domain.CheckerFailed,
			ErrorText:     "checker rejected content",
			UpdatedAt:     time.Now(),
		})
		return
	}

	time.Sleep(700 * time.Millisecond)
	s.applyUpdate(domain.MessageUpdate{ChatID: message.ChatID, MessageID: message.ID, CheckerStatus: domain.CheckerPassed, UpdatedAt: time.Now()})
	time.Sleep(700 * time.Millisecond)
	s.applyUpdate(domain.MessageUpdate{ChatID: message.ChatID, MessageID: message.ID, DeliveryStatus: domain.DeliverySent, UpdatedAt: time.Now()})
	time.Sleep(700 * time.Millisecond)
	s.applyUpdate(domain.MessageUpdate{ChatID: message.ChatID, MessageID: message.ID, DeliveryStatus: domain.DeliveryDelivered, UpdatedAt: time.Now()})
	time.Sleep(700 * time.Millisecond)
	s.applyUpdate(domain.MessageUpdate{ChatID: message.ChatID, MessageID: message.ID, DeliveryStatus: domain.DeliveryRead, UpdatedAt: time.Now()})
}

func (s *MessengerService) applyUpdate(update domain.MessageUpdate) {
	s.mu.Lock()
	messages := s.messages[update.ChatID]
	for i := range messages {
		if messages[i].ID != update.MessageID {
			continue
		}
		if update.CheckerStatus != "" {
			messages[i].CheckerStatus = update.CheckerStatus
		}
		if update.DeliveryStatus != "" {
			messages[i].DeliveryStatus = update.DeliveryStatus
		}
		if update.ErrorText != "" {
			messages[i].ErrorText = update.ErrorText
		}
		messages[i].UpdatedAt = update.UpdatedAt
		break
	}
	s.messages[update.ChatID] = messages

	subscribers := make([]chan domain.MessageUpdate, 0, len(s.subscribers))
	for _, subscriber := range s.subscribers {
		subscribers = append(subscribers, subscriber)
	}
	s.mu.Unlock()

	for _, subscriber := range subscribers {
		select {
		case subscriber <- update:
		default:
		}
	}
}
