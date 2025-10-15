package model

import (
	"time"

	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type PostStatus string

const (
	PostStatusDraft         PostStatus = "draft"
	PostStatusPublished     PostStatus = "published"
	PostStatusAdminReported PostStatus = "admin_reported"
	PostStatusUserReported  PostStatus = "user_reported"
)

type PostType string

const (
	PostTypePublic           PostType = "public"
	PostTypePrivate          PostType = "private"
	PostTypePrivateHivemindd PostType = "private_hivemindd"
)

type Post struct {
	gorm.Model
	DocumentID       string         `gorm:"unique;not null"`
	PostType         PostType       `gorm:"not null;default:'public'"`
	HiveID           uint           `gorm:"not null;index"`
	Hive             Hive           `gorm:"foreignKey:HiveID;constraint:OnDelete:CASCADE"`
	Title            string         `gorm:"not null"`
	Description      *string        `gorm:"type:jsonb"`  // Store rich text content as JSON
	DescriptionMedia pq.StringArray `gorm:"type:text[]"` // Array of uploaded image URLs
	AllowComment     bool
	AgreedTC         bool
	Status           PostStatus `gorm:"not null;default:'draft'"`
	ScheduledAt      time.Time
	AuthorID         string `gorm:"not null;index"`
	LikeCount        int64  `gorm:"default:0"`
	CommentCount     int64  `gorm:"default:0"`
	Likes            []Like
	Reports          []Report
	Comments         []Comment
}

type Draft struct {
	gorm.Model
	DocumentID       string         `gorm:"unique;not null"`
	PostType         PostType       `gorm:"not null;default:'public'"`
	HiveID           *uint          `gorm:"index"`
	Hive             *Hive          `gorm:"foreignKey:HiveID;constraint:OnDelete:CASCADE"`
	Title            string         `gorm:"not null"`
	Description      *string        `gorm:"type:jsonb"`  // Store rich text content as JSON
	DescriptionMedia pq.StringArray `gorm:"type:text[]"` // Array of uploaded image URLs
	AllowComment     bool
	AgreedTC         bool
	Status           PostStatus `gorm:"not null;default:'draft'"`
	ScheduledAt      time.Time
	AuthorID         string `gorm:"not null;index"`
}

type CreatePostRequest struct {
	PostType     PostType
	PostStatus   PostStatus
	HiveID       string
	Title        string
	Description  *string
	HoneyCombs   []*string
	AllowComment bool
	AgreedTC     bool
	ScheduledAt  *time.Time
	AuthorID     string
}

type GetPostResponse struct {
	ID                  uint `gorm:"column:id"`
	DocumentID          string
	PostType            PostType
	PostStatus          PostStatus `gorm:"column:status"`
	HiveID              string     `gorm:"column:hive_document_id"`
	HiveName            string     `gorm:"column:hive_name"`
	Title               string
	Description         string
	DescriptionMediaRaw string                     `json:"-" gorm:"column:description_media"`
	DescriptionMedia    []string                   `json:"-" gorm:"-"`
	HoneyCombs          []honeycombModel.Honeycomb `gorm:"-"`
	AllowComment        bool
	AgreedTC            bool
	ScheduledAt         time.Time
	AuthorID            string         `gorm:"column:author_id"`
	Author              *ExpertProfile `gorm:"-"`
	IsFollowing         bool           `gorm:"-"`
	IsCreator           bool           `gorm:"-"`
	IsLiked             bool
	IsSaved             bool `gorm:"column:is_saved"`
}

type GetDraftResponse struct {
	ID                  uint `gorm:"column:id"`
	DocumentID          string
	PostType            PostType
	PostStatus          PostStatus `gorm:"column:status"`
	HiveID              *string    `gorm:"column:hive_document_id"`
	HiveName            *string    `gorm:"column:hive_name"`
	Title               string
	Description         string
	DescriptionMediaRaw string                     `json:"-" gorm:"column:description_media"`
	DescriptionMedia    []string                   `json:"-" gorm:"-"`
	HoneyCombs          []honeycombModel.Honeycomb `gorm:"-"`
	AllowComment        bool
	AgreedTC            bool
	ScheduledAt         time.Time
}

type UpdatePostRequest struct {
	Description      *string
	DescriptionMedia []string
	AgreedTC         bool
}

type ListPostsResponse struct {
	ID                  uint `gorm:"column:id"`
	DocumentID          string
	HiveID              string `gorm:"column:hive_document_id"`
	Title               string
	Description         string
	DescriptionMediaRaw string                     `json:"-" gorm:"column:description_media"`
	DescriptionMedia    []string                   `json:"-" gorm:"-"`
	HoneyCombs          []honeycombModel.Honeycomb `gorm:"-"`
	AllowComment        bool
	LikeCount           int64
	CommentCount        int64
	PostedAt            time.Time      `gorm:"column:created_at"`
	AuthorID            string         `gorm:"column:author_id"`
	Author              *ExpertProfile `gorm:"-"`
	IsFollowing         bool
	IsCreator           bool
	IsLiked             bool
	IsSaved             bool   `gorm:"column:is_saved"`
	ShortDescription    string `gorm:"-"`
}

type UpdateDraftRequest struct {
	PostType         *string
	HiveID           string
	HiveDatabaseID   uint
	Title            *string
	Description      *string
	DescriptionMedia []string
	HoneyCombs       []*string
	AllowComment     bool
	AgreedTC         bool
}

type ListDraftsResponse struct {
	DocumentID string    `json:"document_id"`
	Title      string    `json:"title"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DeletePostResponse struct {
	Message string `json:"message"`
}

type HiddenPost struct {
	gorm.Model
	UserID string `gorm:"not null;index;uniqueIndex:idx_hidden_post_user_post"`
	PostID uint   `gorm:"not null;index;uniqueIndex:idx_hidden_post_user_post"`
	Post   Post   `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}

type ExpertProfile struct {
	BasicInfo *BasicInfo `json:"basicInfo"`
}

type BasicInfo struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Username  string `json:"username"`
	Avatar    string `json:"avatar"`
}
