package model

import (
	"gorm.io/gorm"
)

type HiveOptionalRule struct {
	gorm.Model
	DocumentID  string `gorm:"unique;not null"`
	Name        string `gorm:"not null;unique"`
	Description string `gorm:"not null"`
}

type HiveOptionalRuleSelection struct {
	gorm.Model
	HiveOptionalRuleID uint             `gorm:"not null;index;uniqueIndex:idx_hive_optional_rule"`
	HiveOptionalRule   HiveOptionalRule `gorm:"foreignKey:HiveOptionalRuleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	HiveID             uint             `gorm:"not null;index;uniqueIndex:idx_hive_optional_rule"`
	Hive               Hive             `gorm:"foreignKey:HiveID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type HiveOptionalRuleSelectionRequest struct {
	HiveID  uint
	RuleIDs []uint
}

type HiveOptionalRuleResponse struct {
	DocumentID  string
	Name        string
	Description string
	Selected    *bool
}
