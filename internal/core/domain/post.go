package domain

type Post struct {
	ID        int
	Title     string
	Content   string
	Archived  bool
	SessionID string
}
