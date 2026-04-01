package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/domain"
)

type ConversationRepository struct {
	db *sql.DB
}

func NewConversationRepository(db *sql.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

func (r *ConversationRepository) Create(ctx context.Context, conversation *domain.Conversation) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Create conversation
	query := `INSERT INTO conversations (id, created_at, updated_at) VALUES ($1, $2, $3)`
	_, err = tx.ExecContext(ctx, query, conversation.ID, conversation.CreatedAt, conversation.UpdatedAt)
	if err != nil {
		return err
	}

	// Add participants
	participantQuery := `INSERT INTO conversation_participants (conversation_id, user_id) VALUES ($1, $2)`
	for _, participantID := range conversation.Participants {
		_, err = tx.ExecContext(ctx, participantQuery, conversation.ID, participantID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ConversationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Conversation, error) {
	query := `SELECT id, created_at, updated_at FROM conversations WHERE id = $1`

	conversation := &domain.Conversation{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&conversation.ID, &conversation.CreatedAt, &conversation.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("conversation not found")
	}
	if err != nil {
		return nil, err
	}

	// Get participants
	participantQuery := `SELECT user_id FROM conversation_participants WHERE conversation_id = $1`
	rows, err := r.db.QueryContext(ctx, participantQuery, id)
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

func (r *ConversationRepository) GetByParticipants(ctx context.Context, user1, user2 uuid.UUID) (*domain.Conversation, error) {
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

	conversation := &domain.Conversation{}
	err := r.db.QueryRowContext(ctx, query, user1, user2).Scan(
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

func (r *ConversationRepository) GetUserConversations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Conversation, int, error) {
	// Get total count
	countQuery := `
		SELECT COUNT(DISTINCT c.id)
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = $1
	`
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get conversations
	query := `
		SELECT DISTINCT c.id, c.created_at, c.updated_at
		FROM conversations c
		JOIN conversation_participants cp ON c.id = cp.conversation_id
		WHERE cp.user_id = $1
		ORDER BY c.updated_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var conversations []*domain.Conversation
	for rows.Next() {
		conv := &domain.Conversation{}
		err := rows.Scan(&conv.ID, &conv.CreatedAt, &conv.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}

		// Get participants for each conversation
		participantQuery := `SELECT user_id FROM conversation_participants WHERE conversation_id = $1`
		pRows, err := r.db.QueryContext(ctx, participantQuery, conv.ID)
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

func (r *ConversationRepository) UpdateTimestamp(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE conversations SET updated_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}
