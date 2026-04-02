package services

import (
	"context"
	"fmt"
	"time"

	"messager/frontend/internal/domain"
	grpcclient "messager/frontend/internal/grpc"
	pb "messager/frontend/proto"
)

type RealMessengerService struct {
	backendClient *grpcclient.BackendClient
	checkerClient *grpcclient.CheckerClient
}

func NewRealMessengerService(backendClient *grpcclient.BackendClient, checkerClient *grpcclient.CheckerClient) *RealMessengerService {
	return &RealMessengerService{
		backendClient: backendClient,
		checkerClient: checkerClient,
	}
}

func (s *RealMessengerService) ListChats(ctx context.Context, accessToken string, filter string) ([]domain.Chat, error) {
	resp, err := s.backendClient.GetConversations(ctx, accessToken, 50, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	chats := make([]domain.Chat, 0, len(resp.Conversations))
	for _, conv := range resp.Conversations {
		if conv == nil {
			continue
		}

		chat := domain.Chat{
			ID:           conv.Id,
			Title:        getConversationTitle(conv),
			Type:         domain.ChatTypeDM,
			Participants: []domain.User{},
		}

		// Convert participants
		for _, user := range conv.Participants {
			if user != nil {
				chat.Participants = append(chat.Participants, domain.User{
					ID:          user.Id,
					Username:    user.Username,
					DisplayName: user.DisplayName,
					Email:       user.Email,
					Bio:         user.Bio,
					AvatarURL:   user.AvatarUrl,
					Status:      "online",
				})
			}
		}

		// Apply filter
		if filter == "" || containsIgnoreCase(chat.Title, filter) {
			chats = append(chats, chat)
		}
	}

	return chats, nil
}

func (s *RealMessengerService) ListMessages(ctx context.Context, accessToken, chatID string, offset, limit int) ([]domain.Message, error) {
	if limit <= 0 {
		limit = 50
	}

	resp, err := s.backendClient.GetMessages(ctx, accessToken, chatID, int32(limit), 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	messages := make([]domain.Message, 0, len(resp.Messages))
	for _, msg := range resp.Messages {
		if msg == nil {
			continue
		}

		message := domain.Message{
			ID:       msg.Id,
			ChatID:   msg.ConversationId,
			SenderID: msg.SenderId,
			Content: domain.MessageContent{
				Type: domain.ContentType(msg.ContentType),
				Text: msg.TextContent,
			},
			Status:    domain.MessageStatusRead,
			CreatedAt: time.Unix(msg.CreatedAt, 0),
			UpdatedAt: time.Unix(msg.CreatedAt, 0),
		}

		// Add checker comment if present
		if msg.CheckerComment != "" {
			message.ErrorText = msg.CheckerComment
		}

		messages = append(messages, message)
	}

	return messages, nil
}

func (s *RealMessengerService) SendMessage(ctx context.Context, accessToken, userJWT, senderID, chatID, recipientID, text, replyTo string) (domain.Message, error) {
	// Step 1: Check message with checker
	checkResp, err := s.checkerClient.CheckMessage(ctx, userJWT, senderID, recipientID, text)
	if err != nil {
		return domain.Message{}, fmt.Errorf("checker validation failed: %w", err)
	}

	// Step 2: Check validation status
	if checkResp.Status != pb.ValidationStatus_VALIDATION_SUCCESS {
		// Return error with checker comment
		return domain.Message{}, &ValidationError{
			Message: checkResp.Comment,
		}
	}

	// Step 3: Send message to backend with signed JWT
	msgResp, err := s.backendClient.SendMessage(ctx, accessToken, recipientID, text, checkResp.SignedToken)
	if err != nil {
		return domain.Message{}, fmt.Errorf("failed to send message: %w", err)
	}

	// Step 4: Convert response to domain message
	message := domain.Message{
		ID:       msgResp.Id,
		ChatID:   msgResp.ConversationId,
		SenderID: msgResp.SenderId,
		Content: domain.MessageContent{
			Type: domain.ContentType(msgResp.ContentType),
			Text: msgResp.TextContent,
		},
		Status:    domain.MessageStatusSent,
		CreatedAt: time.Unix(msgResp.CreatedAt, 0),
		UpdatedAt: time.Unix(msgResp.CreatedAt, 0),
	}

	if msgResp.CheckerComment != "" {
		message.ErrorText = msgResp.CheckerComment
	}

	return message, nil
}

func (s *RealMessengerService) RetryMessage(ctx context.Context, chatID, messageID string) error {
	// Not implemented yet
	return fmt.Errorf("retry message not implemented")
}

func (s *RealMessengerService) EditMessage(ctx context.Context, chatID, messageID, text string) error {
	// Not implemented yet
	return fmt.Errorf("edit message not implemented")
}

func (s *RealMessengerService) DeleteMessage(ctx context.Context, chatID, messageID string) error {
	// Not implemented yet
	return fmt.Errorf("delete message not implemented")
}

func (s *RealMessengerService) SetTyping(ctx context.Context, chatID, userID string, active bool) error {
	// Not implemented yet
	return nil
}

// ValidationError represents a message validation error from checker
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Helper functions
func getConversationTitle(conv *pb.Conversation) string {
	if len(conv.Participants) > 0 && conv.Participants[0] != nil {
		if conv.Participants[0].DisplayName != "" {
			return conv.Participants[0].DisplayName
		}
		return conv.Participants[0].Username
	}
	return "Unknown"
}

func containsIgnoreCase(s, substr string) bool {
	// Simple case-insensitive contains
	if len(substr) == 0 {
		return true
	}
	sLower := ""
	substrLower := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			sLower += string(r + 32)
		} else if r >= 'А' && r <= 'Я' {
			sLower += string(r + 32)
		} else {
			sLower += string(r)
		}
	}
	for _, r := range substr {
		if r >= 'A' && r <= 'Z' {
			substrLower += string(r + 32)
		} else if r >= 'А' && r <= 'Я' {
			substrLower += string(r + 32)
		} else {
			substrLower += string(r)
		}
	}
	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		if sLower[i:i+len(substrLower)] == substrLower {
			return true
		}
	}
	return false
}
