package services

import (
	"context"
	"messager/frontend/internal/domain"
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
