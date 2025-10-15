package store

import (
	"context"
	"errors"
	"strings"

	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
)

var ErrHiveMemberExists = errors.New("hive member already exists")

func (p *PostgresStore) CreateHiveMember(ctx context.Context, hiveMember *model.HiveMember) error {
	err := p.db.WithContext(ctx).Create(&hiveMember).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicated key") {
			return errorsx.NewForbiddenError(ErrHiveMemberExists)
		}
		return err
	}
	return nil
}

func (p *PostgresStore) DeleteHiveMember(ctx context.Context, userID string, hiveID uint) error {
	res := p.db.WithContext(ctx).Model(&model.HiveMember{}).Where("user_id = ? AND hive_id = ?", userID, hiveID).Unscoped().Delete(&model.HiveMember{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("no such hive member exists")
	}
	return nil
}

func (p *PostgresStore) DeleteAllHiveMembers(ctx context.Context, hiveID uint) error {
	res := p.db.WithContext(ctx).Model(&model.HiveMember{}).Where("hive_id = ?", hiveID).Delete(&model.HiveMember{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("no hive members exists")
	}
	return nil
}

func (p *PostgresStore) GetHivesIFollow(ctx context.Context, userID string, offset, limit int) ([]model.HiveShortResponse, error) {
	var hives []model.HiveShortResponse
	err := p.db.WithContext(ctx).
		Table("hive_members").
		Select("hives.document_id, hives.name").
		Joins("JOIN hives ON hives.id = hive_members.hive_id").
		Where("hive_members.user_id = ? AND hive_members.deleted_at IS NULL AND hives.deleted_at IS NULL AND (hives.archive_date IS NULL OR hives.archive_date > NOW())", userID).
		Offset(offset).
		Limit(limit).
		Scan(&hives).Error
	if err != nil {
		return nil, err
	}
	return hives, nil
}
