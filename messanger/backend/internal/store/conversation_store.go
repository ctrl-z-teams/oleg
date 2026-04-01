package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/models"
)

type ConversationStore struct {
	db *sql.DB
}

func NewConversationStore(db *sql.DB) *ConversationStore {
	return &ConversationStore{db: db}
}

func (s *ConversationStore) Create(ctx context.Context, conversation *models.Conversation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO conversations (id, created_at, updated_at) VALUES ($1, $2, $3)`
	_, err = tx.ExecContext(ctx, query, conversation.ID, conversation.CreatedAt, conversation.UpdatedAt)
	if err != nil {
		return err
	}

	participantQuery := `INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2)`
	for _, participantID := range conversation.Participants {
		_, err = tx.ExecContext(ctx, participantQuery, conversation.ID, participantID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *ConversationStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Conversation, error) {
	query := `SELECT id, created_at, updated_at FROM conversations WHERE id = $1`

	conversation := &models.Conversation{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&conversation.ID, &conversation.CreatedAt, &conversation.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, models.ErrConversationNotFound
	}
	if err != nil {
		return nil, err
	}

	participantQuery := `SELECT user_id FROM conversation_participants WHERE conversation_id = $1`
	rows, err := s.db.QueryContext(ctx, participantQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []uuid.UUID
	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		participants = append(participants, userID)
	}
	conversation.Participants = participants

	return conversation, rows.Err()
}

func (s *ConversationStore) GetByParticipants(ctx context.Context, user1, user2 uuid.UUID) (*models.Conversation, error) {
	query := `
		SELECT c.id, c.created_at, c.updated_at
		FROM conversations c
		WHERE c.id IN (
			SELECT conversation_id 
			FROM conversation_participants 
			WHERE user_id = $1
		)
		AND c.id IN (
			SELECT conversation_id 
			FROM conversation_participants 
			WHERE user_id = $2
		)
		LIMIT 1
	`

	conversation := &models.Conversation{}
	err := s.db.QueryRowContext(ctx, query, user1, user2).Scan(
		&conversation.ID, &conversation.CreatedAt, &conversation.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	conversation.Participants = []uuid.UUID{user1, user2}
	return conversation, nil
}

func (s *ConversationStore) GetUserConversations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Conversation, int, error) {
	countQuery := `
		SELECT COUNT(DISTINCT c.id)
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = $1
	`
	var total int
	err := s.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT DISTINCT c.id, c.created_at, c.updated_at
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = $1
		ORDER BY c.updated_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := s.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var conversations []*models.Conversation
	for rows.Next() {
		conv := &models.Conversation{}
		err := rows.Scan(&conv.ID, &conv.CreatedAt, &conv.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}

		participantQuery := `SELECT user_id FROM conversation_participants WHERE conversation_id = $1`
		pRows, err := s.db.QueryContext(ctx, participantQuery, conv.ID)
		if err != nil {
			return nil, 0, err
		}

		var participants []uuid.UUID
		for pRows.Next() {
			var pid uuid.UUID
			if err := pRows.Scan(&pid); err != nil {
				pRows.Close()
				return nil, 0, err
			}
			participants = append(participants, pid)
		}
		pRows.Close()
		conv.Participants = participants

		conversations = append(conversations, conv)
	}

	return conversations, total, rows.Err()
}

func (s *ConversationStore) UpdateTimestamp(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE conversations SET updated_at = $1 WHERE id = $2`
	_, err := s.db.ExecContext(ctx, query, time.Now(), id)
	return err
}
