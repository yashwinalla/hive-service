package model

import (
	"gorm.io/gorm"
)

type Share struct {
	gorm.Model
	UserID string `gorm:"not null;uniqueIndex:idx_share_user_post"`
	PostID uint   `gorm:"not null;index;uniqueIndex:idx_share_user_post"`
	Count  int    `gorm:"not null;default:1"`
	Post   Post   `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}
