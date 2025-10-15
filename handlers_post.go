package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/auth"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

const (
	ErrFailedToParseJSONRequest = "failed to parse JSON request"
	ErrUserNotAuthenticated     = "User not authenticated"
)

func (s *Service) CreatePost(c *gin.Context) {
	ctx := c.Request.Context()
	userIDFromJWT := ginutil.UserIDFromJWT(c)

	var req CreatePostRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, ErrFailedToParseJSONRequest)
		return
	}

	var postStatus string
	if req.PostStatus != nil {
		postStatus = string(*req.PostStatus)
	} else {
		postStatus = "draft"
	}

	var hiveID string
	if req.HiveID != nil {
		hiveID = *req.HiveID
	}

	var allowComment bool
	if req.AllowComment != nil {
		allowComment = *req.AllowComment
	}

	modelReq := model.CreatePostRequest{
		PostType:     model.PostType(req.PostType),
		PostStatus:   model.PostStatus(postStatus),
		HiveID:       hiveID,
		Title:        req.Title,
		Description:  req.Description,
		HoneyCombs:   []*string{},
		AllowComment: allowComment,
		AgreedTC:     req.AgreedTC,
		ScheduledAt:  req.ScheduledAt,
		AuthorID:     userIDFromJWT,
	}

	if req.HoneyCombs != nil {
		honeyCombs := make([]*string, len(*req.HoneyCombs))
		for i, hc := range *req.HoneyCombs {
			honeyCombs[i] = &hc
		}
		modelReq.HoneyCombs = honeyCombs
	}

	postID, err := s.HiveService.CreatePost(ctx, modelReq)
	if err != nil {
		errMsg := "failed to create post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, map[string]string{"DocumentId": postID}, "Post created successfully")
}

func (s *Service) GetPost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	var userID *string

	userIDFromJWT := ginutil.UserIDFromJWT(c)
	if userIDFromJWT != "" {
		userID = &userIDFromJWT
	}

	post, err := s.HiveService.GetPost(ctx, documentID, userID, getOnboardingStatus(c))
	if err != nil {
		errMsg := "failed to get post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	if post == nil {
		errMsg := "failed to get post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, errorsx.NewNotFoundError(err))
		return
	}

	ginutil.JSON(c, convertToGetPostResponse(post), "Post retrieved successfully")
}

func (s *Service) GetDraft(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userIDFromJWT := ginutil.UserIDFromJWT(c)

	draft, err := s.HiveService.GetDraft(ctx, documentID, userIDFromJWT, getOnboardingStatus(c))
	if err != nil {
		errMsg := "failed to get draft"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToGetDraftResponse(draft), "Draft retrieved successfully")
}

func (s *Service) UpdatePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userIDFromJWT := ginutil.UserIDFromJWT(c)

	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, ErrFailedToParseJSONRequest)
		return
	}

	modelReq := model.UpdatePostRequest{
		Description: req.Description,
		AgreedTC:    req.AgreedTC,
	}

	err := s.HiveService.UpdatePost(ctx, documentID, userIDFromJWT, modelReq)
	if err != nil {
		errMsg := "failed to update post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post updated successfully")
}

func (s *Service) UpdateDraft(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userIDFromJWT := ginutil.UserIDFromJWT(c)

	var req UpdateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, ErrFailedToParseJSONRequest)
		return
	}

	modelReq := model.UpdateDraftRequest{
		Title:        req.Title,
		HiveID:       *req.HiveID,
		Description:  req.Description,
		HoneyCombs:   []*string{},
		AllowComment: *req.AllowComment,
		AgreedTC:     req.AgreedTC,
	}

	if req.HoneyCombs != nil {
		honeyCombs := make([]*string, len(*req.HoneyCombs))
		for i, hc := range *req.HoneyCombs {
			honeyCombs[i] = &hc
		}
		modelReq.HoneyCombs = honeyCombs
	}

	err := s.HiveService.UpdateDraft(ctx, documentID, userIDFromJWT, modelReq)
	if err != nil {
		errMsg := "failed to update draft"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Draft updated successfully")
}

