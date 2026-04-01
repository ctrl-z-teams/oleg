package domain

type Chat struct {
	ID             string
	Title          string
	Subtitle       string
	UnreadCount    int
	ParticipantIDs []string
	PrimaryUser    User
}
