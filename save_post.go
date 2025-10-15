package model

import (
	"time"

	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"gorm.io/gorm"
)

type SavedPost struct {
	gorm.Model
	UserID string `gorm:"not null;index;uniqueIndex:idx_saved_post_user_post"`
	PostID uint   `gorm:"not null;index;uniqueIndex:idx_saved_post_user_post"`
	Post   Post   `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}

type GetSavedPostsResponse struct {
	DocumentID          string                     `json:"documentID"`
	HiveID              string                     `json:"hiveID"`
	HiveName            string                     `json:"hiveName"`
	Title               string                     `json:"title"`
	Description         string                     `json:"description"`
	DescriptionMediaRaw string                     `json:"-" gorm:"column:description_media"`
	DescriptionMedia    []string                   `json:"-" gorm:"-"`
	HoneyCombs          []honeycombModel.Honeycomb `json:"honeyCombs" gorm:"-"`
	PostedAt            time.Time                  `json:"postedAt"`
	AuthorID            string                     `json:"authorID"`
	Author              *ExpertProfile             `json:"author" gorm:"-"`
}
