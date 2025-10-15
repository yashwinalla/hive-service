package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) SharePost(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	err := s.HiveService.SharePost(ctx, documentID, userID)
	if err != nil {
		errMsg := "failed to share post"
		s.Logger.Error(errMsg, zap.Error(err), zap.String("documentID", documentID), zap.String("userID", userID))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Post shared successfully")
}
