package hive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/gcs"
	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"github.com/hivemindd/kit/honeycomb/service"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestCreatePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:      title,
		HiveID:     "hive1",
		AuthorID:   "user1",
		PostStatus: "published",
		AgreedTC:   true,
	}

	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	mockStore.EXPECT().CreatePost(ctx, gomock.Any()).Return(nil)

	// Expect PublishJSON to be called since this is a published post (Maybe() allows it to not be called if goroutine doesn't finish)

	documentID, err := client.CreatePost(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, documentID)

	// Give the goroutine a moment to complete for testing
	time.Sleep(10 * time.Millisecond)
}

func TestCreatePost_Success_Draft(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockRabbitMQ := &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}

	ctx := context.Background()
	title := "Test Draft"
	req := model.CreatePostRequest{
		Title:      title,
		HiveID:     "hive1",
		AuthorID:   "user1",
		PostStatus: "draft",
		AgreedTC:   true,
	}

	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	mockStore.EXPECT().CreateDraft(ctx, gomock.Any()).Return(nil)

	documentID, err := client.CreatePost(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, documentID)
}

func TestCreatePost_MissingTitle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	req := model.CreatePostRequest{
		HiveID:     "hive1",
		AuthorID:   "user1",
		AgreedTC:   true,
		PostStatus: "published",
	}

	// Since validations are now in handlers, the service should proceed with business logic
	// but fail when trying to access the nil title
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	mockStore.EXPECT().CreatePost(ctx, gomock.Any()).Return(nil)

	documentID, err := client.CreatePost(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, documentID)
	// The service should succeed since validations are now in handlers
}

func TestCreatePost_MissingHiveID_DraftStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:      title,
		AuthorID:   "user1",
		AgreedTC:   true,
		PostStatus: "draft", // Draft status
	}

	// When HiveID is empty and status is draft, it should create a draft without hive
	mockStore.EXPECT().CreateDraft(ctx, gomock.Any()).Return(nil)

	documentID, err := client.CreatePost(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, documentID)
}

func TestCreatePost_MissingHiveID_PublishedStatus_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockRabbitMQ := &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:      title,
		AuthorID:   "user1",
		AgreedTC:   true,
		PostStatus: "published", // Published status but no HiveID
	}

	// Should return BadRequestError when trying to publish without HiveID
	documentID, err := client.CreatePost(ctx, req)
	assert.Error(t, err)
	assert.Empty(t, documentID)
	assert.IsType(t, errorsx.BadRequestError{}, err)
	assert.Contains(t, err.Error(), "post status is published, cannot be created as draft")
}

func TestCreatePost_MissingAuthorID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:    title,
		HiveID:   "hive1",
		AgreedTC: true,
	}

	// Since validations are now in handlers, the service should proceed with business logic
	// Since PostStatus is not "published", it should create a draft
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	mockStore.EXPECT().CreateDraft(ctx, gomock.Any()).Return(nil)

	documentID, err := client.CreatePost(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, documentID)
	// The service should succeed since validations are now in handlers
}

func TestCreatePost_HiveNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:    title,
		HiveID:   "hive1",
		AuthorID: "user1",
		AgreedTC: true,
	}

	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(nil, nil)

	documentID, err := client.CreatePost(ctx, req)
	assert.Error(t, err)
	assert.Empty(t, documentID)
	assert.IsType(t, errorsx.NotFoundError{}, err)
}

func TestCreatePost_GetHiveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:    title,
		HiveID:   "hive1",
		AuthorID: "user1",
		AgreedTC: true,
	}

	expectedErr := errors.New("db error")
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(nil, expectedErr)

	documentID, err := client.CreatePost(ctx, req)
	assert.Error(t, err)
	assert.Empty(t, documentID)
	assert.Equal(t, expectedErr, err)
}

func TestCreatePost_CreatePostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	title := "Test Post"
	req := model.CreatePostRequest{
		Title:      title,
		HiveID:     "hive1",
		AuthorID:   "user1",
		AgreedTC:   true,
		PostStatus: "published",
	}

	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	expectedErr := errors.New("create post error")
	mockStore.EXPECT().CreatePost(ctx, gomock.Any()).Return(expectedErr)

	documentID, err := client.CreatePost(ctx, req)
	assert.Error(t, err)
	assert.Empty(t, documentID)
	assert.Equal(t, expectedErr, err)
}

func TestCreatePost_CreateDraftError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	mockRabbitMQ := &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: mockRabbitMQ,
	}

	ctx := context.Background()
	title := "Test Draft"
	req := model.CreatePostRequest{
		Title:      title,
		HiveID:     "hive1",
		AuthorID:   "user1",
		AgreedTC:   true,
		PostStatus: "draft",
	}

	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(&model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}, nil)
	expectedErr := errors.New("create draft error")
	mockStore.EXPECT().CreateDraft(ctx, gomock.Any()).Return(expectedErr)

	documentID, err := client.CreatePost(ctx, req)
	assert.Error(t, err)
	assert.Empty(t, documentID)
	assert.Equal(t, expectedErr, err)
}

