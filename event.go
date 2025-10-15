package model

type PostEventType string

const (
	PostTypeHive PostEventType = "hive_post"
)

type PostEvent struct {
	PostType        PostEventType `json:"postType"`
	PostVisibility  PostType      `json:"postVisibility"`
	PostID          string        `json:"postID"`
	AuthorID        string        `json:"authorID"`
	HiveID          *string       `json:"hiveID"`
	PostTitle       string        `json:"postTitle"`
	PostDescription string        `json:"postDescription"`
	Honeycombs      []string      `json:"honeycombs"`
}

type PostInteractionEvent struct {
	PostType PostEventType `json:"postType"`
	PostID   string        `json:"postID"`
	UserID   string        `json:"userID"`
	AuthorID string        `json:"authorID"`
}