func (s *Service) DeletePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.DeletePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to delete post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post deleted successfully")
}

func (s *Service) DeleteDraft(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.DeleteDraft(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to delete draft"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Draft deleted successfully")
}

func (s *Service) GetDrafts(c *gin.Context, params GetDraftsParams) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	drafts, err := s.HiveService.GetDrafts(ctx, params.HiveID, userID)
	if err != nil {
		errMsg := "failed to get drafts"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToListDraftsResponse(drafts), "Drafts retrieved successfully")
}

func (s *Service) GetPosts(c *gin.Context, hiveID string, params GetPostsParams) {
	ctx := c.Request.Context()
	userIDFromJWT := ginutil.UserIDFromJWT(c)

	var userID *string
	if userIDFromJWT != "" {
		userID = &userIDFromJWT
	}

	sortOrder := "desc"
	if params.SortOrder != nil {
		sortOrder = string(*params.SortOrder)
	}

	offset := 0
	limit := 10

	if params.Offset != nil {
		offset = *params.Offset
	}
	if params.Limit != nil {
		limit = *params.Limit
	}

	posts, err := s.HiveService.GetPosts(ctx, hiveID, userID, getOnboardingStatus(c), sortOrder, offset, limit)
	if err != nil {
		errMsg := "failed to get posts"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToListPostsResponse(posts), "Posts retrieved successfully")
}

func (s *Service) HidePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	if userID == "" {
		ginutil.JSONError(c, http.StatusUnauthorized, nil, ErrUserNotAuthenticated)
		return
	}

	err := s.HiveService.HidePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to hide post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post hidden successfully")
}

func convertToGetPostResponse(post *model.GetPostResponse) *GetPostResponse {
	if post == nil {
		return nil
	}

	honeycombs := make([]Honeycomb, len(post.HoneyCombs))
	for i, hc := range post.HoneyCombs {
		honeycombs[i] = Honeycomb{
			DocumentId: hc.DocumentID,
			Name:       hc.Name,
		}
	}

	var author Author
	if post.Author != nil && post.Author.BasicInfo != nil {
		author = Author{
			AuthorID:  post.AuthorID,
			FirstName: &post.Author.BasicInfo.FirstName,
			LastName:  &post.Author.BasicInfo.LastName,
			Username:  &post.Author.BasicInfo.Username,
			Avatar:    &post.Author.BasicInfo.Avatar,
		}
	} else {
		author = Author{
			AuthorID: post.AuthorID,
		}
	}

	return &GetPostResponse{
		DocumentID:   post.DocumentID,
		PostType:     PostType(post.PostType),
		PostStatus:   PostStatus(post.PostStatus),
		HiveID:       post.HiveID,
		HiveName:     post.HiveName,
		Title:        post.Title,
		Description:  post.Description,
		HoneyCombs:   honeycombs,
		AllowComment: post.AllowComment,
		AgreedTC:     post.AgreedTC,
		ScheduledAt:  post.ScheduledAt,
		Author:       author,
		IsFollowing:  post.IsFollowing,
		IsCreator:    post.IsCreator,
		IsLiked:      post.IsLiked,
		IsSaved:      post.IsSaved,
	}
}

func convertToGetDraftResponse(draft *model.GetDraftResponse) *GetDraftResponse {
	if draft == nil {
		return nil
	}

	honeycombs := make([]Honeycomb, len(draft.HoneyCombs))
	for i, hc := range draft.HoneyCombs {
		honeycombs[i] = Honeycomb{
			DocumentId: hc.DocumentID,
			Name:       hc.Name,
		}
	}

	return &GetDraftResponse{
		DocumentID:   draft.DocumentID,
		PostType:     PostType(draft.PostType),
		PostStatus:   PostStatus(draft.PostStatus),
		HiveID:       draft.HiveID,
		HiveName:     draft.HiveName,
		Title:        draft.Title,
		Description:  draft.Description,
		HoneyCombs:   honeycombs,
		AllowComment: draft.AllowComment,
		AgreedTC:     draft.AgreedTC,
		ScheduledAt:  draft.ScheduledAt,
	}
}

