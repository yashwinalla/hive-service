package store

import (
	"context"
	"errors"
	"strings"

	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/lib/pq"
)

var ErrHiveNameExists = errors.New("hive with this name already exists")
var ErrNoSuchHiveExists = errors.New("no such hive exists")

func (p *PostgresStore) CreateHive(ctx context.Context, hive *model.Hive) (uint, error) {
	err := p.db.WithContext(ctx).Create(hive).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicated key") {
			return 0, errorsx.NewBadRequestError(ErrHiveNameExists)
		}
		return 0, err
	}
	return hive.ID, nil
}

func (p *PostgresStore) GetNewHives(ctx context.Context) ([]model.HiveShortResponse, error) {
	var hives []model.HiveShortResponse
	err := p.db.WithContext(ctx).
		Model(&model.Hive{}).
		Where("archive_date IS NULL OR archive_date > NOW() AND deleted_at IS NULL").
		Order("created_at DESC").
		Limit(10).
		Scan(&hives).
		Error
	if err != nil {
		return nil, err
	}
	return hives, nil
}

func (p *PostgresStore) GetHive(ctx context.Context, hiveID string, userID *string) (*model.GetHiveResponse, error) {

	var res model.GetHiveResponse
	err := p.db.WithContext(ctx).
		Model(&model.Hive{}).
		Select("hives.*, COALESCE(resources_media, '{}') as resources_media, COUNT(hive_members.id) as total_members").
		Joins("LEFT JOIN hive_members ON hive_members.hive_id = hives.id AND hive_members.deleted_at IS NULL").
		Where("hives.document_id = ?", hiveID).
		Group("hives.id").
		Scan(&res).Error
	if err != nil {
		return nil, err
	}
	if res.DocumentID == "" {
		return nil, errorsx.NewNotFoundError(ErrNoSuchHiveExists)
	}
	res.ResourcesMedia, _ = parsePgStringArray(res.ResourcesMediaRaw)

	// Fetch optional rules with selected flag for this hive
	var optionalRules []model.HiveOptionalRuleResponse
	err = p.db.WithContext(ctx).
		Table("hive_optional_rules AS hor").
		Select("hor.document_id, hor.name, hor.description, CASE WHEN hors.id IS NULL THEN false ELSE true END AS selected").
		Joins("LEFT JOIN hive_optional_rule_selections hors ON hors.hive_optional_rule_id = hor.id AND hors.hive_id = ? AND hors.deleted_at IS NULL", res.ID).
		Scan(&optionalRules).Error
	if err != nil {
		return nil, err
	}
	res.OptionalRules = optionalRules

	if userID != nil && *userID != "" {
		var count int64
		err := p.db.WithContext(ctx).
			Model(&model.HiveMember{}).
			Where("user_id = ? AND hive_id = ?", *userID, res.ID).
			Count(&count).Error
		if err == nil && count > 0 {
			res.IsFollowing = true
		}
	}

	return &res, nil
}

func parsePgStringArray(pgArray string) ([]string, error) {
	trimmed := strings.Trim(pgArray, "{}")
	if trimmed == "" {
		return []string{}, nil
	}
	parts := strings.Split(trimmed, ",")
	for i, v := range parts {
		parts[i] = strings.Trim(v, `"`)
	}
	return parts, nil
}

func (p *PostgresStore) GetHiveByDocumentID(ctx context.Context, hiveDocumentID string) (*model.Hive, error) {
	var hive model.Hive
	err := p.db.WithContext(ctx).Model(&model.Hive{}).Where("document_id = ?", hiveDocumentID).First(&hive).Error
	if err != nil {
		return nil, err
	}
	if hive.ID == 0 {
		return nil, ErrNoSuchHiveExists
	}
	return &hive, nil
}

func (p *PostgresStore) GetHiveByID(ctx context.Context, hiveID uint) (*model.Hive, error) {
	var hive model.Hive
	err := p.db.WithContext(ctx).Model(&model.Hive{}).Where("id = ?", hiveID).Find(&hive).Error
	if err != nil {
		return nil, err
	}
	if hive.ID == 0 {
		return nil, ErrNoSuchHiveExists
	}
	return &hive, nil
}

func (p *PostgresStore) DeleteHive(ctx context.Context, hiveID uint) error {
	res := p.db.WithContext(ctx).Model(&model.Hive{}).Where("id = ?", hiveID).Delete(&model.Hive{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNoSuchHiveExists
	}
	return nil
}

func (p *PostgresStore) UpdateHive(ctx context.Context, id uint, args *model.UpdateHiveRequest) error {
	cols := map[string]interface{}{}
	if args.Name != nil {
		cols["name"] = *args.Name
	}
	if args.Description != nil {
		cols["description"] = *args.Description
	}
	if args.Status != nil {
		cols["status"] = *args.Status
	}
	if args.ProfileImagePath != nil {
		cols["profile_image_path"] = *args.ProfileImagePath
	}
	if args.CoverImagePath != nil {
		cols["cover_image_path"] = *args.CoverImagePath
	}
	if args.GradientBackgroundColors != nil {
		cols["gradient_background_colors"] = pq.StringArray(*args.GradientBackgroundColors)
	}
	if args.Rules != nil {
		cols["rules"] = *args.Rules
	}
	if args.Resources != nil {
		cols["resources"] = *args.Resources
	}
	if len(args.ResourcesMedia) > 0 {
		cols["resources_media"] = pq.StringArray(args.ResourcesMedia)
	}
	if args.ArchiveDate != nil {
		cols["archive_date"] = *args.ArchiveDate
	}
	res := p.db.WithContext(ctx).Model(&model.Hive{}).Where("id = ?", id).Updates(cols)
	if res.Error != nil {
		if strings.Contains(res.Error.Error(), "duplicated key") {
			return errorsx.NewBadRequestError(ErrHiveNameExists)
		}
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return ErrNoSuchHiveExists
	}
	return nil
}

func (p *PostgresStore) SearchHives(ctx context.Context, q *string, offset, limit int) ([]model.Hive, error) {
	var hives []model.Hive

	db := p.db.WithContext(ctx).Model(&model.Hive{})

	if q != nil && *q != "" {
		db = db.Where("name ILIKE ?", "%"+*q+"%")
	}

	db = db.Offset(offset).Limit(limit)

	if err := db.Find(&hives).Error; err != nil {
		return nil, err
	}
	return hives, nil
}
