package domain

type User struct {
	ID          string
	DisplayName string
	Username    string
	Email       string
	Bio         string
	AvatarURL   string
	About       string
	Status      string
}

func (u User) Initials() string {
	if u.DisplayName == "" {
		if u.Username == "" {
			return "?"
		}
		return string([]rune(u.Username)[0])
	}
	r := []rune(u.DisplayName)
	return string(r[0])
}