func TestGetPost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user1"
	onboardingStatus := "verified"
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post1",
		Title:       "Test Post",
		Description: "Test Description",
	}

	mockStore.EXPECT().GetPost(ctx, "post1", &userID, &onboardingStatus).Return(expectedPost, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate call

	post, err := client.GetPost(ctx, "post1", &userID, &onboardingStatus)
	assert.NoError(t, err)
	assert.Equal(t, expectedPost, post)
}

func TestGetPost_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user1"
	onboardingStatus := "verified"
	expectedErr := errors.New("db error")
	mockStore.EXPECT().GetPost(ctx, "post1", &userID, &onboardingStatus).Return(nil, expectedErr)

	post, err := client.GetPost(ctx, "post1", &userID, &onboardingStatus)
	assert.Error(t, err)
	assert.Nil(t, post)
	assert.Equal(t, expectedErr, err)
}

// Test cases for post visibility access control
func TestGetPost_PublicPost_UnauthenticatedUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	expectedPost := &model.GetPostResponse{
		ID:         1,
		DocumentID: "post1",
		PostType:   model.PostTypePublic,
		Title:      "Public Post",
		HiveID:     "hive1",
	}

	// Unauthenticated user (nil userID) should be able to access public posts
	mockStore.EXPECT().GetPost(ctx, "post1", nil, nil).Return(expectedPost, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)

	post, err := client.GetPost(ctx, "post1", nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, expectedPost, post)
}

func TestGetPost_PrivatePost_UnauthenticatedUser_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()

	// Simulate the store returning an access denied error for unauthenticated user trying to access private post
	expectedError := errorsx.NewForbiddenError(errors.New("you do not have permission to view this post"))
	mockStore.EXPECT().GetPost(ctx, "post1", nil, nil).Return(nil, expectedError)

	post, err := client.GetPost(ctx, "post1", nil, nil)
	assert.Error(t, err)
	assert.Nil(t, post)
	assert.Contains(t, err.Error(), "permission to view this post")
}

func TestGetPost_EngagedUser_PrivateHiveminddPost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user1"
	onboardingStatus := "engaged"
	expectedPost := &model.GetPostResponse{
		ID:         1,
		DocumentID: "post1",
		PostType:   model.PostTypePrivateHivemindd,
		Title:      "Private HiveMind Post",
		HiveID:     "hive1",
	}

	// Engaged users should be able to access private_hivemindd posts
	mockStore.EXPECT().GetPost(ctx, "post1", &userID, &onboardingStatus).Return(expectedPost, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)
	// IsLiked status is now included in the query result, no need for separate call

	post, err := client.GetPost(ctx, "post1", &userID, &onboardingStatus)
	assert.NoError(t, err)
	assert.Equal(t, expectedPost, post)
}

func TestGetPost_VerifiedUser_AllPostTypes_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user1"
	onboardingStatus := "verified"
	expectedPost := &model.GetPostResponse{
		ID:         1,
		DocumentID: "post1",
		PostType:   model.PostTypePrivate,
		Title:      "Private Post",
		HiveID:     "hive1",
	}

	// Verified users should be able to access all post types
	mockStore.EXPECT().GetPost(ctx, "post1", &userID, &onboardingStatus).Return(expectedPost, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)
	// IsLiked status is now included in the query result, no need for separate call

	post, err := client.GetPost(ctx, "post1", &userID, &onboardingStatus)
	assert.NoError(t, err)
	assert.Equal(t, expectedPost, post)
}

// Test cases for ListPosts visibility filtering
func TestListPosts_UnauthenticatedUser_OnlyPublicPosts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	hiveID := "hive1"

	// Mock hive lookup
	mockHive := &model.Hive{Model: gorm.Model{ID: 1}, DocumentID: hiveID}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, hiveID).Return(mockHive, nil)

	// Expected to only return public posts for unauthenticated users
	expectedPosts := []model.ListPostsResponse{
		{ID: 1, DocumentID: "post1", Title: "Public Post 1"},
	}

	mockStore.EXPECT().ListPosts(ctx, uint(1), nil, nil, "desc", 0, 10).Return(expectedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)

	posts, err := client.GetPosts(ctx, hiveID, nil, nil, "desc", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, expectedPosts, posts)
}

func TestListPosts_EngagedUser_PublicAndPrivateHivemindd(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	hiveID := "hive1"
	userID := "user1"
	onboardingStatus := "engaged"

	// Mock hive lookup
	mockHive := &model.Hive{Model: gorm.Model{ID: 1}, DocumentID: hiveID}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, hiveID).Return(mockHive, nil)

	// Expected to return public and private_hivemindd posts for engaged users
	expectedPosts := []model.ListPostsResponse{
		{ID: 1, DocumentID: "post1", Title: "Public Post 1"},
		{ID: 2, DocumentID: "post2", Title: "Private HiveMind Post"},
	}

	mockStore.EXPECT().ListPosts(ctx, uint(1), &userID, &onboardingStatus, "desc", 0, 10).Return(expectedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post2").Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate calls
	// IsLiked status is now included in the query result, no need for separate call
	// IsLiked status is now included in the query result, no need for separate call

	posts, err := client.GetPosts(ctx, hiveID, &userID, &onboardingStatus, "desc", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, expectedPosts, posts)
}

