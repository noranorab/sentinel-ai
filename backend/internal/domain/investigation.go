package domain

import "time"

type Evidence struct {
	Source string         `json:"source"`
	Tool   string         `json:"tool"`
	Data   map[string]any `json:"data"`
}

type Report struct {
	Summary  string     `json:"summary"`
	Evidence []Evidence `json:"evidence"`
}

type Incident struct {
	ID        string    `json:"id"`
	Question  string    `json:"question"`
	Report    Report    `json:"report"`
	CreatedAt time.Time `json:"created_at"`
}