func convertToListPostsResponse(posts []model.ListPostsResponse) []ListPostsResponse {
	if posts == nil {
		return nil
	}

	result := make([]ListPostsResponse, len(posts))
	for i, post := range posts {
		// Convert honeycombs
		honeycombs := make([]Honeycomb, len(post.HoneyCombs))
		for j, hc := range post.HoneyCombs {
			honeycombs[j] = Honeycomb{
				DocumentId: hc.DocumentID,
				Name:       hc.Name,
			}
		}

		var author Author
		if post.Author != nil && post.Author.BasicInfo != nil {
			author = Author{
				AuthorID:  post.AuthorID,
				FirstName: &post.Author.BasicInfo.FirstName,
				LastName:  &post.Author.BasicInfo.LastName,
				Username:  &post.Author.BasicInfo.Username,
				Avatar:    &post.Author.BasicInfo.Avatar,
			}
		} else {
			author = Author{
				AuthorID: post.AuthorID,
			}
		}

		result[i] = ListPostsResponse{
			DocumentID:       post.DocumentID,
			HiveID:           post.HiveID,
			Title:            post.Title,
			Description:      post.Description,
			HoneyCombs:       honeycombs,
			AllowComment:     post.AllowComment,
			LikeCount:        post.LikeCount,
			CommentCount:     post.CommentCount,
			PostedAt:         post.PostedAt,
			Author:           author,
			IsFollowing:      post.IsFollowing,
			IsCreator:        post.IsCreator,
			IsLiked:          post.IsLiked,
			IsSaved:          post.IsSaved,
			ShortDescription: post.ShortDescription,
		}
	}
	return result
}

func convertToListDraftsResponse(drafts []model.ListDraftsResponse) []ListDraftsResponse {
	result := make([]ListDraftsResponse, len(drafts))
	for i, draft := range drafts {
		result[i] = ListDraftsResponse{
			DocumentID: draft.DocumentID,
			Title:      draft.Title,
			UpdatedAt:  draft.UpdatedAt,
		}
	}
	return result
}

func (s *Service) GetTrendingPosts(c *gin.Context, params GetTrendingPostsParams) {
	var userID *string
	userIDFromJWT := ginutil.UserIDFromJWT(c)
	if userIDFromJWT != "" {
		userID = &userIDFromJWT
	}

	postCount, posts, err := s.HiveService.GetTrendingPosts(c.Request.Context(), userID, getOnboardingStatus(c), params.HiveID, params.Offset, params.Limit)
	if err != nil {
		errMsg := "failed to get trending posts"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       convertToListPostsResponse(posts),
		"error":      false,
		"message":    "Success",
		"status":     http.StatusOK,
		"totalCount": postCount,
	})
}

func getOnboardingStatus(c *gin.Context) *string {
	claims := auth.GetClaims(c)
	if claims != nil {
		return &claims.OnboardingStatus
	}
	return nil
}

func (s *Service) GetPostOgPreview(c *gin.Context, params GetPostOgPreviewParams) {
	var userID *string
	userIDFromJWT := ginutil.UserIDFromJWT(c)
	if userIDFromJWT != "" {
		userID = &userIDFromJWT
	}

	var onboardingStatus *string
	onboardingStatusFromJWT := getOnboardingStatus(c)
	if onboardingStatusFromJWT != nil {
		onboardingStatus = onboardingStatusFromJWT
	}

	postID := ""
	if params.DocumentID != nil {
		postID = *params.DocumentID
	}

	postOgPreview := s.HiveService.GetPostOgPreview(c.Request.Context(), postID, userID, onboardingStatus)

	c.Data(http.StatusOK, "text/html", []byte(postOgPreview))
}
