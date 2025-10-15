package store

import (
	"context"
	"errors"

	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/lib/pq"
)

// canUserAccessPost checks if a user can access a post based on post type and user status
func (p *PostgresStore) canUserAccessPost(ctx context.Context, postType model.PostType, hiveID string, userID, onboardingStatus *string) (bool, error) {
	// Public posts are always accessible
	if postType == model.PostTypePublic {
		return true, nil
	}

	// For non-public posts, user must be authenticated
	if userID == nil || *userID == "" {
		return false, nil
	}

	// Apply filtering based on onboarding status
	if onboardingStatus != nil && *onboardingStatus == "verified" {
		// Verified users can access all types of posts
		return true, nil
	} else if onboardingStatus != nil && *onboardingStatus == "engaged" {
		// Engaged users can access private_hivemindd posts
		if postType == model.PostTypePrivateHivemindd {
			return true, nil
		}
		// For private posts, check if user is member of the hive
		if postType == model.PostTypePrivate {
			// First convert hive document ID to database ID
			var hive model.Hive
			err := p.db.WithContext(ctx).
				Where("document_id = ?", hiveID).
				First(&hive).Error
			if err != nil {
				return false, err
			}

			// Check if user is member of the hive
			var count int64
			err = p.db.WithContext(ctx).
				Model(&model.HiveMember{}).
				Where("user_id = ? AND hive_id = ? AND deleted_at IS NULL", *userID, hive.ID).
				Count(&count).Error
			if err != nil {
				return false, err
			}
			return count > 0, nil
		}
	}

	// Default case: user cannot access the post
	return false, nil
}

func (p *PostgresStore) CreatePost(ctx context.Context, post *model.Post) error {
	err := p.db.WithContext(ctx).Create(post).Error
	if err != nil {
		return err
	}
	return nil
}

func (p *PostgresStore) CreateDraft(ctx context.Context, draft *model.Draft) error {
	err := p.db.WithContext(ctx).Create(draft).Error
	if err != nil {
		return err
	}
	return nil
}

func (p *PostgresStore) GetPost(ctx context.Context, documentID string, userID, onboardingStatus *string) (*model.GetPostResponse, error) {
	var post model.GetPostResponse

	query := p.db.WithContext(ctx).
		Model(&model.Post{}).
		Select("posts.*, hives.document_id as hive_document_id, hives.name as hive_name")

	if userID != nil && *userID != "" {
		query = query.Select("posts.*, hives.document_id as hive_document_id, hives.name as hive_name, CASE WHEN likes.user_id IS NOT NULL THEN true ELSE false END as is_liked, CASE WHEN saved_posts.user_id IS NOT NULL THEN true ELSE false END as is_saved").
			Joins("LEFT JOIN hives ON posts.hive_id = hives.id").
			Joins("LEFT JOIN likes ON posts.id = likes.post_id AND likes.user_id = ?", *userID).
			Joins("LEFT JOIN saved_posts ON posts.id = saved_posts.post_id AND saved_posts.user_id = ?", *userID)
	} else {
		query = query.Joins("LEFT JOIN hives ON posts.hive_id = hives.id")
	}

	err := query.Where("posts.document_id = ?", documentID).First(&post).Error
	if err != nil {
		return nil, err
	}

	// Apply post type visibility filtering - throw error if user can't access
	canAccess, err := p.canUserAccessPost(ctx, post.PostType, post.HiveID, userID, onboardingStatus)
	if err != nil {
		return nil, err
	}
	if !canAccess {
		return nil, errorsx.NewForbiddenError(errors.New("you do not have permission to view this post"))
	}

	post.DescriptionMedia, _ = parsePgStringArray(post.DescriptionMediaRaw)

	return &post, nil
}

