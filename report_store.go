package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/hivemindd/hive-service/internal/model"
)

func (p *PostgresStore) CreateReport(ctx context.Context, report *model.Report) error {
	err := p.db.WithContext(ctx).Create(report).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicated key not allowed") ||
			strings.Contains(err.Error(), "idx_report_user_post") {
			return fmt.Errorf("post already reported by this user")
		}
		return err
	}
	return nil
}
