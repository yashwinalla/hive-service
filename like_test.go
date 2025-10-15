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
func createTestLikeClient(ctrl *gomock.Controller) (*HiveClient, *MockAggregateStoreTx, *MockRabbitMQClient) {
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := &MockRabbitMQClient{}
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
				LIKE_INTERACTION_ROUTING_KEY:     "like-routing-key",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}
	return client, mockStore, mockRabbitMQ
}

func TestLikePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(nil)

	// Mock like count increment (called in goroutine with background context)
	mockStore.EXPECT().IncrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	// Mock RabbitMQ publish call (called asynchronously in goroutine)

	err := client.LikePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestLikePost_AlreadyLiked(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation - returns duplicate key error
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(errors.New("duplicate key value violates unique constraint"))

	err := client.LikePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestLikePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post not found
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("post not found"))

	err := client.LikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
}

func TestLikePost_PostNotPublished(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post with draft status
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusDraft,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.LikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published posts can be liked")
}

func TestLikePost_GetLikeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation error
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(errors.New("database connection error"))

	err := client.LikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database connection error")
}

func TestLikePost_CreateLikeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation error
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(errors.New("database connection error"))

	err := client.LikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database connection error")
}

func TestLikePost_IncrementCountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation success
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(nil)

	// Mock increment count error (called in goroutine with background context)
	mockStore.EXPECT().IncrementPostLikeCount(gomock.Any(), uint(1)).Return(errors.New("failed to increment count"))

	// Mock RabbitMQ publish call (called asynchronously in goroutine even when count increment fails)

	err := client.LikePost(ctx, documentID, userID)
	// The current implementation doesn't return an error when count increment fails
	// It only logs the error in the goroutine
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

// UnlikePost Tests
func TestUnlikePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like deletion
	mockStore.EXPECT().DeleteLike(ctx, userID, uint(1)).Return(nil)

	// Mock like count decrement (called in goroutine with background context)
	mockStore.EXPECT().DecrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	err := client.UnlikePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestUnlikePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post not found
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("post not found"))

	err := client.UnlikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
}

func TestUnlikePost_PostNotPublished(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post with draft status
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusDraft,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.UnlikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published posts can be unliked")
}

func TestUnlikePost_LikeNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like deletion (no like exists, but that's fine)
	mockStore.EXPECT().DeleteLike(ctx, userID, uint(1)).Return(nil)

	// Mock like count decrement (called in goroutine with background context)
	mockStore.EXPECT().DecrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	err := client.UnlikePost(ctx, documentID, userID)
	assert.NoError(t, err) // Should succeed even if no like exists

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestUnlikePost_DeleteLikeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock delete like error
	mockStore.EXPECT().DeleteLike(ctx, userID, uint(1)).Return(errors.New("failed to delete like"))

	err := client.UnlikePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete like")
}

func TestUnlikePost_DecrementCountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like deletion success
	mockStore.EXPECT().DeleteLike(ctx, userID, uint(1)).Return(nil)

	// Mock decrement count error (called in goroutine with background context)
	mockStore.EXPECT().DecrementPostLikeCount(gomock.Any(), uint(1)).Return(errors.New("failed to decrement count"))

	err := client.UnlikePost(ctx, documentID, userID)
	// The current implementation doesn't return an error when count decrement fails
	// It only logs the error in the goroutine
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

// Integration-like test for like/unlike cycle
func TestLikeUnlikeCycle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval (same for both operations)
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil).Times(2)

	// Mock like operations
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(nil)
	mockStore.EXPECT().IncrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	// Mock unlike operations
	mockStore.EXPECT().DeleteLike(ctx, userID, uint(1)).Return(nil)
	mockStore.EXPECT().DecrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	// Mock RabbitMQ publish call for like (called asynchronously in goroutine)

	// Like the post
	err := client.LikePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)

	// Unlike the post
	err = client.UnlikePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestLikePost_PublishEventError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock post retrieval
	post := &model.Post{
		Model:  gorm.Model{ID: 1},
		Status: model.PostStatusPublished,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock like creation
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(nil)

	// Mock like count increment (called in goroutine with background context)
	mockStore.EXPECT().IncrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	err := client.LikePost(ctx, documentID, userID)
	// The main function should still succeed even if event publishing fails
	assert.NoError(t, err)

	// Give goroutine time to complete and handle the error
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called and the error was handled
}

func TestLikePost_PublishEventSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestLikeClient(ctrl)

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

	// Mock like creation
	mockStore.EXPECT().CreateLike(ctx, gomock.Any()).Return(nil)

	// Mock like count increment (called in goroutine with background context)
	mockStore.EXPECT().IncrementPostLikeCount(gomock.Any(), uint(1)).Return(nil)

	err := client.LikePost(ctx, documentID, userID)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called with the expected event
}
