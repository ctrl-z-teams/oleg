package services

import (
	"context"

	"messager/frontend/internal/domain"
)

type MessengerService interface {
	ListChats(ctx context.Context) ([]domain.Chat, error)
	ListMessages(ctx context.Context, chatID string) ([]domain.Message, error)
	SendMessage(ctx context.Context, chatID, text string) (domain.Message, error)
	SubscribeMessageUpdates(ctx context.Context) (<-chan domain.MessageUpdate, func())
}
