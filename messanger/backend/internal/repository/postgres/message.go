package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/domain"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Create(ctx context.Context, message *domain.Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, sender_id, content_type, text_content, 
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.ExecContext(ctx, query,
		message.ID, message.ConversationID, message.SenderID, message.ContentType,
		message.TextContent, message.FileName, message.FileURL, message.FileSize,
		message.CheckerJWT, message.CheckerComment, message.CreatedAt,
	)
	return err
}

func (r *MessageRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, content_type, text_content,
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at
		FROM messages WHERE id = $1
	`
	message := &domain.Message{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&message.ID, &message.ConversationID, &message.SenderID, &message.ContentType,
		&message.TextContent, &message.FileName, &message.FileURL, &message.FileSize,
		&message.CheckerJWT, &message.CheckerComment, &message.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("message not found")
	}
	return message, err
}

func (r *MessageRepository) GetByConversation(ctx context.Context, conversationID uuid.UUID, limit int, beforeTimestamp int64) ([]*domain.Message, error) {
	var query string
	var rows *sql.Rows
	var err error

	if beforeTimestamp > 0 {
		query = `
			SELECT id, conversation_id, sender_id, content_type, text_content,
				file_name, file_url, file_size, checker_jwt, checker_comment, created_at
			FROM messages 
			WHERE conversation_id = $1 AND EXTRACT(EPOCH FROM created_at) < $2
			ORDER BY created_at DESC
			LIMIT $3
		`
		rows, err = r.db.QueryContext(ctx, query, conversationID, beforeTimestamp, limit)
	} else {
		query = `
			SELECT id, conversation_id, sender_id, content_type, text_content,
				file_name, file_url, file_size, checker_jwt, checker_comment, created_at
			FROM messages 
			WHERE conversation_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`
		rows, err = r.db.QueryContext(ctx, query, conversationID, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*domain.Message
	for rows.Next() {
		message := &domain.Message{}
		err := rows.Scan(
			&message.ID, &message.ConversationID, &message.SenderID, &message.ContentType,
			&message.TextContent, &message.FileName, &message.FileURL, &message.FileSize,
			&message.CheckerJWT, &message.CheckerComment, &message.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (r *MessageRepository) GetLastMessage(ctx context.Context, conversationID uuid.UUID) (*domain.Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, content_type, text_content,
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at
		FROM messages 
		WHERE conversation_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	message := &domain.Message{}
	err := r.db.QueryRowContext(ctx, query, conversationID).Scan(
		&message.ID, &message.ConversationID, &message.SenderID, &message.ContentType,
		&message.TextContent, &message.FileName, &message.FileURL, &message.FileSize,
		&message.CheckerJWT, &message.CheckerComment, &message.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return message, err
}
