package domain

import "time"

type Post struct {
	ID        string
	Title     string
	Content   string
	FileURL   string
	Archived  bool
	CreatedAt time.Time
	SessionID string
}
