package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) SearchHoneycombs(c *gin.Context, params SearchHoneycombsParams) {
	ctx := c.Request.Context()
	honeycombs, err := s.HiveService.SearchHoneycombs(ctx, params.Q, params.Offset, params.Limit)
	if err != nil {
		errMsg := "failed to search honeycombs"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	ginutil.JSON(c, convertToHoneycombsResp(honeycombs), "Honeycombs fetched successfully")
}
