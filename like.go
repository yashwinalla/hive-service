package model

import (
	"gorm.io/gorm"
)

type Like struct {
	gorm.Model
	UserID string `gorm:"not null;uniqueIndex:idx_like_user_post"`
	PostID uint   `gorm:"not null;index;uniqueIndex:idx_like_user_post"`
	Post   Post   `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}

type LikePostResponse struct {
	Message string `json:"message"`
	Liked   bool   `json:"liked"`
}

type UnlikePostResponse struct {
	Message string `json:"message"`
	Liked   bool   `json:"liked"`
}
