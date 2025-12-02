package domain

import "database/sql"

type Task struct {
	ID     int
	Status string
}

type Link struct {
	ID       int
	TaskID   int
	URL      string
	Status   string
	HTTPCode sql.NullInt32
}
