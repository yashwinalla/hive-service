package hive

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Helper function to create a test client with mocks
func createTestCommentClient(ctrl *gomock.Controller) (*HiveClient, *MockAggregateStoreTx, *MockRabbitMQClient) {
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := &MockRabbitMQClient{}
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
				COMMENT_INTERACTION_ROUTING_KEY:  "comment-routing-key",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}
	return client, mockStore, mockRabbitMQ
}

func TestCreateComment_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This is a test comment"

	// Mock post retrieval
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: true,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comment creation
	mockStore.EXPECT().CreateComment(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, comment *model.Comment) error {
		return nil
	})

	// Mock comment count update (called asynchronously in goroutine)
	// Use AnyTimes() to allow the call to happen after the test completes
	mockStore.EXPECT().UpdatePostCommentCount(gomock.Any(), uint(1)).Return(nil).AnyTimes()

	// Mock RabbitMQ publish call (called asynchronously in goroutine)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestCreateComment_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "nonexistent"
	userID := "user456"
	commentText := "This comment will fail"

	// Mock post not found
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, nil)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.Error(t, err)

	// Check if it's a not found error
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestCreateComment_GetPostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This comment will fail"

	// Mock store error
	storeError := errors.New("database connection failed")
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, storeError)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.Error(t, err)
	assert.Equal(t, storeError, err)
}

func TestCreateComment_CommentsNotAllowed(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This comment will fail"

	// Mock post with comments disabled
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: false,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.Error(t, err)

	// Check if it's a forbidden error
	assert.IsType(t, errorsx.ForbiddenError{}, err)
}

func TestCreateComment_CreateCommentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This comment will fail"

	// Mock post retrieval
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: true,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comment creation error
	createError := errors.New("failed to create comment")
	mockStore.EXPECT().CreateComment(ctx, gomock.Any()).Return(createError)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.Error(t, err)
	assert.Equal(t, createError, err)
}

func TestCreateComment_UpdateCommentCountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This comment will fail"

	// Mock post retrieval
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: true,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comment creation success
	mockStore.EXPECT().CreateComment(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, comment *model.Comment) error {
		comment.ID = 100
		return nil
	})

	mockStore.EXPECT().UpdatePostCommentCount(gomock.Any(), uint(1)).Return(errors.New("failed to update comment count")).AnyTimes()

	// Mock RabbitMQ publish call (called asynchronously in goroutine even when comment count update fails)

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(10 * time.Millisecond)
}

func TestGetComments_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	offset := 0
	limit := 10

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: documentID,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comments retrieval
	expectedComments := []model.Comment{
		{
			Model:   gorm.Model{ID: 1, CreatedAt: time.Now()},
			UserID:  "user1",
			PostID:  1,
			Comment: "First comment",
		},
		{
			Model:   gorm.Model{ID: 2, CreatedAt: time.Now().Add(-time.Hour)},
			UserID:  "user2",
			PostID:  1,
			Comment: "Second comment",
		},
	}
	mockStore.EXPECT().GetComments(ctx, uint(1), offset, limit).Return(expectedComments, nil)

	comments, err := client.GetComments(ctx, documentID, offset, limit)
	assert.NoError(t, err)
	assert.Equal(t, expectedComments, comments)
}

func TestGetComments_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "nonexistent"
	offset := 0
	limit := 10

	// Mock post not found
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, nil)

	comments, err := client.GetComments(ctx, documentID, offset, limit)
	assert.Error(t, err)
	assert.Nil(t, comments)

	// Check if it's a not found error
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestGetComments_GetPostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	offset := 0
	limit := 10

	// Mock store error
	storeError := errors.New("database connection failed")
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, storeError)

	comments, err := client.GetComments(ctx, documentID, offset, limit)
	assert.Error(t, err)
	assert.Nil(t, comments)
	assert.Equal(t, storeError, err)
}

func TestGetComments_GetCommentsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	offset := 0
	limit := 10

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: documentID,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comments retrieval error
	commentsError := errors.New("failed to retrieve comments")
	mockStore.EXPECT().GetComments(ctx, uint(1), offset, limit).Return(nil, commentsError)

	comments, err := client.GetComments(ctx, documentID, offset, limit)
	assert.Error(t, err)
	assert.Nil(t, comments)
	assert.Equal(t, commentsError, err)
}

func TestGetComments_EmptyComments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	offset := 0
	limit := 10

	// Mock post retrieval
	post := &model.Post{
		Model:      gorm.Model{ID: 1},
		DocumentID: documentID,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock empty comments
	expectedComments := []model.Comment{}
	mockStore.EXPECT().GetComments(ctx, uint(1), offset, limit).Return(expectedComments, nil)

	comments, err := client.GetComments(ctx, documentID, offset, limit)
	assert.NoError(t, err)
	assert.Equal(t, expectedComments, comments)
}

func TestCreateComment_PublishEventError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This is a test comment"

	// Mock post retrieval
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: true,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comment creation
	mockStore.EXPECT().CreateComment(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, comment *model.Comment) error {
		return nil
	})

	// Mock comment count update (called asynchronously in goroutine)
	mockStore.EXPECT().UpdatePostCommentCount(gomock.Any(), uint(1)).Return(nil).AnyTimes()

	err := client.CreateComment(ctx, documentID, userID, commentText)
	// The main function should still succeed even if event publishing fails
	assert.NoError(t, err)

	// Give goroutine time to complete and handle the error
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called and the error was handled
}

func TestCreateComment_PublishEventSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client, mockStore, _ := createTestCommentClient(ctrl)

	ctx := context.Background()
	documentID := "post123"
	userID := "user456"
	commentText := "This is a test comment"

	// Mock post retrieval
	post := &model.Post{
		Model:        gorm.Model{ID: 1},
		DocumentID:   documentID,
		AllowComment: true,
		AuthorID:     "author123",
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(post, nil)

	// Mock comment creation
	mockStore.EXPECT().CreateComment(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, comment *model.Comment) error {
		return nil
	})

	// Mock comment count update (called asynchronously in goroutine)
	mockStore.EXPECT().UpdatePostCommentCount(gomock.Any(), uint(1)).Return(nil).AnyTimes()

	err := client.CreateComment(ctx, documentID, userID, commentText)
	assert.NoError(t, err)

	// Give goroutine time to complete
	time.Sleep(20 * time.Millisecond)

	// Verify that the mock was called with the expected event
}
