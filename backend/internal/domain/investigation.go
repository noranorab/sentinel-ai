package domain

type Evidence struct {
	Source      string `json:"source"`
	Description string `json:"description"`
}

type Report struct {
	Summary  string     `json:"summary"`
	Evidence []Evidence `json:"evidence"`
}
