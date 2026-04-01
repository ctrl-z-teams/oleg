package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/domain"
	"github.com/zevsus/messenger/internal/infrastructure/jwt"
	"github.com/zevsus/messenger/internal/repository"
)

type MessageUseCase struct {
	messageRepo      repository.MessageRepository
	conversationRepo repository.ConversationRepository
	userRepo         repository.UserRepository
	jwtManager       *jwt.Manager
}

func NewMessageUseCase(
	messageRepo repository.MessageRepository,
	conversationRepo repository.ConversationRepository,
	userRepo repository.UserRepository,
	jwtManager *jwt.Manager,
) *MessageUseCase {
	return &MessageUseCase{
		messageRepo:      messageRepo,
		conversationRepo: conversationRepo,
		userRepo:         userRepo,
		jwtManager:       jwtManager,
	}
}

func (uc *MessageUseCase) SendTextMessage(ctx context.Context, senderID, recipientID uuid.UUID, text, checkerJWT string) (*domain.Message, error) {
	// Validate checker JWT
	checkerPayload, err := uc.jwtManager.ValidateCheckerJWT(checkerJWT)
	if err != nil {
		return nil, fmt.Errorf("invalid checker JWT: %w", err)
	}

	// Verify sender and recipient match
	if checkerPayload.SenderID != senderID.String() {
		return nil, fmt.Errorf("sender ID mismatch in checker JWT")
	}
	if checkerPayload.RecipientID != recipientID.String() {
		return nil, fmt.Errorf("recipient ID mismatch in checker JWT")
	}

	// Verify recipient exists
	if _, err := uc.userRepo.GetByID(ctx, recipientID); err != nil {
		return nil, fmt.Errorf("recipient not found")
	}

	// Get or create conversation
	conversation, err := uc.conversationRepo.GetByParticipants(ctx, senderID, recipientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	if conversation == nil {
		// Create new conversation
		conversation = domain.NewConversation(senderID, recipientID)
		if err := uc.conversationRepo.Create(ctx, conversation); err != nil {
			return nil, fmt.Errorf("failed to create conversation: %w", err)
		}
	}

	// Create message
	message := domain.NewTextMessage(conversation.ID, senderID, text, checkerJWT, checkerPayload.Comment)
	if err := uc.messageRepo.Create(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Update conversation timestamp
	if err := uc.conversationRepo.UpdateTimestamp(ctx, conversation.ID); err != nil {
		return nil, fmt.Errorf("failed to update conversation: %w", err)
	}

	return message, nil
}

func (uc *MessageUseCase) SendFileMessage(ctx context.Context, senderID, recipientID uuid.UUID, fileName, fileURL string, fileSize int64, checkerJWT string) (*domain.Message, error) {
	// Validate checker JWT
	checkerPayload, err := uc.jwtManager.ValidateCheckerJWT(checkerJWT)
	if err != nil {
		return nil, fmt.Errorf("invalid checker JWT: %w", err)
	}

	// Verify sender and recipient match
	if checkerPayload.SenderID != senderID.String() {
		return nil, fmt.Errorf("sender ID mismatch in checker JWT")
	}
	if checkerPayload.RecipientID != recipientID.String() {
		return nil, fmt.Errorf("recipient ID mismatch in checker JWT")
	}

	// Verify recipient exists
	if _, err := uc.userRepo.GetByID(ctx, recipientID); err != nil {
		return nil, fmt.Errorf("recipient not found")
	}

	// Get or create conversation
	conversation, err := uc.conversationRepo.GetByParticipants(ctx, senderID, recipientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	if conversation == nil {
		conversation = domain.NewConversation(senderID, recipientID)
		if err := uc.conversationRepo.Create(ctx, conversation); err != nil {
			return nil, fmt.Errorf("failed to create conversation: %w", err)
		}
	}

	// Create message
	message := domain.NewFileMessage(conversation.ID, senderID, fileName, fileURL, fileSize, checkerJWT, checkerPayload.Comment)
	if err := uc.messageRepo.Create(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Update conversation timestamp
	if err := uc.conversationRepo.UpdateTimestamp(ctx, conversation.ID); err != nil {
		return nil, fmt.Errorf("failed to update conversation: %w", err)
	}

	return message, nil
}

func (uc *MessageUseCase) GetMessages(ctx context.Context, userID, conversationID uuid.UUID, limit int, beforeTimestamp int64) ([]*domain.Message, bool, error) {
	// Verify user is participant
	conversation, err := uc.conversationRepo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, false, fmt.Errorf("conversation not found: %w", err)
	}

	isParticipant := false
	for _, participantID := range conversation.Participants {
		if participantID == userID {
			isParticipant = true
			break
		}
	}

	if !isParticipant {
		return nil, false, fmt.Errorf("user is not a participant of this conversation")
	}

	// Get messages
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	messages, err := uc.messageRepo.GetByConversation(ctx, conversationID, limit+1, beforeTimestamp)
	if err != nil {
		return nil, false, fmt.Errorf("failed to get messages: %w", err)
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}

	return messages, hasMore, nil
}
