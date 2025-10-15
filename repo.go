package hive

import (
	"context"

	"github.com/hivemindd/hive-service/internal/model"
)

type AggregateStoreTx interface {
	AggregateRepository
	Transactional
}

// AggregateRepository aggregates repos.
type AggregateRepository interface {
	HiveStore
	HiveMemberStore
	PostStore
	CommentStore
	LikeStore
	ShareStore
	HiveOptionalRuleStore
	ReportStore
	SavedPostStore
}

// Transactional defines transaction methods.
type Transactional interface {
	InTx(context.Context, TxF) error
}
type TxF func(ctx context.Context, repo AggregateStoreTx) error

// hiveStore defines methods for hive entity.
type HiveStore interface {
	CreateHive(ctx context.Context, hive *model.Hive) (uint, error)
	GetHive(ctx context.Context, hiveID string, userID *string) (*model.GetHiveResponse, error)
	GetHiveByDocumentID(ctx context.Context, hiveDocumentID string) (*model.Hive, error)
	GetHiveByID(ctx context.Context, hiveID uint) (*model.Hive, error)
	DeleteHive(ctx context.Context, hiveID uint) error
	UpdateHive(ctx context.Context, id uint, args *model.UpdateHiveRequest) error
	SearchHives(ctx context.Context, q *string, offset, limit int) ([]model.Hive, error)
	GetNewHives(ctx context.Context) ([]model.HiveShortResponse, error)
}

// hiveMemberStore defines methods for hive member entity.
type HiveMemberStore interface {
	CreateHiveMember(ctx context.Context, hiveMember *model.HiveMember) error
	DeleteHiveMember(ctx context.Context, userID string, hiveID uint) error
	DeleteAllHiveMembers(ctx context.Context, hiveID uint) error
	GetHivesIFollow(ctx context.Context, userID string, offset, limit int) ([]model.HiveShortResponse, error)
}

// PostStore defines methods for post entity.
type PostStore interface {
	UpdateDraft(ctx context.Context, documentID string, userID *string, args *model.UpdateDraftRequest) error
	CreatePost(ctx context.Context, post *model.Post) error
	CreateDraft(ctx context.Context, draft *model.Draft) error
	GetPost(ctx context.Context, documentID string, userID, onboardingStatus *string) (*model.GetPostResponse, error)
	GetDraft(ctx context.Context, documentID string, userID string, onboardingStatus *string) (*model.GetDraftResponse, error)
	UpdatePost(ctx context.Context, documentID string, args *model.UpdatePostRequest) error
	DeletePost(ctx context.Context, documentID string, userID *string) error
	ListPosts(ctx context.Context, hiveID uint, userID, userOnboardingStatus *string, sortOrder string, offset, limit int) ([]model.ListPostsResponse, error)
	ListDrafts(ctx context.Context, userID string, hiveID *string) ([]model.ListDraftsResponse, error)
	GetPostByDocumentID(ctx context.Context, documentID string) (*model.Post, error)
	GetDraftByDocumentID(ctx context.Context, documentID string) (*model.Draft, error)
	DeleteDraft(ctx context.Context, documentID string, userID *string) error
	HidePost(ctx context.Context, userID string, postID string) error
	CheckIfUserSavedPost(ctx context.Context, userID string, postID uint) (bool, error)
	GetTrendingPosts(ctx context.Context, userID, onboardingStatus *string, hiveID string, offset *int, limit *int) (int64, []model.ListPostsResponse, error)
}

type CommentStore interface {
	CreateComment(ctx context.Context, comment *model.Comment) error
	GetComments(ctx context.Context, postID uint, offset, limit int) ([]model.Comment, error)
	UpdatePostCommentCount(ctx context.Context, postID uint) error
}

type LikeStore interface {
	CreateLike(ctx context.Context, like *model.Like) error
	DeleteLike(ctx context.Context, userID string, postID uint) error
	IncrementPostLikeCount(ctx context.Context, postID uint) error
	DecrementPostLikeCount(ctx context.Context, postID uint) error
	CheckIfUserLikedPost(ctx context.Context, userID string, postID uint) (bool, error)
}

type ShareStore interface {
	IncrementShareCount(ctx context.Context, userID string, postID uint) error
}

type ReportStore interface {
	CreateReport(ctx context.Context, report *model.Report) error
}

// hiveOptionalRuleStore defines methods for hive optional rule entity.
type HiveOptionalRuleStore interface {
	GetValidOptionalRuleIDs(ctx context.Context, optionalRules []string) ([]uint, error)
	CreateHiveOptionalRuleSelection(ctx context.Context, args *model.HiveOptionalRuleSelectionRequest) error
	DeleteAllHiveOptionalRuleSelection(ctx context.Context, hiveID uint) error
	GetHiveOptionalRules(ctx context.Context) ([]model.HiveOptionalRule, error)
}

type SavedPostStore interface {
	UnsavePost(ctx context.Context, userID string, postID uint) error
	GetSavedPosts(ctx context.Context, userID string, offset, limit int) ([]model.GetSavedPostsResponse, error)
	SavePostIfNotExists(ctx context.Context, userID string, postID uint) error
}
