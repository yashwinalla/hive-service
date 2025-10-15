package model

import "gorm.io/gorm"

type HiveMember struct {
	gorm.Model
	UserID string `gorm:"not null;uniqueIndex:idx_user_hive"`
	HiveID uint   `gorm:"not null;index;uniqueIndex:idx_user_hive"`
	Hive   Hive   `gorm:"foreignKey:HiveID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
