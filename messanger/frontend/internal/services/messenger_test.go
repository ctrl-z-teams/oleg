package services

import (
	"context"
	"testing"

	"messager/frontend/internal/repository/memory"
	mocktransport "messager/frontend/internal/transport/mock"
)

func TestSendMessage(t *testing.T) {
	storage := memory.NewStorage()
	svc := NewService(storage, mocktransport.NewRealtimeClient())
	msg, err := svc.SendMessage(context.Background(), "chat-1", "me", "hi", "")
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if msg.Status == "" {
		t.Fatal("expected status")
	}
	msgs, err := svc.ListMessages(context.Background(), "chat-1", 0, 100)
	if err != nil || len(msgs) == 0 {
		t.Fatalf("messages not stored: %v", err)
	}
}