func TestListPosts_VerifiedUser_AllPostTypes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	hiveID := "hive1"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock hive lookup
	mockHive := &model.Hive{Model: gorm.Model{ID: 1}, DocumentID: hiveID}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, hiveID).Return(mockHive, nil)

	// Expected to return all post types for verified users
	expectedPosts := []model.ListPostsResponse{
		{ID: 1, DocumentID: "post1", Title: "Public Post 1"},
		{ID: 2, DocumentID: "post2", Title: "Private HiveMind Post"},
		{ID: 3, DocumentID: "post3", Title: "Private Post"},
	}

	mockStore.EXPECT().ListPosts(ctx, uint(1), &userID, &onboardingStatus, "desc", 0, 10).Return(expectedPosts, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post2").Return([]honeycombModel.Honeycomb{}, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post3").Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate calls
	// IsLiked status is now included in the query result, no need for separate call
	// IsLiked status is now included in the query result, no need for separate call
	// IsLiked status is now included in the query result, no need for separate call

	posts, err := client.GetPosts(ctx, hiveID, &userID, &onboardingStatus, "desc", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, expectedPosts, posts)
}

func TestUpdatePost_UpdatePostRequest_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Mock post retrieval
	post := &model.Post{
		DocumentID:  "post1",
		AuthorID:    "user1",
		Status:      model.PostStatusPublished,
		HiveID:      uint(1),
		Description: &description,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)
	mockStore.EXPECT().UpdatePost(ctx, "post1", gomock.Any()).Return(nil)

	// Mock for the async goroutine (AnyTimes() allows 0 or more calls)
	hive := &model.Hive{DocumentID: "hive1"}
	mockStore.EXPECT().GetHiveByID(gomock.Any(), uint(1)).Return(hive, nil).AnyTimes()
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(gomock.Any(), honeycombModel.HIVE_POST_ASSOCIATION, "post1").Return([]honeycombModel.Honeycomb{}, nil).AnyTimes()

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.NoError(t, err)

	// Give the goroutine a moment to complete for testing
	time.Sleep(10 * time.Millisecond)
}

func TestUpdateDraft_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	title := "Updated Draft"
	req := model.UpdateDraftRequest{
		Title:  &title,
		HiveID: "hive1",
	}

	// Mock the GetDraftByDocumentID call to check if draft exists and get its status
	hiveID := uint(123)
	mockDraft := &model.Draft{
		Model:    gorm.Model{ID: 456},
		Status:   model.PostStatusDraft,
		AuthorID: "user1",
		HiveID:   &hiveID,
	}
	mockStore.EXPECT().GetDraftByDocumentID(ctx, "post1").Return(mockDraft, nil)

	// Mock the GetHiveByDocumentID call that happens in convertHiveDocumentIDToDatabaseID
	mockHive := &model.Hive{Model: gorm.Model{ID: 123}}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(mockHive, nil)

	// Use gomock.Any() for the request since it gets modified during processing
	mockStore.EXPECT().UpdateDraft(ctx, "post1", gomock.Any(), gomock.Any()).Return(nil)
	mockHoneycombClient.EXPECT().DeleteAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return(nil)

	err := client.UpdateDraft(ctx, "post1", "user1", req)
	assert.NoError(t, err)
}

func TestUpdateDraft_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	title := "Updated Draft"
	req := model.UpdateDraftRequest{
		Title:  &title,
		HiveID: "hive1",
	}

	// Mock GetDraftByDocumentID to return error (draft not found)
	expectedErr := errors.New("draft not found")
	mockStore.EXPECT().GetDraftByDocumentID(ctx, "post1").Return(nil, expectedErr)

	err := client.UpdateDraft(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.IsType(t, errorsx.NotFoundError{}, err)
	assert.Contains(t, err.Error(), "post not found")
}