func (p *PostgresStore) GetDraft(ctx context.Context, documentID string, userID string, onboardingStatus *string) (*model.GetDraftResponse, error) {
	var draft model.GetDraftResponse
	err := p.db.WithContext(ctx).
		Model(&model.Draft{}).
		Select("drafts.*, hives.document_id as hive_document_id, hives.name as hive_name").
		Joins("LEFT JOIN hives ON drafts.hive_id = hives.id").
		Where("drafts.document_id = ? AND drafts.author_id = ?", documentID, userID).
		First(&draft).Error
	if err != nil {
		return nil, err
	}

	draft.DescriptionMedia, _ = parsePgStringArray(draft.DescriptionMediaRaw)

	return &draft, nil
}

func (p *PostgresStore) UpdatePost(ctx context.Context, documentID string, args *model.UpdatePostRequest) error {
	updateData := make(map[string]interface{})

	if args.Description != nil {
		updateData["description"] = *args.Description
	}

	if args.DescriptionMedia != nil {
		updateData["description_media"] = pq.StringArray(args.DescriptionMedia)
	}

	res := p.db.WithContext(ctx).Model(&model.Post{}).Where("document_id = ?", documentID).Updates(updateData)
	if res.Error != nil {
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return errors.New("no such post exists")
	}

	return nil
}

func (p *PostgresStore) DeletePost(ctx context.Context, documentID string, userID *string) error {
	if userID != nil && *userID != "" {
		var count int64
		err := p.db.WithContext(ctx).
			Model(&model.Post{}).
			Where("author_id = ? AND document_id = ?", *userID, documentID).
			Count(&count).Error
		if err == nil && count < 1 {
			return errorsx.NewForbiddenError(errors.New("user doesn't have access to delete post or post doesn't exist"))
		}
	}

	res := p.db.WithContext(ctx).Model(&model.Post{}).Where("document_id = ?", documentID).Delete(&model.Post{})
	if res.Error != nil {
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return errors.New("no such post exists")
	}
	return nil
}

func (p *PostgresStore) DeleteDraft(ctx context.Context, documentID string, userID *string) error {
	if userID != nil && *userID != "" {
		var count int64
		err := p.db.WithContext(ctx).
			Model(&model.Draft{}).
			Where("author_id = ? AND document_id = ?", *userID, documentID).
			Count(&count).Error
		if err == nil && count < 1 {
			return errorsx.NewForbiddenError(errors.New("user doesn't have access to delete draft or draft doesn't exist"))
		}
	}

	res := p.db.WithContext(ctx).Model(&model.Draft{}).Where("document_id = ?", documentID).Delete(&model.Draft{})
	if res.Error != nil {
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return errors.New("no such draft exists")
	}
	return nil
}

func (p *PostgresStore) ListPosts(ctx context.Context, hiveID uint, userID, userOnboardingStatus *string, sortOrder string, offset, limit int) ([]model.ListPostsResponse, error) {
	var posts []model.ListPostsResponse

	query := p.db.WithContext(ctx).
		Model(&model.Post{})

	if userID != nil && *userID != "" {
		query = query.Select("posts.*, hives.document_id as hive_document_id, CASE WHEN likes.user_id IS NOT NULL THEN true ELSE false END as is_liked, CASE WHEN saved_posts.user_id IS NOT NULL THEN true ELSE false END as is_saved").
			Joins("LEFT JOIN hives ON posts.hive_id = hives.id").
			Joins("LEFT JOIN likes ON posts.id = likes.post_id AND likes.user_id = ?", *userID).
			Joins("LEFT JOIN saved_posts ON posts.id = saved_posts.post_id AND saved_posts.user_id = ?", *userID)
	} else {
		query = query.Select("posts.*, hives.document_id as hive_document_id").
			Joins("LEFT JOIN hives ON posts.hive_id = hives.id")
	}

	query = query.Where("posts.hive_id = ? AND posts.status = ?", hiveID, model.PostStatusPublished)

	if userID == nil || *userID == "" {
		// For unauthenticated users, show only public posts
		query = query.Where("posts.post_type = ?", model.PostTypePublic)
	} else {
		// For authenticated users, apply filtering based on onboarding status
		if userOnboardingStatus != nil && *userOnboardingStatus == "engaged" {
			// Engaged users: show public + private_hivemindd posts + private posts if user is member of hive
			query = query.Where(`
				posts.post_type = ? OR 
				posts.post_type = ? OR 
				(posts.post_type = ? AND EXISTS (
					SELECT 1 FROM hive_members 
					WHERE hive_members.user_id = ? 
					AND hive_members.hive_id = posts.hive_id
					AND hive_members.deleted_at IS NULL
				))`,
				model.PostTypePublic,
				model.PostTypePrivateHivemindd,
				model.PostTypePrivate,
				*userID)
		} else if userOnboardingStatus != nil && *userOnboardingStatus == "verified" {
			// Verified users: show all types of posts
			// No additional filtering needed
		} else {
			// Default case for other onboarding statuses: show only public posts
			query = query.Where("posts.post_type = ?", model.PostTypePublic)
		}
	}

	if userID != nil && *userID != "" {
		query = query.Where("posts.id NOT IN (SELECT post_id FROM reports WHERE reporter_id = ?)", *userID)
		query = query.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", *userID)
	}

	orderClause := "posts.created_at DESC"
	if sortOrder == "asc" {
		orderClause = "posts.created_at ASC"
	}

	resp := query.Order(orderClause).Offset(offset).Limit(limit).Find(&posts)
	if resp.Error != nil {
		return nil, resp.Error
	}

	// Process DescriptionMedia for each post
	for i := range posts {
		posts[i].DescriptionMedia, _ = parsePgStringArray(posts[i].DescriptionMediaRaw)
	}

	return posts, nil
}

