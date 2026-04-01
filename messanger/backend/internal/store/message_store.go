package store

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/models"
)

type MessageStore struct {
	db *sql.DB
}

func NewMessageStore(db *sql.DB) *MessageStore {
	return &MessageStore{db: db}
}

func (s *MessageStore) Create(ctx context.Context, message *models.Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, sender_id, content_type, text_content, 
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := s.db.ExecContext(ctx, query,
		message.ID, message.ConversationID, message.SenderID, message.ContentType,
		message.TextContent, message.FileName, message.FileURL, message.FileSize,
		message.CheckerJWT, message.CheckerComment, message.CreatedAt,
	)
	return err
}

func (s *MessageStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, content_type, text_content,
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at
		FROM messages WHERE id = $1
	`
	message := &models.Message{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&message.ID, &message.ConversationID, &message.SenderID, &message.ContentType,
		&message.TextContent, &message.FileName, &message.FileURL, &message.FileSize,
		&message.CheckerJWT, &message.CheckerComment, &message.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, models.ErrMessageNotFound
	}
	return message, err
}

func (s *MessageStore) GetByConversation(ctx context.Context, conversationID uuid.UUID, limit int, beforeTimestamp int64) ([]*models.Message, error) {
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
		rows, err = s.db.QueryContext(ctx, query, conversationID, beforeTimestamp, limit)
	} else {
		query = `
			SELECT id, conversation_id, sender_id, content_type, text_content,
				file_name, file_url, file_size, checker_jwt, checker_comment, created_at
			FROM messages 
			WHERE conversation_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`
		rows, err = s.db.QueryContext(ctx, query, conversationID, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*models.Message
	for rows.Next() {
		message := &models.Message{}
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

func (s *MessageStore) GetLastMessage(ctx context.Context, conversationID uuid.UUID) (*models.Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, content_type, text_content,
			file_name, file_url, file_size, checker_jwt, checker_comment, created_at
		FROM messages 
		WHERE conversation_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	message := &models.Message{}
	err := s.db.QueryRowContext(ctx, query, conversationID).Scan(
		&message.ID, &message.ConversationID, &message.SenderID, &message.ContentType,
		&message.TextContent, &message.FileName, &message.FileURL, &message.FileSize,
		&message.CheckerJWT, &message.CheckerComment, &message.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return message, err
}
