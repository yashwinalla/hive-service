package hive

import (
    "context"
    "errors"
    "testing"

    "github.com/golang/mock/gomock"
    "github.com/hivemindd/hive-service/internal/model"
    "github.com/stretchr/testify/assert"
    "go.uber.org/zap"
)

func TestGetHiveGrpc_Success(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockStore := NewMockAggregateStoreTx(ctrl)
    logger := zap.NewNop()

    service := &HiveClient{
        store:  mockStore,
        logger: logger,
    }

    ctx := context.Background()
    hiveID := "hive1"
    expectedHive := &model.Hive{
        DocumentID:  hiveID,
        Name:        "Test Hive",
        Description: "A test hive",
    }

    mockStore.EXPECT().GetHiveByDocumentID(ctx, hiveID).Return(expectedHive, nil)

    resp, err := service.GetHiveGrpc(ctx, hiveID)
    assert.NoError(t, err)
    assert.Equal(t, expectedHive, resp)
}

func TestGetHiveGrpc_Error(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockStore := NewMockAggregateStoreTx(ctrl)
    logger := zap.NewNop()

    service := &HiveClient{
        store:  mockStore,
        logger: logger,
    }

    ctx := context.Background()
    hiveID := "hive1"
    expectedErr := errors.New("database error")

    mockStore.EXPECT().GetHiveByDocumentID(ctx, hiveID).Return(nil, expectedErr)

    resp, err := service.GetHiveGrpc(ctx, hiveID)
    assert.Error(t, err)
    assert.Nil(t, resp)
    assert.Equal(t, expectedErr, err)
}
