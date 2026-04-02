package grpc

import (
	"context"
	"fmt"
	"io"

	"messager/frontend/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type BackendClient struct {
	conn   *grpc.ClientConn
	client proto.MessengerServiceClient
}

func NewBackendClient(addr string) (*BackendClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to backend: %w", err)
	}

	return &BackendClient{
		conn:   conn,
		client: proto.NewMessengerServiceClient(conn),
	}, nil
}

func (c *BackendClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Auth methods
func (c *BackendClient) Register(ctx context.Context, username, email, password string) (*proto.AuthResponse, error) {
	req := &proto.RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
	}

	resp, err := c.client.Register(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("register failed: %w", err)
	}

	return resp, nil
}

func (c *BackendClient) Login(ctx context.Context, username, password string) (*proto.AuthResponse, error) {
	req := &proto.LoginRequest{
		Username: username,
		Password: password,
	}

	resp, err := c.client.Login(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	return resp, nil
}

// User methods
func (c *BackendClient) GetUser(ctx context.Context, accessToken, userID string) (*proto.User, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.GetUserRequest{
		UserId: userID,
	}

	resp, err := c.client.GetUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get user failed: %w", err)
	}

	return resp, nil
}

func (c *BackendClient) SearchUsers(ctx context.Context, accessToken, query string, limit int32) (*proto.SearchUsersResponse, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.SearchUsersRequest{
		Query: query,
		Limit: limit,
	}

	resp, err := c.client.SearchUsers(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("search users failed: %w", err)
	}

	return resp, nil
}

// Conversation methods
func (c *BackendClient) GetConversations(ctx context.Context, accessToken string, limit, offset int32) (*proto.GetConversationsResponse, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.GetConversationsRequest{
		Limit:  limit,
		Offset: offset,
	}

	resp, err := c.client.GetConversations(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get conversations failed: %w", err)
	}

	return resp, nil
}

func (c *BackendClient) GetConversation(ctx context.Context, accessToken, conversationID string) (*proto.Conversation, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.GetConversationRequest{
		ConversationId: conversationID,
	}

	resp, err := c.client.GetConversation(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get conversation failed: %w", err)
	}

	return resp, nil
}

// Message methods
func (c *BackendClient) SendMessage(ctx context.Context, accessToken, recipientID, textContent, checkerJWT string) (*proto.Message, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.SendMessageRequest{
		RecipientId: recipientID,
		TextContent: textContent,
		CheckerJwt:  checkerJWT,
	}

	resp, err := c.client.SendMessage(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("send message failed: %w", err)
	}

	return resp, nil
}

func (c *BackendClient) GetMessages(ctx context.Context, accessToken, conversationID string, limit int32, beforeTimestamp int64) (*proto.GetMessagesResponse, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.GetMessagesRequest{
		ConversationId:  conversationID,
		Limit:           limit,
		BeforeTimestamp: beforeTimestamp,
	}

	resp, err := c.client.GetMessages(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get messages failed: %w", err)
	}

	return resp, nil
}

// Profile methods
func (c *BackendClient) UpdateProfile(ctx context.Context, accessToken, displayName, bio string) (*proto.User, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.UpdateProfileRequest{
		DisplayName: displayName,
		Bio:         bio,
	}

	resp, err := c.client.UpdateProfile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("update profile failed: %w", err)
	}

	return resp, nil
}

func (c *BackendClient) UploadAvatar(ctx context.Context, accessToken, filename string, fileSize int64, data io.Reader) (string, error) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	stream, err := c.client.UploadAvatar(ctx)
	if err != nil {
		return "", fmt.Errorf("upload avatar stream failed: %w", err)
	}

	// Send metadata
	err = stream.Send(&proto.UploadAvatarRequest{
		Data: &proto.UploadAvatarRequest_Metadata{
			Metadata: &proto.AvatarMetadata{
				Filename: filename,
				FileSize: fileSize,
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("send avatar metadata failed: %w", err)
	}

	// Send chunks
	buf := make([]byte, 64*1024) // 64KB chunks
	for {
		n, err := data.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read avatar data failed: %w", err)
		}

		err = stream.Send(&proto.UploadAvatarRequest{
			Data: &proto.UploadAvatarRequest_Chunk{
				Chunk: buf[:n],
			},
		})
		if err != nil {
			return "", fmt.Errorf("send avatar chunk failed: %w", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return "", fmt.Errorf("close avatar stream failed: %w", err)
	}

	return resp.AvatarUrl, nil
}
