package hive

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestJoinHive_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 42}}, nil)
	mockStore.EXPECT().CreateHiveMember(ctx, &model.HiveMember{UserID: "user1", HiveID: 42}).Return(nil)

	err := client.JoinHive(ctx, "hive1", "user1")
	assert.NoError(t, err)
}

func TestJoinHive_GetHiveByDocumentID_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	expectedErr := errors.New("not found")
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(nil, expectedErr)

	err := client.JoinHive(ctx, "hive1", "user1")
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestJoinHive_CreateHiveMember_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 42}}, nil)
	expectedErr := errors.New("create member error")
	mockStore.EXPECT().CreateHiveMember(ctx, &model.HiveMember{UserID: "user1", HiveID: 42}).Return(expectedErr)

	err := client.JoinHive(ctx, "hive1", "user1")
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestLeaveHive_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 42}}, nil)
	mockStore.EXPECT().DeleteHiveMember(ctx, "user1", uint(42)).Return(nil)

	err := client.LeaveHive(ctx, "hive1", "user1")
	assert.NoError(t, err)
}

func TestLeaveHive_GetHiveByDocumentID_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	expectedErr := errors.New("not found")
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(nil, expectedErr)

	err := client.LeaveHive(ctx, "hive1", "user1")
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestLeaveHive_DeleteHiveMember_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 42}}, nil)
	expectedErr := errors.New("delete member error")
	mockStore.EXPECT().DeleteHiveMember(ctx, "user1", uint(42)).Return(expectedErr)

	err := client.LeaveHive(ctx, "hive1", "user1")
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestGetHivesIFollow_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	expected := []model.HiveShortResponse{
		{DocumentID: "doc1", Name: "Hive 1"},
		{DocumentID: "doc2", Name: "Hive 2"},
	}
	offset, limit := 0, 10
	mockStore.EXPECT().GetHivesIFollow(ctx, "user1", offset, limit).Return(expected, nil)

	hives, err := client.GetHivesIFollow(ctx, "user1", offset, limit)
	assert.NoError(t, err)
	assert.Equal(t, expected, hives)
}

func TestGetHivesIFollow_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	offset, limit := 0, 10
	expectedErr := errors.New("db error")
	mockStore.EXPECT().GetHivesIFollow(ctx, "user1", offset, limit).Return(nil, expectedErr)

	hives, err := client.GetHivesIFollow(ctx, "user1", offset, limit)
	assert.Error(t, err)
	assert.Nil(t, hives)
	assert.Equal(t, expectedErr, err)
}

func TestGetHivesIFollow_EmptyResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	offset, limit := 0, 10
	mockStore.EXPECT().GetHivesIFollow(ctx, "user1", offset, limit).Return([]model.HiveShortResponse{}, nil)

	hives, err := client.GetHivesIFollow(ctx, "user1", offset, limit)
	assert.NoError(t, err)
	assert.Empty(t, hives)
}
