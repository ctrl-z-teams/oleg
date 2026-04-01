package domain

import "time"

type Session struct {
	User         User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	RememberMe   bool
}

func (s Session) Valid(now time.Time) bool {
	return s.AccessToken != "" && now.Before(s.ExpiresAt)
}
