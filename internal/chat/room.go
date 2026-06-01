package chat

type Room struct {
	Name    string
	Members map[string]bool
}

func NewRoom(name string) *Room {

	return &Room{
		Name:    name,
		Members: make(map[string]bool),
	}
}