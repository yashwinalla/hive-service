package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) SavePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.SavePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to save post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post saved successfully")
}

func (s *Service) UnsavePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.UnsavePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to unsave post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post unsaved successfully")
}

func (s *Service) GetSavedPosts(c *gin.Context, params GetSavedPostsParams) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	offset := 0
	limit := 10

	if params.Offset != nil {
		offset = *params.Offset
	}
	if params.Limit != nil {
		limit = *params.Limit
	}

	savedPosts, err := s.HiveService.GetSavedPosts(ctx, userID, offset, limit)
	if err != nil {
		errMsg := "failed to get saved posts"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToGetSavedPostsResponse(savedPosts), "Saved posts retrieved successfully")
}

func convertToGetSavedPostsResponse(savedPosts []model.GetSavedPostsResponse) []GetSavedPostsResponse {
	if savedPosts == nil {
		return nil
	}

	result := make([]GetSavedPostsResponse, len(savedPosts))
	for i, post := range savedPosts {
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

		result[i] = GetSavedPostsResponse{
			DocumentID:  post.DocumentID,
			HiveID:      post.HiveID,
			HiveName:    post.HiveName,
			Title:       post.Title,
			Description: post.Description,
			HoneyCombs:  honeycombs,
			PostedAt:    post.PostedAt,
			Author:      author,
		}
	}
	return result
}