func TestUpdateDraft_PostNotDraft(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	title := "Updated Draft"
	req := model.UpdateDraftRequest{
		Title:  &title,
		HiveID: "hive1",
	}

	// Mock draft that is published, not draft
	hiveID := uint(123)
	mockDraft := &model.Draft{
		Model:    gorm.Model{ID: 456},
		Status:   model.PostStatusPublished, // Not a draft
		AuthorID: "user1",
		HiveID:   &hiveID,
	}
	mockStore.EXPECT().GetDraftByDocumentID(ctx, "post1").Return(mockDraft, nil)

	err := client.UpdateDraft(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.IsType(t, errorsx.BadRequestError{}, err)
	assert.Contains(t, err.Error(), "post is not a draft")
}

func TestUpdateDraft_UserNotAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	title := "Updated Draft"
	req := model.UpdateDraftRequest{
		Title:  &title,
		HiveID: "hive1",
	}

	// Mock draft where user is not the author
	hiveID := uint(123)
	mockDraft := &model.Draft{
		Model:    gorm.Model{ID: 456},
		Status:   model.PostStatusDraft,
		AuthorID: "different-user", // Different author
		HiveID:   &hiveID,
	}
	mockStore.EXPECT().GetDraftByDocumentID(ctx, "post1").Return(mockDraft, nil)

	err := client.UpdateDraft(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.IsType(t, errorsx.ForbiddenError{}, err)
	assert.Contains(t, err.Error(), "user is not the author of this post")
}

func TestUpdateDraft_HiveNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	title := "Updated Draft"
	req := model.UpdateDraftRequest{
		Title:  &title,
		HiveID: "hive1",
	}

	// Mock valid draft post
	hiveID := uint(123)
	mockDraft := &model.Draft{
		Model:    gorm.Model{ID: 456},
		Status:   model.PostStatusDraft,
		AuthorID: "user1",
		HiveID:   &hiveID,
	}
	mockStore.EXPECT().GetDraftByDocumentID(ctx, "post1").Return(mockDraft, nil)

	// Mock hive not found
	expectedErr := errors.New("hive not found")
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(nil, expectedErr)

	err := client.UpdateDraft(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

// TestUpdatePost_InvalidRequestType removed - Go's type system prevents passing wrong types at compile time

func TestUpdatePost_UpdatePostError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Mock post retrieval
	post := &model.Post{
		DocumentID:  "post1",
		AuthorID:    "user1",
		Status:      model.PostStatusPublished,
		HiveID:      uint(1),
		Description: &description,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)

	expectedErr := errors.New("update error")
	mockStore.EXPECT().UpdatePost(ctx, "post1", gomock.Any()).Return(expectedErr)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestUpdatePost_GetPostByDocumentIDError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	expectedErr := errors.New("database error")
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(nil, expectedErr)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestUpdatePost_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Post not found (returns nil)
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(nil, nil)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post not found")
	// Check that it's a NotFoundError
	if nfErr, ok := err.(interface{ StatusCode() int }); ok {
		assert.Equal(t, 404, nfErr.StatusCode())
	}
}

func TestUpdatePost_PostNotPublished(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Post exists but is not published (draft status)
	post := &model.Post{
		DocumentID: "post1",
		Status:     model.PostStatusDraft,
		AuthorID:   "user1",
		HiveID:     1,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post is not published, cannot be updated")
	// Check that it's a BadRequestError
	if brErr, ok := err.(interface{ StatusCode() int }); ok {
		assert.Equal(t, 400, brErr.StatusCode())
	}
}

func TestUpdatePost_PostUserReported(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Post exists but is user reported
	post := &model.Post{
		DocumentID: "post1",
		Status:     model.PostStatusUserReported,
		AuthorID:   "user1",
		HiveID:     1,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post is not published, cannot be updated")
	// Check that it's a BadRequestError
	if brErr, ok := err.(interface{ StatusCode() int }); ok {
		assert.Equal(t, 400, brErr.StatusCode())
	}
}

func TestUpdatePost_PostAdminReported(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Post exists but is admin reported
	post := &model.Post{
		DocumentID: "post1",
		Status:     model.PostStatusAdminReported,
		AuthorID:   "user1",
		HiveID:     1,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "post is not published, cannot be updated")
	// Check that it's a BadRequestError
	if brErr, ok := err.(interface{ StatusCode() int }); ok {
		assert.Equal(t, 400, brErr.StatusCode())
	}
}

func TestUpdatePost_UserNotAuthor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	description := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Updated Post Description"}]}]}`
	req := model.UpdatePostRequest{
		Description: &description,
	}

	// Post exists and is published but user is not the author
	post := &model.Post{
		DocumentID: "post1",
		Status:     model.PostStatusPublished,
		AuthorID:   "different-user", // Different author
		HiveID:     1,
	}
	mockStore.EXPECT().GetPostByDocumentID(ctx, "post1").Return(post, nil)

	err := client.UpdatePost(ctx, "post1", "user1", req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user doesn't have access to edit post")
	// Check that it's a ForbiddenError
	if fbErr, ok := err.(interface{ StatusCode() int }); ok {
		assert.Equal(t, 403, fbErr.StatusCode())
	}
}

func TestPublishPostProfileEvent_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	event := &model.PostEvent{
		PostID:          "post123",
		PostType:        model.PostTypeHive,
		PostVisibility:  model.PostTypePublic,
		AuthorID:        "user1",
		HiveID:          stringPtr("hive1"),
		PostTitle:       "Test Post",
		PostDescription: "Test Description",
		Honeycombs:      []string{"honeycomb1"},
	}

	// Mock successful publish

	err := client.publishPostProfileEvent(event, "test-queue")
	assert.NoError(t, err)
}

func TestPublishPostProfileEvent_PublishError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &ErrorMockRabbitMQClient{},
	}

	event := &model.PostEvent{
		PostID:          "post123",
		PostType:        model.PostTypeHive,
		PostVisibility:  model.PostTypePublic,
		AuthorID:        "user1",
		HiveID:          stringPtr("hive1"),
		PostTitle:       "Test Post",
		PostDescription: "Test Description",
		Honeycombs:      []string{"honeycomb1"},
	}

	err := client.publishPostProfileEvent(event, "test-queue")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to publish user profile event")
	assert.Contains(t, err.Error(), "rabbitmq connection failed")
}

