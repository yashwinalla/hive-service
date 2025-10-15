package store

import (
	"context"

	"github.com/hivemindd/hive-service/internal/model"
)

// CreateComment creates a new comment
func (p *PostgresStore) CreateComment(ctx context.Context, comment *model.Comment) error {
	err := p.db.WithContext(ctx).Create(comment).Error
	if err != nil {
		return err
	}
	return nil
}

// GetComments retrieves comments for a post with pagination
func (p *PostgresStore) GetComments(ctx context.Context, postID uint, offset, limit int) ([]model.Comment, error) {
	var comments []model.Comment

	err := p.db.WithContext(ctx).
		Where("post_id = ?", postID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&comments).Error
	if err != nil {
		return nil, err
	}

	return comments, nil
}

func (p *PostgresStore) UpdatePostCommentCount(ctx context.Context, postID uint) error {
	err := p.db.WithContext(ctx).
		Model(&model.Post{}).
		Where("id = ?", postID).
		Update("comment_count", p.db.Raw("comment_count + 1")).
		Error
	if err != nil {
		return err
	}
	return nil
}
