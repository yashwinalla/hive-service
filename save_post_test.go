package hive

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"github.com/hivemindd/kit/honeycomb/service"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestSavePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"
	postID := uint(1)

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(&model.Post{
		Model:      gorm.Model{ID: postID},
		DocumentID: documentID,
	}, nil)
	mockStore.EXPECT().SavePostIfNotExists(ctx, userID, postID).Return(nil)

	err := client.SavePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestSavePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, nil)

	err := client.SavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestSavePost_GetPostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("database error"))

	err := client.SavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Equal(t, "database error", err.Error())
}

func TestSavePost_AlreadySaved(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"
	postID := uint(1)

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(&model.Post{
		Model:      gorm.Model{ID: postID},
		DocumentID: documentID,
	}, nil)
	mockStore.EXPECT().SavePostIfNotExists(ctx, userID, postID).Return(errors.New("post is already saved"))

	err := client.SavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.IsType(t, errorsx.BadRequestError{}, err)
}

func TestSavePost_SaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"
	postID := uint(1)

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(&model.Post{
		Model:      gorm.Model{ID: postID},
		DocumentID: documentID,
	}, nil)
	mockStore.EXPECT().SavePostIfNotExists(ctx, userID, postID).Return(errors.New("database error"))

	err := client.SavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Equal(t, "database error", err.Error())
}

func TestUnsavePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"
	postID := uint(1)

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(&model.Post{
		Model:      gorm.Model{ID: postID},
		DocumentID: documentID,
	}, nil)
	mockStore.EXPECT().UnsavePost(ctx, userID, postID).Return(nil)

	err := client.UnsavePost(ctx, documentID, userID)
	assert.NoError(t, err)
}

func TestUnsavePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, nil)

	err := client.UnsavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestUnsavePost_GetPostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(nil, errors.New("database error"))

	err := client.UnsavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Equal(t, "database error", err.Error())
}

func TestUnsavePost_UnsaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	documentID := "post123"
	userID := "user123"
	postID := uint(1)

	// Mock expectations
	mockStore.EXPECT().GetPostByDocumentID(ctx, documentID).Return(&model.Post{
		Model:      gorm.Model{ID: postID},
		DocumentID: documentID,
	}, nil)
	mockStore.EXPECT().UnsavePost(ctx, userID, postID).Return(errors.New("database error"))

	err := client.UnsavePost(ctx, documentID, userID)
	assert.Error(t, err)
	assert.Equal(t, "database error", err.Error())
}

func TestGetSavedPosts_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	now := time.Now()

	savedPosts := []model.GetSavedPostsResponse{
		{
			DocumentID:          "post1",
			HiveID:              "hive1",
			HiveName:            "Test Hive",
			Title:               "Test Post",
			Description:         "Test Description",
			DescriptionMediaRaw: "media1.jpg,media2.jpg",
			PostedAt:            now,
			AuthorID:            "author1",
		},
	}

	// Mock expectations
	mockStore.EXPECT().GetSavedPosts(ctx, userID, 0, 10).Return(savedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, honeycombModel.HIVE_POST_ASSOCIATION, "post1").Return([]honeycombModel.Honeycomb{}, nil)

	result, err := client.GetSavedPosts(ctx, userID, 0, 10)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "post1", result[0].DocumentID)
	assert.Equal(t, "hive1", result[0].HiveID)
	assert.Equal(t, "Test Hive", result[0].HiveName)
	assert.Equal(t, "Test Post", result[0].Title)
	assert.Equal(t, "Test Description", result[0].Description)
	assert.Equal(t, "author1", result[0].AuthorID)
}

func TestGetSavedPosts_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"

	// Mock expectations
	mockStore.EXPECT().GetSavedPosts(ctx, userID, 0, 10).Return(nil, errors.New("database error"))

	result, err := client.GetSavedPosts(ctx, userID, 0, 10)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "database error", err.Error())
}

func TestGetSavedPosts_HoneycombError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	now := time.Now()

	savedPosts := []model.GetSavedPostsResponse{
		{
			DocumentID:          "post1",
			HiveID:              "hive1",
			HiveName:            "Test Hive",
			Title:               "Test Post",
			Description:         "Test Description",
			DescriptionMediaRaw: "media1.jpg,media2.jpg",
			PostedAt:            now,
			AuthorID:            "author1",
		},
	}

	// Mock expectations
	mockStore.EXPECT().GetSavedPosts(ctx, userID, 0, 10).Return(savedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, honeycombModel.HIVE_POST_ASSOCIATION, "post1").Return(nil, errors.New("honeycomb error"))

	result, err := client.GetSavedPosts(ctx, userID, 0, 10)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	// Should still return the post even if honeycomb fails
	assert.Equal(t, "post1", result[0].DocumentID)
}

func TestGetSavedPosts_EmptyAuthorID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	now := time.Now()

	savedPosts := []model.GetSavedPostsResponse{
		{
			DocumentID:          "post1",
			HiveID:              "hive1",
			HiveName:            "Test Hive",
			Title:               "Test Post",
			Description:         "Test Description",
			DescriptionMediaRaw: "media1.jpg,media2.jpg",
			PostedAt:            now,
			AuthorID:            "", // Empty author ID
		},
	}

	// Mock expectations
	mockStore.EXPECT().GetSavedPosts(ctx, userID, 0, 10).Return(savedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, honeycombModel.HIVE_POST_ASSOCIATION, "post1").Return([]honeycombModel.Honeycomb{}, nil)
	// Should not call GetExpertProfile when AuthorID is empty

	result, err := client.GetSavedPosts(ctx, userID, 0, 10)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "post1", result[0].DocumentID)
	assert.Equal(t, "", result[0].AuthorID)
	assert.Nil(t, result[0].Author)
}

func TestGetSavedPosts_EmptyDescription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	now := time.Now()

	savedPosts := []model.GetSavedPostsResponse{
		{
			DocumentID:          "post1",
			HiveID:              "hive1",
			HiveName:            "Test Hive",
			Title:               "Test Post",
			Description:         "", // Empty description
			DescriptionMediaRaw: "",
			PostedAt:            now,
			AuthorID:            "author1",
		},
	}

	// Mock expectations
	mockStore.EXPECT().GetSavedPosts(ctx, userID, 0, 10).Return(savedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, honeycombModel.HIVE_POST_ASSOCIATION, "post1").Return([]honeycombModel.Honeycomb{}, nil)

	result, err := client.GetSavedPosts(ctx, userID, 0, 10)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "post1", result[0].DocumentID)
	assert.Equal(t, "", result[0].Description)
}
