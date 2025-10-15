package store

import (
	"context"

	"github.com/hivemindd/hive-service/internal/model"
	"gorm.io/gorm/clause"
)

func (p *PostgresStore) GetValidOptionalRuleIDs(ctx context.Context, optionalRules []string) ([]uint, error) {
	var ids []uint
	if err := p.db.WithContext(ctx).
		Model(&model.HiveOptionalRule{}).
		Where("document_id IN ?", optionalRules).
		Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (p *PostgresStore) CreateHiveOptionalRuleSelection(ctx context.Context, args *model.HiveOptionalRuleSelectionRequest) error {
	selections := make([]model.HiveOptionalRuleSelection, len(args.RuleIDs))
	for i, id := range args.RuleIDs {
		selections[i] = model.HiveOptionalRuleSelection{
			HiveID:             args.HiveID,
			HiveOptionalRuleID: id,
		}
	}
	return p.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&selections).Error
}

func (p *PostgresStore) DeleteAllHiveOptionalRuleSelection(ctx context.Context, hiveID uint) error {
	return p.db.WithContext(ctx).
		Where("hive_id = ?", hiveID).
		Unscoped().
		Delete(&model.HiveOptionalRuleSelection{}).Error
}

func (p *PostgresStore) GetHiveOptionalRules(ctx context.Context) ([]model.HiveOptionalRule, error) {
	var hiveOptionalRules []model.HiveOptionalRule
	if err := p.db.WithContext(ctx).
		Model(&model.HiveOptionalRule{}).
		Find(&hiveOptionalRules).Error; err != nil {
		return nil, err
	}
	return hiveOptionalRules, nil
}
