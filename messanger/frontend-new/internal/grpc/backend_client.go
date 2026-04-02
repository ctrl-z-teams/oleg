package grpc

import (
	"context"
	"frontend-new/internal/models"
	pb "frontend-new/proto"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type BackendClient struct {
	conn   *grpc.ClientConn
	client pb.MessengerServiceClient
}

func NewBackendClient(addr string) (*BackendClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &BackendClient{
		conn:   conn,
		client: pb.NewMessengerServiceClient(conn),
	}, nil
}

func (c *BackendClient) Close() error {
	return c.conn.Close()
}

func (c *BackendClient) Register(ctx context.Context, username, email, password string) (*models.AuthResponse, error) {
	resp, err := c.client.Register(ctx, &pb.RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		AccessToken: resp.AccessToken,
		User: &models.User{
			ID:          resp.User.Id,
			Username:    resp.User.Username,
			Email:       resp.User.Email,
			DisplayName: resp.User.DisplayName,
			Bio:         resp.User.Bio,
			AvatarURL:   resp.User.AvatarUrl,
			CreatedAt:   resp.User.CreatedAt,
		},
	}, nil
}

func (c *BackendClient) Login(ctx context.Context, username, password string) (*models.AuthResponse, error) {
	resp, err := c.client.Login(ctx, &pb.LoginRequest{
		Username: username,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		AccessToken: resp.AccessToken,
		User: &models.User{
			ID:          resp.User.Id,
			Username:    resp.User.Username,
			Email:       resp.User.Email,
			DisplayName: resp.User.DisplayName,
			Bio:         resp.User.Bio,
			AvatarURL:   resp.User.AvatarUrl,
			CreatedAt:   resp.User.CreatedAt,
		},
	}, nil
}

func (c *BackendClient) SendMessage(ctx context.Context, token, recipientID, textContent, checkerJWT string) (*models.Message, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

	resp, err := c.client.SendMessage(ctx, &pb.SendMessageRequest{
		RecipientId: recipientID,
		TextContent: textContent,
		CheckerJwt:  checkerJWT,
	})
	if err != nil {
		return nil, err
	}

	return &models.Message{
		ID:             resp.Id,
		ConversationID: resp.ConversationId,
		SenderID:       resp.SenderId,
		ContentType:    resp.ContentType,
		TextContent:    resp.TextContent,
		FileName:       resp.FileName,
		FileURL:        resp.FileUrl,
		FileSize:       resp.FileSize,
		CheckerComment: resp.CheckerComment,
		CreatedAt:      resp.CreatedAt,
	}, nil
}

func (c *BackendClient) GetConversations(ctx context.Context, token string, limit, offset int32) ([]*models.Conversation, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

	resp, err := c.client.GetConversations(ctx, &pb.GetConversationsRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	conversations := make([]*models.Conversation, 0, len(resp.Conversations))
	for _, conv := range resp.Conversations {
		participants := make([]*models.User, 0, len(conv.Participants))
		for _, p := range conv.Participants {
			participants = append(participants, &models.User{
				ID:          p.Id,
				Username:    p.Username,
				Email:       p.Email,
				DisplayName: p.DisplayName,
				Bio:         p.Bio,
				AvatarURL:   p.AvatarUrl,
				CreatedAt:   p.CreatedAt,
			})
		}

		var lastMsg *models.Message
		if conv.LastMessage != nil {
			lastMsg = &models.Message{
				ID:             conv.LastMessage.Id,
				ConversationID: conv.LastMessage.ConversationId,
				SenderID:       conv.LastMessage.SenderId,
				ContentType:    conv.LastMessage.ContentType,
				TextContent:    conv.LastMessage.TextContent,
				CheckerComment: conv.LastMessage.CheckerComment,
				CreatedAt:      conv.LastMessage.CreatedAt,
			}
		}

		conversations = append(conversations, &models.Conversation{
			ID:           conv.Id,
			Participants: participants,
			LastMessage:  lastMsg,
			CreatedAt:    conv.CreatedAt,
			UpdatedAt:    conv.UpdatedAt,
		})
	}

	return conversations, nil
}

func (c *BackendClient) GetMessages(ctx context.Context, token, conversationID string, limit int32) ([]*models.Message, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

	resp, err := c.client.GetMessages(ctx, &pb.GetMessagesRequest{
		ConversationId:  conversationID,
		Limit:           limit,
		BeforeTimestamp: time.Now().Unix(),
	})
	if err != nil {
		return nil, err
	}

	messages := make([]*models.Message, 0, len(resp.Messages))
	for _, msg := range resp.Messages {
		messages = append(messages, &models.Message{
			ID:             msg.Id,
			ConversationID: msg.ConversationId,
			SenderID:       msg.SenderId,
			ContentType:    msg.ContentType,
			TextContent:    msg.TextContent,
			FileName:       msg.FileName,
			FileURL:        msg.FileUrl,
			FileSize:       msg.FileSize,
			CheckerComment: msg.CheckerComment,
			CreatedAt:      msg.CreatedAt,
		})
	}

	return messages, nil
}

func (c *BackendClient) SearchUsers(ctx context.Context, token, query string, limit int32) ([]*models.User, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

	resp, err := c.client.SearchUsers(ctx, &pb.SearchUsersRequest{
		Query: query,
		Limit: limit,
	})
	if err != nil {
		return nil, err
	}

	users := make([]*models.User, 0, len(resp.Users))
	for _, u := range resp.Users {
		users = append(users, &models.User{
			ID:          u.Id,
			Username:    u.Username,
			Email:       u.Email,
			DisplayName: u.DisplayName,
			Bio:         u.Bio,
			AvatarURL:   u.AvatarUrl,
			CreatedAt:   u.CreatedAt,
		})
	}

	return users, nil
}
