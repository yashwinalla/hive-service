package model

import (
	"time"

	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	UserID  string         `gorm:"not null;index"`
	PostID  uint           `gorm:"not null;index"`
	Comment string         `gorm:"not null"`
	Post    Post           `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
	Author  *ExpertProfile `gorm:"-"`
}

type CreateCommentRequest struct {
	Comment string `json:"comment"`
}

type CommentResponse struct {
	UserId    string    `json:"user_id"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
	FirstName *string   `json:"firstName,omitempty"`
	LastName  *string   `json:"lastName,omitempty"`
	Username  *string   `json:"username,omitempty"`
	Avatar    *string   `json:"avatar,omitempty"`
}

type GetCommentsResponse []CommentResponse
