package grpc

import (
	"context"
	pb "frontend-new/proto"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type CheckerClient struct {
	conn   *grpc.ClientConn
	client pb.CheckerClient
}

func NewCheckerClient(addr string) (*CheckerClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &CheckerClient{
		conn:   conn,
		client: pb.NewCheckerClient(conn),
	}, nil
}

func (c *CheckerClient) Close() error {
	return c.conn.Close()
}

func (c *CheckerClient) CheckMessage(ctx context.Context, token, senderID, recipientID, text string) (string, string, pb.ValidationStatus, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

	resp, err := c.client.CheckMsg(ctx, &pb.CheckMsgRequest{
		SenderId:    senderID,
		RecipientId: recipientID,
		Content: &pb.Msg{
			Text: text,
		},
		Timestamp: time.Now().Unix(),
	})
	if err != nil {
		return "", "", pb.ValidationStatus_VALIDATION_UNKNOWN, err
	}

	return resp.SignedToken, resp.Comment, resp.Status, nil
}
