package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) CreateComment(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.JSONError(c, 400, nil, "Invalid request body")
		return
	}

	err := s.HiveService.CreateComment(ctx, documentID, userID, req.Comment)
	if err != nil {
		errMsg := "failed to create comment"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Comment created successfully")
}

func (s *Service) GetComments(c *gin.Context, documentID string, params GetCommentsParams) {
	ctx := c.Request.Context()

	offset := 0
	limit := 10

	if params.Offset != nil {
		offset = *params.Offset
	}
	if params.Limit != nil {
		limit = *params.Limit
	}

	comments, err := s.HiveService.GetComments(ctx, documentID, offset, limit)
	if err != nil {
		errMsg := "failed to get comments"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, convertToGetCommentsResponse(comments), "Comments retrieved successfully")
}

func convertToGetCommentsResponse(comments []model.Comment) GetCommentsResponse {
	result := make(GetCommentsResponse, len(comments))
	for i, comment := range comments {
		var author *Author
		if comment.Author != nil && comment.Author.BasicInfo != nil {
			author = &Author{
				AuthorID:  comment.UserID,
				FirstName: &comment.Author.BasicInfo.FirstName,
				LastName:  &comment.Author.BasicInfo.LastName,
				Username:  &comment.Author.BasicInfo.Username,
				Avatar:    &comment.Author.BasicInfo.Avatar,
			}
		}

		result[i] = struct {
			Author    *Author   `json:"author,omitempty"`
			Comment   string    `json:"comment"`
			CreatedAt time.Time `json:"created_at"`
			UserId    string    `json:"user_id"`
		}{
			Author:    author,
			Comment:   comment.Comment,
			CreatedAt: comment.CreatedAt,
			UserId:    comment.UserID,
		}
	}

	return result
}
