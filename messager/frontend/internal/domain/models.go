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

type DeliveryStage int

const (
	DeliveryStageNew DeliveryStage = iota
	DeliveryStageCheckerDelivered
	DeliveryStageCheckerApproved
	DeliveryStageContactSent
	DeliveryStageContactRead
)

type MessageDelivery struct {
	Stage         DeliveryStage
	CheckerDenied bool
	ErrorText     string
}

type Message struct {
	ID        string
	ChatID    string
	Sender    User
	Body      string
	CreatedAt time.Time
	Delivery  MessageDelivery
	Pending   bool
}
