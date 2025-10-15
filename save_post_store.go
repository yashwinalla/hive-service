package store

import (
	"context"
	"errors"

	"github.com/hivemindd/hive-service/internal/model"
	"gorm.io/gorm/clause"
)

func (p *PostgresStore) UnsavePost(ctx context.Context, userID string, postID uint) error {
	res := p.db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Unscoped().
		Delete(&model.SavedPost{})

	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return errors.New("saved post not found")
	}

	return nil
}

func (p *PostgresStore) GetSavedPosts(ctx context.Context, userID string, offset, limit int) ([]model.GetSavedPostsResponse, error) {
	var savedPosts []model.GetSavedPostsResponse

	err := p.db.WithContext(ctx).
		Model(&model.SavedPost{}).
		Select("posts.document_id, hives.document_id as hive_id, hives.name as hive_name, posts.title, posts.description, posts.description_media, posts.created_at as posted_at, posts.author_id").
		Joins("LEFT JOIN posts ON saved_posts.post_id = posts.id").
		Joins("LEFT JOIN hives ON posts.hive_id = hives.id").
		Where("saved_posts.user_id = ? AND posts.status = ?", userID, model.PostStatusPublished).
		Order("saved_posts.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&savedPosts).Error

	if err != nil {
		return nil, err
	}

	for i := range savedPosts {
		savedPosts[i].DescriptionMedia, _ = parsePgStringArray(savedPosts[i].DescriptionMediaRaw)
	}

	return savedPosts, nil
}

func (p *PostgresStore) SavePostIfNotExists(ctx context.Context, userID string, postID uint) error {
	savedPost := &model.SavedPost{
		UserID: userID,
		PostID: postID,
	}

	res := p.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "post_id"}},
			DoNothing: true,
		}).
		Create(savedPost)

	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return errors.New("post is already saved")
	}

	return nil
}

func (p *PostgresStore) CheckIfUserSavedPost(ctx context.Context, userID string, postID uint) (bool, error) {
	var count int64
	err := p.db.WithContext(ctx).
		Model(&model.SavedPost{}).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
