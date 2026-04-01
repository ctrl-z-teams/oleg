package state

import (
	"context"
	"strings"
	"sync"

	"messager/frontend/internal/domain"
	"messager/frontend/internal/services"
)

type ViewState struct {
	Chats          []domain.Chat
	FilteredChats  []domain.Chat
	SelectedChatID string
	SelectedUser   domain.User
	Messages       []domain.Message
	Filter         string
	Error          string
	IsUserInfoOpen bool
}

type Controller struct {
	mu     sync.RWMutex
	svc    services.MessengerService
	state  ViewState
	onSync func(ViewState)
	cancel func()
}

func NewController(svc services.MessengerService) *Controller {
	return &Controller{svc: svc}
}

func (c *Controller) Start(ctx context.Context) error {
	if err := c.refreshChats(ctx); err != nil {
		return err
	}

	if c.state.SelectedChatID != "" {
		if err := c.LoadMessages(ctx, c.state.SelectedChatID); err != nil {
			return err
		}
	}

	updates, cancel := c.svc.SubscribeMessageUpdates(ctx)
	c.cancel = cancel
	go c.consumeUpdates(updates)
	c.emit()
	return nil
}

func (c *Controller) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
}

func (c *Controller) SetOnChange(fn func(ViewState)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onSync = fn
}

func (c *Controller) Snapshot() ViewState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return copyState(c.state)
}

func (c *Controller) SelectChat(ctx context.Context, chatID string) error {
	c.mu.Lock()
	c.state.SelectedChatID = chatID
	for _, chat := range c.state.Chats {
		if chat.ID == chatID {
			c.state.SelectedUser = chat.PrimaryUser
			break
		}
	}
	c.state.IsUserInfoOpen = false
	c.mu.Unlock()
	return c.LoadMessages(ctx, chatID)
}

func (c *Controller) ToggleUserInfoPanel() {
	c.mu.Lock()
	c.state.IsUserInfoOpen = !c.state.IsUserInfoOpen
	c.mu.Unlock()
	c.emit()
}

func (c *Controller) SetFilter(query string) {
	c.mu.Lock()
	c.state.Filter = query
	c.state.FilteredChats = filterChats(c.state.Chats, query)
	c.mu.Unlock()
	c.emit()
}

func (c *Controller) SendMessage(ctx context.Context, text string) error {
	c.mu.RLock()
	chatID := c.state.SelectedChatID
	c.mu.RUnlock()

	if strings.TrimSpace(text) == "" || chatID == "" {
		return nil
	}

	if _, err := c.svc.SendMessage(ctx, chatID, text); err != nil {
		c.setError(err.Error())
		return err
	}

	return c.LoadMessages(ctx, chatID)
}

func (c *Controller) LoadMessages(ctx context.Context, chatID string) error {
	messages, err := c.svc.ListMessages(ctx, chatID)
	if err != nil {
		c.setError(err.Error())
		return err
	}
	c.mu.Lock()
	c.state.Messages = messages
	c.state.Error = ""
	c.mu.Unlock()

	_ = c.refreshChats(ctx)
	c.emit()
	return nil
}

func (c *Controller) consumeUpdates(updates <-chan domain.MessageUpdate) {
	for update := range updates {
		c.mu.RLock()
		selected := c.state.SelectedChatID
		c.mu.RUnlock()
		if update.ChatID != selected {
			continue
		}
		_ = c.LoadMessages(context.Background(), update.ChatID)
	}
}

func (c *Controller) setError(err string) {
	c.mu.Lock()
	c.state.Error = err
	c.mu.Unlock()
	c.emit()
}

func (c *Controller) emit() {
	c.mu.RLock()
	fn := c.onSync
	snapshot := copyState(c.state)
	c.mu.RUnlock()
	if fn != nil {
		fn(snapshot)
	}
}

func filterChats(chats []domain.Chat, query string) []domain.Chat {
	trimmed := strings.TrimSpace(strings.ToLower(query))
	if trimmed == "" {
		out := make([]domain.Chat, len(chats))
		copy(out, chats)
		return out
	}
	filtered := make([]domain.Chat, 0, len(chats))
	for _, chat := range chats {
		if strings.Contains(strings.ToLower(chat.Title), trimmed) {
			filtered = append(filtered, chat)
		}
	}
	return filtered
}

func copyState(in ViewState) ViewState {
	out := in
	out.Chats = append([]domain.Chat(nil), in.Chats...)
	out.FilteredChats = append([]domain.Chat(nil), in.FilteredChats...)
	out.Messages = append([]domain.Message(nil), in.Messages...)
	return out
}

func (c *Controller) refreshChats(ctx context.Context) error {
	chats, err := c.svc.ListChats(ctx)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.state.Chats = chats
	c.state.FilteredChats = filterChats(chats, c.state.Filter)
	if c.state.SelectedChatID == "" && len(chats) > 0 {
		c.state.SelectedChatID = chats[0].ID
	}
	for _, chat := range chats {
		if chat.ID == c.state.SelectedChatID {
			c.state.SelectedUser = chat.PrimaryUser
			break
		}
	}
	c.mu.Unlock()
	return nil
}
