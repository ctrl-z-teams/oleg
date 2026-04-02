package state

import (
	"context"
	"sync"

	"messager/frontend/internal/auth"
	"messager/frontend/internal/domain"
	"messager/frontend/internal/services"
)

type ChatListState struct {
	Items   []domain.Chat
	Filter  string
	Loading bool
	Error   string
}

type ChatState struct {
	SelectedChatID string
	Messages       []domain.Message
	Typing         string
	Offline        bool
	Loading        bool
	Error          string
	HasMore        bool
}

type AuthState struct {
	Mode       string
	Session    domain.Session
	Loading    bool
	Error      string
	RememberMe bool
}

type AppState struct {
	Auth     AuthState
	ChatList ChatListState
	Chat     ChatState
	Theme    string
}

type Store struct {
	mu       sync.RWMutex
	state    AppState
	onChange func(AppState)
	authSvc  auth.Service
	sessions *auth.SessionManager
	chatSvc  services.ChatService
}

func NewStore(authSvc auth.Service, sessions *auth.SessionManager, chatSvc services.ChatService) *Store {
	return &Store{authSvc: authSvc, sessions: sessions, chatSvc: chatSvc, state: AppState{Auth: AuthState{Mode: "login"}, Theme: "system", Chat: ChatState{HasMore: true}}}
}

func (s *Store) SetOnChange(fn func(AppState)) { s.mu.Lock(); s.onChange = fn; s.mu.Unlock() }
func (s *Store) Snapshot() AppState            { s.mu.RLock(); defer s.mu.RUnlock(); return s.state }

func (s *Store) emit() {
	s.mu.RLock()
	fn := s.onChange
	st := s.state
	s.mu.RUnlock()
	if fn != nil {
		fn(st)
	}
}

func (s *Store) Bootstrap(ctx context.Context) {
	if session, ok := s.sessions.Restore(ctx); ok {
		s.mu.Lock()
		s.state.Auth.Session = session
		s.mu.Unlock()
		s.LoadChats(ctx)
	}
	s.emit()
}

func (s *Store) Login(ctx context.Context, username, password string, remember bool) {
	s.mu.Lock()
	s.state.Auth.Loading = true
	s.state.Auth.Error = ""
	s.mu.Unlock()
	s.emit()
	session, err := s.authSvc.Login(ctx, username, password, remember)
	s.mu.Lock()
	s.state.Auth.Loading = false
	if err != nil {
		s.state.Auth.Error = err.Error()
		s.mu.Unlock()
		s.emit()
		return
	}
	s.state.Auth.Session = session
	s.state.Auth.RememberMe = remember
	s.state.Auth.Error = ""
	_ = s.sessions.Set(ctx, session)
	s.mu.Unlock()
	go s.LoadChats(ctx)
	s.emit()
}

func (s *Store) Register(ctx context.Context, username, password, displayName string) {
	s.mu.Lock()
	s.state.Auth.Loading = true
	s.state.Auth.Error = ""
	s.mu.Unlock()
	s.emit()

	session, err := s.authSvc.Register(ctx, username, password, displayName)
	s.mu.Lock()
	s.state.Auth.Loading = false
	if err != nil {
		s.state.Auth.Error = err.Error()
		s.mu.Unlock()
		s.emit()
		return
	}
	s.state.Auth.Session = session
	s.state.Auth.RememberMe = true
	s.state.Auth.Error = ""
	_ = s.sessions.Set(ctx, session)
	s.mu.Unlock()
	go s.LoadChats(ctx)
	s.emit()
}

func (s *Store) Logout(ctx context.Context) {
	_ = s.authSvc.Logout(ctx)
	_ = s.sessions.Clear(ctx)
	s.mu.Lock()
	s.state = AppState{Auth: AuthState{Mode: "login"}, Theme: s.state.Theme, Chat: ChatState{HasMore: true}}
	s.mu.Unlock()
	s.emit()
}

func (s *Store) LoadChats(ctx context.Context) {
	s.mu.Lock()
	s.state.ChatList.Loading = true
	filter := s.state.ChatList.Filter
	s.mu.Unlock()
	s.emit()
	chats, err := s.chatSvc.ListChats(ctx, filter)
	s.mu.Lock()
	s.state.ChatList.Loading = false
	if err != nil {
		s.state.ChatList.Error = err.Error()
		s.mu.Unlock()
		s.emit()
		return
	}
	s.state.ChatList.Items = chats
	s.state.ChatList.Error = ""
	if s.state.Chat.SelectedChatID == "" && len(chats) > 0 {
		s.state.Chat.SelectedChatID = chats[0].ID
		go s.LoadMessages(ctx, chats[0].ID, 0, 30)
	}
	s.mu.Unlock()
	s.emit()
}

func (s *Store) SetFilter(ctx context.Context, value string) {
	s.mu.Lock()
	s.state.ChatList.Filter = value
	s.mu.Unlock()
	go s.LoadChats(ctx)
}

func (s *Store) SelectChat(ctx context.Context, chatID string) {
	s.mu.Lock()
	s.state.Chat.SelectedChatID = chatID
	s.mu.Unlock()
	go s.LoadMessages(ctx, chatID, 0, 30)
	s.emit()
}

func (s *Store) LoadMessages(ctx context.Context, chatID string, offset, limit int) {
	s.mu.Lock()
	s.state.Chat.Loading = true
	s.mu.Unlock()
	s.emit()
	msgs, err := s.chatSvc.ListMessages(ctx, chatID, offset, limit)
	s.mu.Lock()
	s.state.Chat.Loading = false
	if err != nil {
		s.state.Chat.Error = err.Error()
		s.mu.Unlock()
		s.emit()
		return
	}
	s.state.Chat.Messages = msgs
	s.state.Chat.HasMore = len(msgs) >= limit
	s.state.Chat.Error = ""
	s.mu.Unlock()
	s.emit()
}

func (s *Store) SetAuthMode(mode string) {
	s.mu.Lock()
	s.state.Auth.Mode = mode
	s.mu.Unlock()
	s.emit()
}

func (s *Store) SendMessage(ctx context.Context, text string) {
	st := s.Snapshot()
	if st.Chat.SelectedChatID == "" || text == "" {
		return
	}
	_, _ = s.chatSvc.SendMessage(ctx, st.Chat.SelectedChatID, st.Auth.Session.User.ID, text, "")
	go s.LoadMessages(ctx, st.Chat.SelectedChatID, 0, 50)
}
