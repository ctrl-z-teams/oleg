package transport

import "context"

type Event struct {
	ID     string
	Type   string
	ChatID string
	Body   map[string]string
}

type Handler func(Event)

type RealtimeClient interface {
	Connect(ctx context.Context) error
	Disconnect()
	Send(event Event) error
	Subscribe(handler Handler)
}
