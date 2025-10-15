package model

import (
	"mime/multipart"
	"time"

	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Status string

const (
	StatusPublic  Status = "public"
	StatusPrivate Status = "private"
)

type Hive struct {
	gorm.Model
	DocumentID               string `gorm:"unique;not null"`
	Name                     string `gorm:"not null;unique"`
	Description              string `gorm:"not null"`
	Status                   Status `gorm:"not null"`
	ProfileImagePath         *string
	CoverImagePath           *string
	GradientBackgroundColors pq.StringArray `gorm:"type:text[];column:gradient_background_colors"`
	MandatoryRulesAccepted   bool           // TODO: default this to false and make it not null
	Rules                    *string
	Resources                *string        `gorm:"type:jsonb"`  // Store rich text content as JSON
	ResourcesMedia           pq.StringArray `gorm:"type:text[]"` // Array of uploaded image URLs
	CreatedBy                string         `gorm:"not null"`
	ArchiveDate              *time.Time
}

type CreateHiveRequest struct {
	Name                   string
	Description            string
	Status                 Status
	ProfileImage           *multipart.FileHeader
	CoverImage             *multipart.FileHeader
	MandatoryRulesAccepted bool
	Rules                  *string
	Resources              *string
	CreatedBy              string
	Honeycombs             []string
	OptionalRules          []string
	ArchiveDate            *time.Time
}

type Duration string

const (
	DurationDays   Duration = "days"
	DurationWeeks  Duration = "weeks"
	DurationMonths Duration = "months"
	DurationYears  Duration = "years"
)

type HiveResponse struct {
	DocumentID               string
	Name                     string
	Description              string
	Status                   Status
	ProfileImageURL          string
	CoverImageURL            string
	GradientBackgroundColors []string
	MandatoryRulesAccepted   bool
	OptionalRules            []HiveOptionalRuleResponse `gorm:"-"`
	Rules                    string
	Resources                map[string]interface{}
	CreatedAt                time.Time
	TotalMembers             int64
	IsFollowing              bool
	Honeycombs               []honeycombModel.Honeycomb
	IsCreator                bool
	AutoArchiveAfter         *int64
	AutoArchiveDuration      *Duration
}

type UpdateHiveRequest struct {
	Name                     *string
	Description              *string
	Status                   *Status
	ProfileImage             *multipart.FileHeader
	CoverImage               *multipart.FileHeader
	ProfileImagePath         *string
	CoverImagePath           *string
	GradientBackgroundColors *[]string
	OptionalRules            *[]string
	Rules                    *string
	Resources                *string
	ResourcesMedia           pq.StringArray
	Honeycombs               *[]string
	ArchiveDate              *time.Time
}

type GetHiveResponse struct {
	ID                       uint
	DocumentID               string
	Name                     string
	Description              string
	Status                   Status
	ProfileImagePath         *string
	CoverImagePath           *string
	GradientBackgroundColors pq.StringArray `gorm:"type:text[];column:gradient_background_colors"`
	MandatoryRulesAccepted   bool
	OptionalRules            []HiveOptionalRuleResponse `gorm:"-"`
	Rules                    *string
	Resources                *string
	ResourcesMediaRaw        string   `json:"-" gorm:"column:resources_media"`
	ResourcesMedia           []string `gorm:"-"`
	CreatedBy                string
	TotalMembers             int64
	CreatedAt                time.Time
	IsFollowing              bool
	ArchiveDate              *time.Time
}

type HiveShortResponse struct {
	DocumentID string
	Name       string
}

type HiveEvent struct {
	HiveID   string `json:"hiveID"`
	HiveName string `json:"hiveName"`
}