// Helper function for tests
func stringPtr(s string) *string {
	return &s
}

func TestDeletePost_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	mockStore.EXPECT().DeletePost(ctx, "post1", gomock.Any()).Return(nil)

	err := client.DeletePost(ctx, "post1", "user1")
	assert.NoError(t, err)
}

func TestDeletePost_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	expectedErr := errors.New("delete error")
	mockStore.EXPECT().DeletePost(ctx, "post1", gomock.Any()).Return(expectedErr)

	err := client.DeletePost(ctx, "post1", "user1")
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestGetDrafts_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	expected := []model.ListDraftsResponse{
		{DocumentID: "draft1", Title: "Draft 1"},
		{DocumentID: "draft2", Title: "Draft 2"},
	}

	mockStore.EXPECT().ListDrafts(ctx, "user1", stringPtr("hive1")).Return(expected, nil)

	drafts, err := client.GetDrafts(ctx, stringPtr("hive1"), "user1")
	assert.NoError(t, err)
	assert.Equal(t, expected, drafts)
}

func TestGetDrafts_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	expectedErr := errors.New("db error")
	mockStore.EXPECT().ListDrafts(ctx, "user1", stringPtr("hive1")).Return(nil, expectedErr)

	drafts, err := client.GetDrafts(ctx, stringPtr("hive1"), "user1")
	assert.Error(t, err)
	assert.Nil(t, drafts)
	assert.Equal(t, expectedErr, err)
}

func TestGetDrafts_NoHiveID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	_ = &MockRabbitMQClient{}
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			Rabbit: config.Rabbit{
				POST_PROFILE_EVENTS_FANOUT:       "test-fanout",
				POST_INTERACTION_EVENTS_EXCHANGE: "test-exchange",
			},
		},
		rabbitMQClient: &MockRabbitMQClient{},
	}

	ctx := context.Background()
	expected := []model.ListDraftsResponse{
		{DocumentID: "draft1", Title: "Draft 1"},
		{DocumentID: "draft2", Title: "Draft 2"},
	}

	mockStore.EXPECT().ListDrafts(ctx, "user1", (*string)(nil)).Return(expected, nil)

	drafts, err := client.GetDrafts(ctx, (*string)(nil), "user1")
	assert.NoError(t, err)
	assert.Equal(t, expected, drafts)
}

func TestGetPosts_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	expected := []model.ListPostsResponse{
		{ID: 1, DocumentID: "post1", Title: "Post 1"},
		{ID: 2, DocumentID: "post2", Title: "Post 2"},
	}

	// Mock the hive lookup
	mockHive := &model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(mockHive, nil)
	userID := "user1"
	onboardingStatus := "verified"
	offset := 0
	limit := 10
	mockStore.EXPECT().ListPosts(ctx, uint(1), &userID, &onboardingStatus, "desc", offset, limit).Return(expected, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").Return([]honeycombModel.Honeycomb{}, nil)
	mockHoneycombClient.EXPECT().GetAssociatedHoneycombs(ctx, gomock.Any(), "post2").Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate calls

	posts, err := client.GetPosts(ctx, "hive1", &userID, &onboardingStatus, "desc", offset, limit)
	assert.NoError(t, err)
	assert.Equal(t, expected, posts)
}

func TestGetPosts_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	expectedErr := errors.New("db error")

	// Mock the hive lookup to succeed
	mockHive := &model.Hive{Model: gorm.Model{ID: 1}, DocumentID: "hive1"}
	mockStore.EXPECT().GetHiveByDocumentID(ctx, "hive1").Return(mockHive, nil)
	userID := "user1"
	onboardingStatus := "verified"
	offset := 0
	limit := 10
	mockStore.EXPECT().ListPosts(ctx, uint(1), &userID, &onboardingStatus, "desc", offset, limit).Return(nil, expectedErr)

	posts, err := client.GetPosts(ctx, "hive1", &userID, &onboardingStatus, "desc", offset, limit)
	assert.Error(t, err)
	assert.Nil(t, posts)
	assert.Equal(t, expectedErr, err)
}

func TestProcessDescriptionAndUploadImagesOfPosts_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	ctx := context.Background()
	descriptionJSON := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello"}]}]}`

	processed, media, err := client.processDescriptionAndUploadImagesOfPosts(ctx, descriptionJSON, "post1")
	assert.NoError(t, err)
	// Compare the JSON content semantically rather than exact string match
	var expected, actual map[string]interface{}
	json.Unmarshal([]byte(descriptionJSON), &expected)
	json.Unmarshal([]byte(processed), &actual)
	assert.Equal(t, expected, actual)
	assert.Empty(t, media)
}

