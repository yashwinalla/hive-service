package hive

import (
	"context"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestCreateReport_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "post123",
		Reason:      "spam",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is spam"}]}]}`,
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: "post123",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post123").Return(post, nil)

	// Mock report creation
	mockStore.EXPECT().CreateReport(ctx, gomock.Any()).Return(nil)

	err := client.CreateReport(ctx, req)
	assert.NoError(t, err)
}

func TestCreateReport_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "nonexistent",
		Reason:      "spam",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is spam"}]}]}`,
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval returning nil
	mockStore.EXPECT().GetPostByDocumentID(ctx, "nonexistent").Return(nil, nil)

	err := client.CreateReport(ctx, req)
	assert.Error(t, err)
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestCreateReport_DuplicateReport(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "post123",
		Reason:      "spam",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is spam"}]}]}`,
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: "post123",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post123").Return(post, nil)

	// Mock report creation returning duplicate error
	mockStore.EXPECT().CreateReport(ctx, gomock.Any()).Return(fmt.Errorf("post already reported by this user"))

	err := client.CreateReport(ctx, req)
	assert.Error(t, err)
	assert.IsType(t, errorsx.BadRequestError{}, err)
}

func TestCreateReport_MissingReason(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "post123",
		Reason:      "",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is spam"}]}]}`,
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: "post123",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post123").Return(post, nil)

	// Mock report creation
	mockStore.EXPECT().CreateReport(ctx, gomock.Any()).Return(nil)

	err := client.CreateReport(ctx, req)
	assert.NoError(t, err)
}

func TestCreateReport_MissingDescription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "post123",
		Reason:      "spam",
		Description: "",
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: "post123",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post123").Return(post, nil)

	// Mock report creation
	mockStore.EXPECT().CreateReport(ctx, gomock.Any()).Return(nil)

	err := client.CreateReport(ctx, req)
	assert.NoError(t, err)
}

func TestCreateReport_MissingPostID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{store: mockStore, logger: logger}

	ctx := context.Background()
	req := model.ReportRequest{
		PostID:      "",
		Reason:      "spam",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is spam"}]}]}`,
		AgreedTC:    true,
		ReporterID:  "user456",
	}

	// Mock post retrieval
	mockStore.EXPECT().GetPostByDocumentID(ctx, "").Return(nil, nil)

	err := client.CreateReport(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
}
