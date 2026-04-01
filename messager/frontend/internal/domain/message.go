package domain

import "time"

type CheckerStatus string

const (
	CheckerPending CheckerStatus = "pending"
	CheckerPassed  CheckerStatus = "passed"
	CheckerFailed  CheckerStatus = "failed"
)

type DeliveryStatus string

const (
	DeliveryPending   DeliveryStatus = "pending"
	DeliverySent      DeliveryStatus = "sent"
	DeliveryDelivered DeliveryStatus = "delivered"
	DeliveryRead      DeliveryStatus = "read"
)

type Message struct {
	ID             string
	ChatID         string
	SenderID       string
	SenderName     string
	Text           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	IsOutgoing     bool
	CheckerStatus  CheckerStatus
	DeliveryStatus DeliveryStatus
	ErrorText      string
}

type MessageUpdate struct {
	ChatID         string
	MessageID      string
	CheckerStatus  CheckerStatus
	DeliveryStatus DeliveryStatus
	ErrorText      string
	UpdatedAt      time.Time
}
