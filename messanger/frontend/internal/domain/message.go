package domain

import "time"

type MessageStatus string

const (
	MessageStatusPending MessageStatus = "pending"
	MessageStatusSent    MessageStatus = "sent"
	MessageStatusFailed  MessageStatus = "failed"
	MessageStatusRead    MessageStatus = "read"
)

type ContentType string

const (
	ContentTypeText       ContentType = "text"
	ContentTypeAttachment ContentType = "attachment"
)

type Attachment struct {
	ID   string
	Name string
	URL  string
}

type MessageContent struct {
	Type        ContentType
	Text        string
	Attachments []Attachment
}

type Reaction struct {
	Emoji   string
	UserID  string
	AddedAt time.Time
	Removed bool
}

type Message struct {
	ID        string
	ChatID    string
	SenderID  string
	Content   MessageContent
	Status    MessageStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	ReplyTo   string
	Reactions []Reaction
	Edited    bool
	Deleted   bool
	ErrorText string
}

func (m Message) Preview() string {
	if m.Deleted {
		return "Message deleted"
	}
	if m.Content.Text != "" {
		return m.Content.Text
	}
	if len(m.Content.Attachments) > 0 {
		return "Attachment"
	}
	return ""
}
