package domain

type Evidence struct {
	Source      string
	Description string
}

type Report struct {
	Summary  string
	Evidence []Evidence
}
