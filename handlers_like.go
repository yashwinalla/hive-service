package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) LikePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.LikePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to like post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post liked successfully")
}

func (s *Service) UnlikePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.UnlikePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to unlike post"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post unliked successfully")
}
