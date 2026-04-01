package repository

import (
	"context"

	"messager/frontend/internal/domain"
)

type Storage interface {
	SaveMessage(ctx context.Context, msg domain.Message) error
	GetMessages(ctx context.Context, chatID string, offset, limit int) ([]domain.Message, error)
	SaveSession(ctx context.Context, session domain.Session) error
	LoadSession(ctx context.Context) (domain.Session, error)
	ClearSession(ctx context.Context) error
	SaveChats(ctx context.Context, chats []domain.Chat) error
	LoadChats(ctx context.Context) ([]domain.Chat, error)
}
