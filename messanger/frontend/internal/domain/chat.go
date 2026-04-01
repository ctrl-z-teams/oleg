package domain

type ChatType string

const (
	ChatTypeDM    ChatType = "dm"
	ChatTypeGroup ChatType = "group"
)

type Chat struct {
	ID           string
	Title        string
	Type         ChatType
	Participants []User
	LastMessage  *Message
	UnreadCount  int
	Pinned       bool
	TypingBy     []string
	OnlineCount  int
}
