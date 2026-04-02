package grpc

import (
	"context"
	"fmt"
	"time"

	"messager/frontend/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type CheckerClient struct {
	conn   *grpc.ClientConn
	client proto.CheckerClient
}

func NewCheckerClient(addr string) (*CheckerClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to checker: %w", err)
	}

	return &CheckerClient{
		conn:   conn,
		client: proto.NewCheckerClient(conn),
	}, nil
}

func (c *CheckerClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *CheckerClient) CheckMessage(ctx context.Context, userJWT, senderID, recipientID, text string) (*proto.CheckMsgResponse, error) {
	// Add JWT to metadata for authorization
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + userJWT,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	req := &proto.CheckMsgRequest{
		SenderId:    senderID,
		RecipientId: recipientID,
		Content: &proto.Msg{
			Text: text,
		},
		Timestamp: time.Now().Unix(),
	}

	resp, err := c.client.CheckMsg(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("checker RPC failed: %w", err)
	}

	return resp, nil
}
