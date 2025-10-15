package hive

import (
	"context"

	"github.com/hivemindd/hive-service/internal/model"
	"go.uber.org/zap"
)

func (u *HiveClient) GetHiveGrpc(ctx context.Context, hiveID string) (*model.Hive, error) {
	hiveResp, err := u.store.GetHiveByDocumentID(ctx, hiveID)
	if err != nil {
		u.logger.Error("failed to get hive in GetHiveGrpc", zap.Error(err), zap.String("documentID", hiveID))
		return nil, err
	}
	return hiveResp, nil
}