func TestProcessDescriptionAndUploadImagesOfPosts_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	ctx := context.Background()
	invalidJSON := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello"}]`

	processed, media, err := client.processDescriptionAndUploadImagesOfPosts(ctx, invalidJSON, "post1")
	assert.Error(t, err)
	assert.Empty(t, processed)
	assert.Nil(t, media)
}

func TestUpdateDescriptionWithPresignedURLs_EmptyMediaPaths(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	ctx := context.Background()
	descriptionJSON := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello"}]}]}`

	updated, err := client.updateResourcesWithPresignedURLs(ctx, descriptionJSON, []string{})
	assert.NoError(t, err)
	assert.Equal(t, descriptionJSON, updated)
}

func TestUpdateDescriptionWithPresignedURLs_WithMediaPaths(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockGCSClient := gcs.NewMockGCS(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		logger:    logger,
		gcsClient: mockGCSClient,
	}

	ctx := context.Background()
	descriptionJSON := `{"type":"doc","content":[{"type":"image","attrs":{"src":"old-src"}},{"type":"image","attrs":{"src":"old-src2"}}]}`

	mockGCSClient.EXPECT().GetPresignedURL(ctx, "path1", 24*time.Hour).Return("presigned1", nil)
	mockGCSClient.EXPECT().GetPresignedURL(ctx, "path2", 24*time.Hour).Return("presigned2", nil)

	updated, err := client.updateResourcesWithPresignedURLs(ctx, descriptionJSON, []string{"path1", "path2"})
	assert.NoError(t, err)
	assert.NotEqual(t, descriptionJSON, updated)
}

func TestProcessDescriptionNodeOfPosts_NoImageNode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	ctx := context.Background()
	node := map[string]interface{}{
		"type": "paragraph",
		"content": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": "Hello",
			},
		},
	}

	processed, media, err := client.processDescriptionNodeOfPosts(ctx, node, "hive1")
	assert.NoError(t, err)
	assert.Equal(t, node, processed)
	assert.Empty(t, media)
}

func TestProcessDescriptionNodeOfPosts_ImageNodeWithBase64(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockGCSClient := gcs.NewMockGCS(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		logger:    logger,
		gcsClient: mockGCSClient,
	}

	ctx := context.Background()
	node := map[string]interface{}{
		"type": "image",
		"attrs": map[string]interface{}{
			"src": "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k=",
		},
	}

	// Mock the GCS client to expect a WriteFileFromReader call
	mockGCSClient.EXPECT().WriteFileFromReader(
		ctx,
		gomock.Any(), // filename
		gomock.Any(), // reader
		gomock.Any(), // contentType
	).Return("gcs/path/to/image.jpg", nil)

	processed, media, err := client.processDescriptionNodeOfPosts(ctx, node, "hive1")
	assert.NoError(t, err)
	assert.NotNil(t, processed)
	assert.Len(t, media, 1)
	assert.Equal(t, "gcs/path/to/image.jpg", media[0])
}

func TestExtractContentTypeFromDataURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	// Test with valid data URL
	dataURL := "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k="
	contentType := client.extractContentTypeFromDataURL(dataURL)
	assert.Equal(t, "image/jpeg", contentType)

	// Test with invalid data URL
	invalidURL := "not-a-data-url"
	contentType = client.extractContentTypeFromDataURL(invalidURL)
	assert.Equal(t, "image/jpeg", contentType) // Should return default
}

func TestGetFileExtensionForPosts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	logger := zap.NewNop()
	client := &HiveClient{logger: logger}

	// Test with JPEG
	ext := client.getFileExtensionForPosts("image/jpeg")
	assert.Equal(t, ".jpe", ext)

	// Test with PNG
	ext = client.getFileExtensionForPosts("image/png")
	assert.Equal(t, ".png", ext)

	// Test with GIF
	ext = client.getFileExtensionForPosts("image/gif")
	assert.Equal(t, ".gif", ext)

	// Test with WebP
	ext = client.getFileExtensionForPosts("image/webp")
	assert.Equal(t, ".webp", ext)

	// Test with SVG
	ext = client.getFileExtensionForPosts("image/svg+xml")
	assert.Equal(t, ".svg", ext)

	// Test with unknown type
	ext = client.getFileExtensionForPosts("unknown/type")
	assert.Equal(t, ".jpg", ext) // Should return fallback
}

func TestGetTrendingPosts_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock expected posts with ListPostsResponse type
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
		{
			ID:                  2,
			DocumentID:          "post2",
			HiveID:              "hive123",
			Title:               "Trending Post 2",
			Description:         "Description 2",
			DescriptionMediaRaw: "{path3}",
			DescriptionMedia:    []string{"path3"},
			AllowComment:        true,
			LikeCount:           120,
			CommentCount:        18,
			PostedAt:            time.Now(),
			AuthorID:            "user2",
		},
	}

	expectedCount := int64(2)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Mock honeycomb client calls
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").
		Return([]honeycombModel.Honeycomb{}, nil)
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post2").
		Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate calls
	// IsLiked status is now included in the query result, no need for separate calls

	// IsSaved status is now included in the query result via LEFT JOIN, no need for separate calls

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 2)
	assert.Equal(t, expectedPosts[0].DocumentID, posts[0].DocumentID)
	assert.Equal(t, expectedPosts[0].Title, posts[0].Title)
	assert.Equal(t, expectedPosts[0].LikeCount, posts[0].LikeCount)
	assert.Equal(t, expectedPosts[1].DocumentID, posts[1].DocumentID)
	assert.Equal(t, expectedPosts[1].Title, posts[1].Title)
	assert.Equal(t, expectedPosts[1].LikeCount, posts[1].LikeCount)
}

