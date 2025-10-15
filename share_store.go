package store

import (
	"context"

	"github.com/hivemindd/hive-service/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (p *PostgresStore) IncrementShareCount(ctx context.Context, userID string, postID uint) error {
	share := model.Share{
		UserID: userID,
		PostID: postID,
		Count:  1,
	}
	return p.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "post_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"count": gorm.Expr("shares.count + 1"),
			}),
		}).
		Create(&share).Error
}