func (p *PostgresStore) UpdateDraft(ctx context.Context, documentID string, userID *string, args *model.UpdateDraftRequest) error {
	if userID != nil && *userID != "" {
		var count int64
		err := p.db.WithContext(ctx).
			Model(&model.Draft{}).
			Where("author_id = ? AND document_id = ? AND status = ?", *userID, documentID, model.PostStatusDraft).
			Count(&count).Error
		if err == nil && count < 1 {
			return errorsx.NewForbiddenError(errors.New("user doesn't have access to draft or draft doesn't exist"))
		}
	}

	// Build update data map with proper nil checking
	updateData := make(map[string]interface{})

	// Handle pointer fields with nil checking
	if args.PostType != nil {
		updateData["post_type"] = *args.PostType
	}
	if args.Title != nil {
		updateData["title"] = *args.Title
	}
	if args.Description != nil {
		updateData["description"] = *args.Description
	}

	if args.HiveDatabaseID != 0 {
		updateData["hive_id"] = args.HiveDatabaseID
	}
	updateData["allow_comment"] = args.AllowComment
	updateData["agreed_tc"] = args.AgreedTC

	if args.DescriptionMedia != nil {
		updateData["description_media"] = pq.StringArray(args.DescriptionMedia)
	}

	res := p.db.WithContext(ctx).Model(&model.Draft{}).Where("document_id = ?", documentID).Updates(updateData)
	if res.Error != nil {
		return res.Error
	}
	rowsAffected := res.RowsAffected
	if rowsAffected == 0 {
		return errors.New("no such draft exists")
	}
	return nil
}

func (p *PostgresStore) ListDrafts(ctx context.Context, userID string, hiveID *string) ([]model.ListDraftsResponse, error) {
	var drafts []model.ListDraftsResponse

	if userID == "" {
		return nil, errorsx.NewBadRequestError(errors.New("user_id is required"))
	}

	query := p.db.WithContext(ctx).
		Model(&model.Draft{}).
		Where("author_id = ? AND status = ?", userID, model.PostStatusDraft)

	// Add hive filter if hiveID is provided
	if hiveID != nil && *hiveID != "" {
		// First get the hive database ID from document ID
		var hive model.Hive
		err := p.db.WithContext(ctx).
			Where("document_id = ?", *hiveID).
			First(&hive).Error
		if err != nil {
			return nil, err
		}
		query = query.Where("hive_id = ?", hive.ID)
	}

	err := query.Find(&drafts).Error
	if err != nil {
		return nil, err
	}
	return drafts, nil
}

