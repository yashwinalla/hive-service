package model

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type ReportStatus string

const (
	ReportStatusPending     ReportStatus = "pending"
	ReportStatusApproved    ReportStatus = "approved"
	ReportStatusRejected    ReportStatus = "rejected"
	ReportStatusResolved    ReportStatus = "resolved"
	ReportStatusUnderReview ReportStatus = "under_review"
)

type Report struct {
	gorm.Model
	ReporterID       string         `gorm:"not null;uniqueIndex:idx_report_user_post"`
	PostID           uint           `gorm:"not null;index;uniqueIndex:idx_report_user_post"`
	Reason           string         `gorm:"not null"`
	Description      string         `gorm:"type:jsonb"`  // Store rich text content as JSON
	DescriptionMedia pq.StringArray `gorm:"type:text[]"` // Array of uploaded image URLs
	AgreedTC         bool
	ReportStatus     ReportStatus `gorm:"not null;default:'pending'"`
	Post             Post         `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}

type ReportRequest struct {
	PostID      string
	Reason      string
	Description string
	AgreedTC    bool
	ReporterID  string
}
