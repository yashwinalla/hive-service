package store

import (
	"context"
	"errors"

	"github.com/hivemindd/hive-service/internal/model"
	"gorm.io/gorm"
)

func (p *PostgresStore) CreateLike(ctx context.Context, like *model.Like) error {
	return p.db.WithContext(ctx).Create(like).Error
}

func (p *PostgresStore) DeleteLike(ctx context.Context, userID string, postID uint) error {
	res := p.db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Unscoped().
		Delete(&model.Like{})
	if res.Error != nil {
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return errors.New("like record not found")
	}
	return nil
}

func (p *PostgresStore) IncrementPostLikeCount(ctx context.Context, postID uint) error {
	return p.db.WithContext(ctx).
		Model(&model.Post{}).
		Where("id = ?", postID).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).Error
}

func (p *PostgresStore) DecrementPostLikeCount(ctx context.Context, postID uint) error {
	return p.db.WithContext(ctx).
		Model(&model.Post{}).
		Where("id = ?", postID).
		UpdateColumn("like_count", gorm.Expr("like_count - ?", 1)).Error
}

func (p *PostgresStore) CheckIfUserLikedPost(ctx context.Context, userID string, postID uint) (bool, error) {
	var count int64
	err := p.db.WithContext(ctx).
		Model(&model.Like{}).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