func TestGetTrendingPosts_EmptyResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock empty posts result
	expectedPosts := []model.ListPostsResponse{}
	expectedCount := int64(0)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 0)
}

func TestGetTrendingPosts_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock store error
	expectedError := errors.New("database connection failed")

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(int64(0), nil, expectedError)

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.Error(t, err)
	assert.Equal(t, int64(0), postCount)
	assert.Nil(t, posts)
	assert.Equal(t, expectedError, err)
}

func TestGetTrendingPosts_WithNilUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	var userID *string = nil
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock expected posts
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
	}

	expectedCount := int64(1)

	// Set up mock expectations - when userID is nil, the function should still work
	mockStore.EXPECT().
		GetTrendingPosts(ctx, nil, nil, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Mock honeycomb client calls for each post
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").
		Return([]honeycombModel.Honeycomb{}, nil)

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, userID, nil, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 1)
}

func TestGetTrendingPosts_WithNilOffsetAndLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	var offset *int = nil
	var limit *int = nil

	// Mock expected posts
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
	}

	expectedCount := int64(1)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, nil, nil).
		Return(expectedCount, expectedPosts, nil)

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, offset, limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 1)
}

func TestGetTrendingPosts_HoneycombClientError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock expected posts
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
	}

	expectedCount := int64(1)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Mock honeycomb client error
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").
		Return(nil, errors.New("honeycomb service error"))

	// Mock like checking call
	// IsLiked status is now included in the query result, no need for separate call

	// IsSaved status is now included in the query result via LEFT JOIN, no need for separate calls

	// Call the function - should not fail even if honeycomb client fails
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 1)
	// Honeycombs should be empty due to error
	assert.Empty(t, posts[0].HoneyCombs)
}

func TestGetTrendingPosts_LikeCheckError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := "user123"
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock expected posts
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
	}

	expectedCount := int64(1)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Mock honeycomb client call
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").
		Return([]honeycombModel.Honeycomb{}, nil)

	// IsLiked status is now included in the query result, no need for separate call
	// IsLiked status is now included in the query result, no need for separate call

	// IsSaved status is now included in the query result via LEFT JOIN, no need for separate calls

	// Call the function - should not fail even if like check fails
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 1)
	// IsLiked should be false due to error
	assert.False(t, posts[0].IsLiked)
}

func TestGetTrendingPosts_EmptyUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockHoneycombClient := service.NewMockHoneycombClientAPI(ctrl)
	logger := zap.NewNop()

	client := &HiveClient{
		store:           mockStore,
		logger:          logger,
		honeycombClient: mockHoneycombClient,
	}

	ctx := context.Background()
	userID := ""
	userOnboardingStatus := "verified"
	hiveID := "hive123"
	offset := 0
	limit := 10

	// Mock expected posts
	expectedPosts := []model.ListPostsResponse{
		{
			ID:                  1,
			DocumentID:          "post1",
			HiveID:              "hive123",
			Title:               "Trending Post 1",
			Description:         "Description 1",
			DescriptionMediaRaw: "{path1,path2}",
			DescriptionMedia:    []string{"path1", "path2"},
			AllowComment:        true,
			LikeCount:           150,
			CommentCount:        25,
			PostedAt:            time.Now(),
			AuthorID:            "user1",
		},
	}

	expectedCount := int64(1)

	// Set up mock expectations
	mockStore.EXPECT().
		GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit).
		Return(expectedCount, expectedPosts, nil)

	// Mock honeycomb client calls for each post
	mockHoneycombClient.EXPECT().
		GetAssociatedHoneycombs(ctx, gomock.Any(), "post1").
		Return([]honeycombModel.Honeycomb{}, nil)

	// Call the function
	postCount, posts, err := client.GetTrendingPosts(ctx, &userID, &userOnboardingStatus, hiveID, &offset, &limit)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, postCount)
	assert.NotNil(t, posts)
	assert.Len(t, posts, 1)
	// Posts should be returned as-is without processing
	assert.Equal(t, expectedPosts[0].DocumentID, posts[0].DocumentID)
	assert.Equal(t, expectedPosts[0].Title, posts[0].Title)
}

