package mock

import (
	"context"
	"sync"
	"time"

	"messager/frontend/internal/transport"
)

type RealtimeClient struct {
	mu        sync.Mutex
	handlers  []transport.Handler
	connected bool
	seen      map[string]struct{}
	stop      chan struct{}
}

func NewRealtimeClient() *RealtimeClient { return &RealtimeClient{seen: map[string]struct{}{}} }

func (c *RealtimeClient) Connect(ctx context.Context) error {
	c.mu.Lock()
	if c.connected {
		c.mu.Unlock()
		return nil
	}
	c.connected = true
	c.stop = make(chan struct{})
	c.mu.Unlock()
	go c.heartbeat(ctx)
	return nil
}

func (c *RealtimeClient) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.connected {
		close(c.stop)
	}
	c.connected = false
}

func (c *RealtimeClient) Send(event transport.Event) error { c.dispatch(event); return nil }
func (c *RealtimeClient) Subscribe(handler transport.Handler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers = append(c.handlers, handler)
}

func (c *RealtimeClient) heartbeat(ctx context.Context) {
	backoff := 100 * time.Millisecond
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-time.After(5 * time.Second):
			c.dispatch(transport.Event{ID: time.Now().Format(time.RFC3339Nano), Type: "presence", Body: map[string]string{"status": "online"}})
			if backoff < time.Second {
				backoff *= 2
			}
		}
	}
}

func (c *RealtimeClient) dispatch(event transport.Event) {
	c.mu.Lock()
	if _, ok := c.seen[event.ID]; ok {
		c.mu.Unlock()
		return
	}
	c.seen[event.ID] = struct{}{}
	handlers := append([]transport.Handler(nil), c.handlers...)
	c.mu.Unlock()
	for _, h := range handlers {
		h(event)
	}
}