func (p *PostgresStore) GetPostByDocumentID(ctx context.Context, documentID string) (*model.Post, error) {
	var post model.Post
	err := p.db.WithContext(ctx).
		Where("document_id = ?", documentID).
		First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (p *PostgresStore) GetDraftByDocumentID(ctx context.Context, documentID string) (*model.Draft, error) {
	var draft model.Draft
	err := p.db.WithContext(ctx).
		Where("document_id = ?", documentID).
		First(&draft).Error
	if err != nil {
		return nil, err
	}
	return &draft, nil
}

func (p *PostgresStore) HidePost(ctx context.Context, userID string, postID string) error {
	post, err := p.GetPostByDocumentID(ctx, postID)
	if err != nil {
		return err
	}

	hiddenPost := model.HiddenPost{
		UserID: userID,
		PostID: post.ID,
	}

	err = p.db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, post.ID).
		FirstOrCreate(&hiddenPost).Error

	return err
}

func (p *PostgresStore) GetTrendingPosts(ctx context.Context, userID, onboardingStatus *string, hiveID string, offset *int, limit *int) (int64, []model.ListPostsResponse, error) {
	var postCount int64
	var posts []model.ListPostsResponse

	query := p.db.WithContext(ctx).
		Model(&model.Post{})

	if userID != nil && *userID != "" {
		query = query.Select("posts.*, hives.document_id as hive_document_id, CASE WHEN likes.user_id IS NOT NULL THEN true ELSE false END as is_liked").
			Joins("LEFT JOIN hives ON posts.hive_id = hives.id").
			Joins("LEFT JOIN likes ON posts.id = likes.post_id AND likes.user_id = ?", *userID)
	} else {
		query = query.Select("posts.*, hives.document_id as hive_document_id").
			Joins("LEFT JOIN hives ON posts.hive_id = hives.id")
	}

	query = query.Where("hives.document_id = ? AND posts.status = ?", hiveID, model.PostStatusPublished).
		Order(`
			CASE 
				WHEN (SELECT SUM(p.like_count + p.comment_count) 
					FROM posts p 
					WHERE p.hive_id = hives.id) = 0 
				THEN posts.created_at 
			END DESC,
			(posts.like_count + posts.comment_count) DESC
    	`)

	// Apply post type filtering based on user authentication and onboarding status
	if userID == nil || *userID == "" {
		// For unauthenticated users, show only public posts
		query = query.Where("posts.post_type = ?", model.PostTypePublic)
	} else {
		// For authenticated users, apply filtering based on onboarding status
		if onboardingStatus != nil && *onboardingStatus == "engaged" {
			// Engaged users: show public + private_hivemindd posts + private posts if user is member of hive
			query = query.Where(`
				posts.post_type = ? OR 
				posts.post_type = ? OR 
				(posts.post_type = ? AND EXISTS (
					SELECT 1 FROM hive_members 
					WHERE hive_members.user_id = ? 
					AND hive_members.hive_id = posts.hive_id
					AND hive_members.deleted_at IS NULL
				))`,
				model.PostTypePublic,
				model.PostTypePrivateHivemindd,
				model.PostTypePrivate,
				*userID)
		} else if onboardingStatus != nil && *onboardingStatus == "verified" {
			// Verified users: show all types of posts
			// No additional filtering needed
		} else {
			// Default case for other onboarding statuses: show only public posts
			query = query.Where("posts.post_type = ?", model.PostTypePublic)
		}
	}

	if userID != nil && *userID != "" {
		query = query.Where("posts.id NOT IN (SELECT post_id FROM reports WHERE reporter_id = ?)", *userID)
		query = query.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", *userID)
	}

	err := query.Count(&postCount).Error
	if err != nil {
		return 0, nil, err
	}

	if offset != nil && limit != nil {
		query = query.Offset(*offset).Limit(*limit)
	} else {
		query = query.Limit(3)
	}

	err = query.Find(&posts).Error
	if err != nil {
		return 0, nil, err
	}

	return postCount, posts, nil
}
