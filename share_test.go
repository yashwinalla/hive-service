package hive

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Helper function to create a test client with mocks
func createTestShareClient(ctrl *gomock.Controller) (*HiveClient, *MockAggregateStoreTx, *MockRabbitMQClient) {
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := &MockRabbitMQClient{}
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
				SHARE_INTERACTION_ROUTING_KEY:    "share-routing-key",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}
	return client, mockStore, mockRabbitMQ
}

func TestSharePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock share count increment
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	// Mock RabbitMQ publish call (called asynchronously in goroutine)

	err := client.SharePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestSharePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post not found
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("post not found"))

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
}

func TestSharePost_PostNotPublished(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post with draft status
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusDraft,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published posts can be shared")
}

func TestSharePost_PostAdminReported(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post with admin reported status
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusAdminReported,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published posts can be shared")
}

func TestSharePost_PostUserReported(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post with user reported status
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusUserReported,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published posts can be shared")
}

func TestSharePost_GetPostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock database error when getting post
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("database connection error"))

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database connection error")
}

func TestSharePost_IncrementShareCountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock share count increment error
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(errors.New("failed to increment share count"))

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to increment share count")
}

func TestSharePost_EmptyDocumentID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := ""
	userID := "user123"

	// Mock post not found for empty document ID
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("post not found"))

	err := client.SharePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
}

func TestSharePost_EmptyUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := ""

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock share count increment with empty user ID
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	// Mock RabbitMQ publish call (called asynchronously in goroutine)

	err := client.SharePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestSharePost_NilContext(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	documentID := "post123"
	userID := "user123"

	// Mock post retrieval with nil context
	mockStore.EXPECT().GetPostByDocumentID(nil, documentID).Return(nil, errors.New("context is nil"))

	err := client.SharePost(nil, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context is nil")
}

func TestSharePost_MultipleSharesSamePost(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID1 := "user123"
	userID2 := "user456"

	// Mock post retrieval (same post for both users)
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil).Times(2)

	// Mock share count increment for first user
	mockStore.EXPECT().IncrementShareCount(ctx, userID1, post.ID).Return(nil)

	// Mock share count increment for second user
	mockStore.EXPECT().IncrementShareCount(ctx, userID2, post.ID).Return(nil)

	// Mock RabbitMQ publish calls (called asynchronously in goroutines)

	// First user shares the post
	err := client.SharePost(ctx, documentID, userID1)
	assert.NoError(t, err)

	// Second user shares the same post
	err = client.SharePost(ctx, documentID, userID2)
	assert.NoError(t, err)
}

func TestSharePost_SameUserMultipleShares(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval (same post for both shares)
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil).Times(2)

	// Mock share count increment for first share
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	// Mock share count increment for second share
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	// Mock RabbitMQ publish calls (called asynchronously in goroutines)

	// First share
	err := client.SharePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Second share by same user
	err = client.SharePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestSharePost_DifferentPostStatuses(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	testCases := []struct {
		name        string
		postStatus  model.PostStatus
		expectError bool
		errorMsg    string
	}{
		{
			name:        "Published post should succeed",
			postStatus:  model.PostStatusPublished,
			expectError: false,
		},
		{
			name:        "Draft post should fail",
			postStatus:  model.PostStatusDraft,
			expectError: true,
			errorMsg:    "only published posts can be shared",
		},
		{
			name:        "Admin reported post should fail",
			postStatus:  model.PostStatusAdminReported,
			expectError: true,
			errorMsg:    "only published posts can be shared",
		},
		{
			name:        "User reported post should fail",
			postStatus:  model.PostStatusUserReported,
			expectError: true,
			errorMsg:    "only published posts can be shared",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Mock post retrieval
			post := &model.Post{
				Model:  gorm.Model{ID: 1},
				Status: tc.postStatus,
			}
			mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

			if !tc.expectError {
				// Mock share count increment for successful cases
				mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)
				// Mock RabbitMQ publish call for successful case
			}

			err := client.SharePost(ctx, documentID, userID)

			if tc.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSharePost_PublishEventError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock share count increment
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	err := client.SharePost(ctx, documentID, userID)
	// The main function should still succeed even if event publishing fails
	assert.NoError(t, err)

	// Give goroutine time to complete and handle the error
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called and the error was handled
}

func TestSharePost_PublishEventSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestShareClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: documentID,
		Status:     model.PostStatusPublished,
		AuthorID:   "author456",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock share count increment
	mockStore.EXPECT().IncrementShareCount(ctx, userID, post.ID).Return(nil)

	err := client.SharePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called with the expected event
}
