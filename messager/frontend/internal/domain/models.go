package domain

import "time"

type User struct {
	ID       string
	Username string
	Online   bool
}

type Chat struct {
	ID          string
	Title       string
	UnreadCount int
}

type Message struct {
	ID        string
	ChatID    string
	Sender    User
	Body      string
	CreatedAt time.Time
	Pending   bool
}
