package hive

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	honeycombModel "github.com/hivemindd/kit/honeycomb/model"
	"github.com/hivemindd/kit/honeycomb/service"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestSearchHoneycombs_Success(t *testing.T) {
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
	query := "test query"
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{
		{
			Name: "Test Honeycomb 1",
		},
		{
			Name: "Test Honeycomb 2",
		},
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Equal(t, expectedHoneycombs, result)
}

func TestSearchHoneycombs_HoneycombClientError(t *testing.T) {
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
	query := "test query"
	offset := 0
	limit := 10
	expectedErr := errors.New("honeycomb client error")

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(nil, expectedErr)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
}

func TestSearchHoneycombs_NilQuery(t *testing.T) {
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
	var query *string = nil
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{
		{
			Name: "All Honeycombs",
		},
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, query, offset, limit)

	assert.NoError(t, err)
	assert.Equal(t, expectedHoneycombs, result)
}

func TestSearchHoneycombs_EmptyQuery(t *testing.T) {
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
	query := ""
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestSearchHoneycombs_ZeroLimit(t *testing.T) {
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
	query := "test"
	offset := 0
	limit := 0

	expectedHoneycombs := []honeycombModel.Honeycomb{}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestSearchHoneycombs_LargeOffset(t *testing.T) {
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
	query := "test"
	offset := 1000
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestSearchHoneycombs_LargeLimit(t *testing.T) {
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
	query := "popular"
	offset := 0
	limit := 1000

	// Create a large result set
	expectedHoneycombs := make([]honeycombModel.Honeycomb, 500)
	for i := 0; i < 500; i++ {
		expectedHoneycombs[i] = honeycombModel.Honeycomb{
			Name: fmt.Sprintf("Honeycomb %d", i+1),
		}
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Len(t, result, 500)
	assert.Equal(t, expectedHoneycombs, result)
}

func TestSearchHoneycombs_SpecialCharactersInQuery(t *testing.T) {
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
	query := "test @#$%^&*()_+ query"
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{
		{
			Name: "Special Characters Honeycomb",
		},
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Equal(t, expectedHoneycombs, result)
}

func TestSearchHoneycombs_UnicodeQuery(t *testing.T) {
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
	query := "🐝 蜂蜜 مانع العسل"
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{
		{
			Name: "Unicode Honeycomb 🍯",
		},
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Equal(t, expectedHoneycombs, result)
}

func TestSearchHoneycombs_ContextCanceled(t *testing.T) {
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

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel the context immediately

	query := "test"
	offset := 0
	limit := 10
	expectedErr := context.Canceled

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(nil, expectedErr)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
}

func TestSearchHoneycombs_NetworkError(t *testing.T) {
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
	query := "test"
	offset := 0
	limit := 10
	expectedErr := errors.New("network error: connection timeout")

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(nil, expectedErr)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "network error")
}

func TestSearchHoneycombs_SingleResult(t *testing.T) {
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
	query := "unique honeycomb"
	offset := 0
	limit := 10

	expectedHoneycombs := []honeycombModel.Honeycomb{
		{
			Name: "Unique Honeycomb",
		},
	}

	mockHoneycombClient.EXPECT().SearchHoneycombs(ctx, &query, offset, limit).Return(expectedHoneycombs, nil)

	result, err := client.SearchHoneycombs(ctx, &query, offset, limit)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, expectedHoneycombs[0].Name, result[0].Name)
}
