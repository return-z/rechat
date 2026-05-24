package types

import "time"

type Message struct {
	Author  string    `json:"author"`
	Content string    `json:"content"`
	SentTs  time.Time `json:"sentTs"`
}

type Rooms struct {
	Rooms []string `json:"rooms"`
}
