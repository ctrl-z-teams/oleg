package websocket

import (
	"context"

	"messager/frontend/internal/transport"
)

type RealtimeClient struct{ handler transport.Handler }

func NewRealtimeClient() *RealtimeClient                      { return &RealtimeClient{} }
func (c *RealtimeClient) Connect(context.Context) error       { return nil }
func (c *RealtimeClient) Disconnect()                         {}
func (c *RealtimeClient) Send(transport.Event) error          { return nil }
func (c *RealtimeClient) Subscribe(handler transport.Handler) { c.handler = handler }
