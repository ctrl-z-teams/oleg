package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/jwt"
	"github.com/zevsus/messenger/internal/models"
	"github.com/zevsus/messenger/internal/store"
)

type MessageService struct {
	messageStore      *store.MessageStore
	conversationStore *store.ConversationStore
	userStore         *store.UserStore
	jwtManager        *jwt.Manager
}

func NewMessageService(
	messageStore *store.MessageStore,
	conversationStore *store.ConversationStore,
	userStore *store.UserStore,
	jwtManager *jwt.Manager,
) *MessageService {
	return &MessageService{
		messageStore:      messageStore,
		conversationStore: conversationStore,
		userStore:         userStore,
		jwtManager:        jwtManager,
	}
}

func (s *MessageService) SendTextMessage(ctx context.Context, senderID, recipientID uuid.UUID, text, checkerJWT string) (*models.Message, error) {
	// Validate checker JWT
	checkerPayload, err := s.jwtManager.ValidateCheckerJWT(checkerJWT)
	if err != nil {
		return nil, models.ErrInvalidCheckerJWT
	}

	// Verify sender and recipient match
	if checkerPayload.SenderID != senderID.String() {
		return nil, models.ErrInvalidCheckerJWT
	}
	if checkerPayload.RecipientID != recipientID.String() {
		return nil, models.ErrInvalidCheckerJWT
	}

	// Verify recipient exists
	if _, err := s.userStore.GetByID(ctx, recipientID); err != nil {
		return nil, models.ErrUserNotFound
	}

	// Get or create conversation
	conversation, err := s.conversationStore.GetByParticipants(ctx, senderID, recipientID)
	if err != nil {
		return nil, err
	}

	if conversation == nil {
		// Create new conversation
		now := time.Now()
		conversation = &models.Conversation{
			ID:           uuid.New(),
			Participants: []uuid.UUID{senderID, recipientID},
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.conversationStore.Create(ctx, conversation); err != nil {
			return nil, err
		}
	}

	// Create message
	message := &models.Message{
		ID:             uuid.New(),
		ConversationID: conversation.ID,
		SenderID:       senderID,
		ContentType:    models.ContentTypeText,
		TextContent:    text,
		CheckerJWT:     checkerJWT,
		CheckerComment: checkerPayload.Comment,
		CreatedAt:      time.Now(),
	}

	if err := s.messageStore.Create(ctx, message); err != nil {
		return nil, err
	}

	// Update conversation timestamp
	if err := s.conversationStore.UpdateTimestamp(ctx, conversation.ID); err != nil {
		return nil, err
	}

	return message, nil
}

func (s *MessageService) SendFileMessage(ctx context.Context, senderID, recipientID uuid.UUID, fileName, fileURL string, fileSize int64, checkerJWT string) (*models.Message, error) {
	// Validate checker JWT
	checkerPayload, err := s.jwtManager.ValidateCheckerJWT(checkerJWT)
	if err != nil {
		return nil, models.ErrInvalidCheckerJWT
	}

	// Verify sender and recipient match
	if checkerPayload.SenderID != senderID.String() {
		return nil, models.ErrInvalidCheckerJWT
	}
	if checkerPayload.RecipientID != recipientID.String() {
		return nil, models.ErrInvalidCheckerJWT
	}

	// Verify recipient exists
	if _, err := s.userStore.GetByID(ctx, recipientID); err != nil {
		return nil, models.ErrUserNotFound
	}

	// Get or create conversation
	conversation, err := s.conversationStore.GetByParticipants(ctx, senderID, recipientID)
	if err != nil {
		return nil, err
	}

	if conversation == nil {
		now := time.Now()
		conversation = &models.Conversation{
			ID:           uuid.New(),
			Participants: []uuid.UUID{senderID, recipientID},
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.conversationStore.Create(ctx, conversation); err != nil {
			return nil, err
		}
	}

	// Create message
	message := &models.Message{
		ID:             uuid.New(),
		ConversationID: conversation.ID,
		SenderID:       senderID,
		ContentType:    models.ContentTypeFile,
		FileName:       fileName,
		FileURL:        fileURL,
		FileSize:       fileSize,
		CheckerJWT:     checkerJWT,
		CheckerComment: checkerPayload.Comment,
		CreatedAt:      time.Now(),
	}

	if err := s.messageStore.Create(ctx, message); err != nil {
		return nil, err
	}

	// Update conversation timestamp
	if err := s.conversationStore.UpdateTimestamp(ctx, conversation.ID); err != nil {
		return nil, err
	}

	return message, nil
}

func (s *MessageService) GetMessages(ctx context.Context, userID, conversationID uuid.UUID, limit int, beforeTimestamp int64) ([]*models.Message, bool, error) {
	// Verify user is participant
	conversation, err := s.conversationStore.GetByID(ctx, conversationID)
	if err != nil {
		return nil, false, err
	}

	isParticipant := false
	for _, participantID := range conversation.Participants {
		if participantID == userID {
			isParticipant = true
			break
		}
	}

	if !isParticipant {
		return nil, false, models.ErrUnauthorized
	}

	// Get messages
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	messages, err := s.messageStore.GetByConversation(ctx, conversationID, limit+1, beforeTimestamp)
	if err != nil {
		return nil, false, err
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}

	return messages, hasMore, nil
}
