package domain

type Post struct {
	ID        string
	Title     string
	Content   string
	FileURL   string
	Archived  bool
	SessionID string
}
