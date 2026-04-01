package domain

type User struct {
	ID          string
	DisplayName string
	Username    string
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

	runes := []rune(u.DisplayName)
	first := runes[0]
	last := rune(0)
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] != ' ' {
			last = runes[i]
			break
		}
	}
	if last == 0 || first == last {
		return string(first)
	}
	return string([]rune{first, last})
}
