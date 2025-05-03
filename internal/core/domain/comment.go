package domain

import "time"

type Comment struct {
	CommentID string
	ParentID  *string
	PostID    string
	SessionID string
	FileURL   string
	Content   string
	CreatedAt time.Time
}

type AddCommentRequest struct {
	PostID   string
	ParentID string
	Content  string
	FileData []byte
	FileType string
}

// func (c *Comment) GetParent() string {
// 	if c.ParentID == nil {
// 		return ""
// 	}
// 	return *c.ParentID
// }
