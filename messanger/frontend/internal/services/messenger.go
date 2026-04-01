package services

import (
	"context"
	"fmt"
	"time"

	"messager/frontend/internal/domain"
	"messager/frontend/internal/repository"
	"messager/frontend/internal/transport"
)

type ChatService interface {
	ListChats(ctx context.Context, filter string) ([]domain.Chat, error)
	ListMessages(ctx context.Context, chatID string, offset, limit int) ([]domain.Message, error)
	SendMessage(ctx context.Context, chatID, senderID, text, replyTo string) (domain.Message, error)
	RetryMessage(ctx context.Context, chatID, messageID string) error
	EditMessage(ctx context.Context, chatID, messageID, text string) error
	DeleteMessage(ctx context.Context, chatID, messageID string) error
	SetTyping(ctx context.Context, chatID, userID string, active bool) error
}

type Service struct {
	storage  repository.Storage
	realtime transport.RealtimeClient
	chats    []domain.Chat
}

func NewService(storage repository.Storage, realtime transport.RealtimeClient) *Service {
	now := time.Now()
	alice := domain.User{ID: "u-alice", DisplayName: "Alice", Username: "alice", Status: "online"}
	me := domain.User{ID: "me", DisplayName: "You", Username: "you", Status: "online"}
	seed := []domain.Chat{{ID: "chat-1", Title: "Alice", Type: domain.ChatTypeDM, Participants: []domain.User{me, alice}, UnreadCount: 1, Pinned: true}}
	_ = storage.SaveChats(context.Background(), seed)
	_ = storage.SaveMessage(context.Background(), domain.Message{ID: "m-1", ChatID: "chat-1", SenderID: "u-alice", Content: domain.MessageContent{Type: domain.ContentTypeText, Text: "Hello"}, Status: domain.MessageStatusRead, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)})
	return &Service{storage: storage, realtime: realtime, chats: seed}
}

func (s *Service) ListChats(ctx context.Context, filter string) ([]domain.Chat, error) {
	chats, _ := s.storage.LoadChats(ctx)
	out := make([]domain.Chat, 0, len(chats))
	for _, c := range chats {
		if filter == "" || containsFold(c.Title, filter) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *Service) ListMessages(ctx context.Context, chatID string, offset, limit int) ([]domain.Message, error) {
	return s.storage.GetMessages(ctx, chatID, offset, limit)
}

func (s *Service) SendMessage(ctx context.Context, chatID, senderID, text, replyTo string) (domain.Message, error) {
	msg := domain.Message{ID: fmt.Sprintf("m-%d", time.Now().UnixNano()), ChatID: chatID, SenderID: senderID, Content: domain.MessageContent{Type: domain.ContentTypeText, Text: text}, Status: domain.MessageStatusPending, ReplyTo: replyTo, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.storage.SaveMessage(ctx, msg); err != nil {
		return domain.Message{}, err
	}
	_ = s.realtime.Send(transport.Event{ID: msg.ID, Type: "message.sent", ChatID: chatID, Body: map[string]string{"text": text}})
	msg.Status = domain.MessageStatusSent
	msg.UpdatedAt = time.Now()
	_ = s.storage.SaveMessage(ctx, msg)
	return msg, nil
}

func (s *Service) RetryMessage(ctx context.Context, chatID, messageID string) error {
	_, _ = chatID, messageID
	return nil
}
func (s *Service) EditMessage(ctx context.Context, chatID, messageID, text string) error {
	msgs, _ := s.storage.GetMessages(ctx, chatID, 0, 0)
	for _, m := range msgs {
		if m.ID == messageID {
			m.Content.Text = text
			m.Edited = true
			m.UpdatedAt = time.Now()
			return s.storage.SaveMessage(ctx, m)
		}
	}
	return nil
}
func (s *Service) DeleteMessage(ctx context.Context, chatID, messageID string) error {
	msgs, _ := s.storage.GetMessages(ctx, chatID, 0, 0)
	for _, m := range msgs {
		if m.ID == messageID {
			m.Deleted = true
			m.UpdatedAt = time.Now()
			return s.storage.SaveMessage(ctx, m)
		}
	}
	return nil
}
func (s *Service) SetTyping(context.Context, string, string, bool) error { return nil }