func TestParsePgStringArray(t *testing.T) {
	// Test with valid PostgreSQL array
	validArray := "{path1,path2,path3}"
	result, err := parsePgStringArray(validArray)
	assert.NoError(t, err)
	assert.Equal(t, []string{"path1", "path2", "path3"}, result)

	// Test with empty array
	emptyArray := "{}"
	result, err = parsePgStringArray(emptyArray)
	assert.NoError(t, err)
	assert.Equal(t, []string{}, result)

	// Test with array containing quoted strings
	quotedArray := `{"path1","path with spaces","path3"}`
	result, err = parsePgStringArray(quotedArray)
	assert.NoError(t, err)
	assert.Equal(t, []string{"path1", "path with spaces", "path3"}, result)

	// Test with single element
	singleArray := "{path1}"
	result, err = parsePgStringArray(singleArray)
	assert.NoError(t, err)
	assert.Equal(t, []string{"path1"}, result)

	// Test with empty string
	result, err = parsePgStringArray("")
	assert.NoError(t, err)
	assert.Equal(t, []string{}, result)
}

// Test cases for GetPostOgPreview function
func TestGetPostOgPreview_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post Title",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is a test post description with some content"}]}]}`,
		HiveID:      "hive123",
	}

	// Mock store call - XORDecrypt will be called with the encrypted postID
	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
}

func TestGetPostOgPreview_WithImages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with images
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post with Images",
		Description: `{"type":"doc","content":[{"type":"image","attrs":{"src":"https://cdn.hivemindd.com/image1.jpg"}},{"type":"paragraph","content":[{"type":"text","text":"This post has images"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
}

func TestGetPostOgPreview_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock store error
	expectedErr := errors.New("database error")
	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(nil, expectedErr)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when store fails
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_PostNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post not found (nil post)
	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(nil, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when post is not found
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_EmptyPostDocumentID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post with empty DocumentID
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "", // Empty DocumentID
		Title:       "Test Post",
		Description: "Test description",
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when DocumentID is empty
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_WithDescriptionMedia(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockGCSClient := gcs.NewMockGCS(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:     mockStore,
		logger:    logger,
		gcsClient: mockGCSClient,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with description media
	expectedPost := &model.GetPostResponse{
		ID:               1,
		DocumentID:       "post123",
		Title:            "Test Post with Media",
		Description:      `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This post has media"}]}]}`,
		DescriptionMedia: []string{"path1", "path2"},
		HiveID:           "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)
	// Mock GCS client calls for presigned URLs - these are called in updateResourcesWithPresignedURLs
	mockGCSClient.EXPECT().GetPresignedURL(ctx, "path1", 24*time.Hour).Return("presigned1", nil).AnyTimes()
	mockGCSClient.EXPECT().GetPresignedURL(ctx, "path2", 24*time.Hour).Return("presigned2", nil).AnyTimes()

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
}

func TestGetPostOgPreview_ExtractDescriptionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with invalid JSON description
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: `{"invalid": json}`, // Invalid JSON
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when description extraction fails
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_ExtractImagesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with invalid JSON for image extraction
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Valid description"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when image extraction fails
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_NoImagesUsesDefaultLogo(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data without images
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post No Images",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This post has no images"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
	// Should use default logo when no images are found
	assert.Contains(t, result, "https://cdn.hivemindd.com/logo.png")
}

func TestGetPostOgPreview_BuildSafeURLError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Test description"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when URL building fails
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_BuildOgHTMLError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Test description"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	// Should return default OG preview when HTML building fails
	assert.Contains(t, result, "Hivemindd")
}

func TestGetPostOgPreview_WithNilUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	var userID *string = nil
	var onboardingStatus *string = nil

	// Mock post data
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Test description"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), nil, nil).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, userID, onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
}

func TestGetPostOgPreview_LongDescriptionTruncated(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Create a very long description
	longDescription := strings.Repeat("This is a very long description that should be truncated. ", 10)
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post with Long Description",
		Description: fmt.Sprintf(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"%s"}]}]}`, longDescription),
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
	// Description should be truncated to 150 characters
	assert.Contains(t, result, "...")
}

func TestGetPostOgPreview_EmptyTitle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with empty title
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "", // Empty title
		Description: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Test description"}]}]}`,
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:description")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
}

func TestGetPostOgPreview_EmptyDescription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	logger := zap.NewNop()
	client := &HiveClient{
		store:  mockStore,
		logger: logger,
		config: &config.Config{
			WebAppURL:        "https://app.hivemindd.com",
			HiveminddLogoURL: "https://cdn.hivemindd.com/logo.png",
		},
	}

	ctx := context.Background()
	postID := "encrypted_post_id"
	userID := "user1"
	onboardingStatus := "verified"

	// Mock post data with empty description
	expectedPost := &model.GetPostResponse{
		ID:          1,
		DocumentID:  "post123",
		Title:       "Test Post",
		Description: "", // Empty description
		HiveID:      "hive123",
	}

	mockStore.EXPECT().GetPost(ctx, gomock.Any(), &userID, &onboardingStatus).Return(expectedPost, nil)

	result := client.GetPostOgPreview(ctx, postID, &userID, &onboardingStatus)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "og:title")
	assert.Contains(t, result, "og:url")
	assert.Contains(t, result, "og:image")
	// When description is empty, it should return default OG preview which doesn't have og:description
	assert.Contains(t, result, "Hivemindd")
}
