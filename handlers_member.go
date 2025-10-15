package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) JoinHive(c *gin.Context) {
	ctx := c.Request.Context()
	var req JoinHiveRequest
	err := c.BindJSON(&req)
	if err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, "failed to decode req")
		return
	}
	err = s.HiveService.JoinHive(ctx, req.HiveId, ginutil.UserIDFromJWT(c))
	if err != nil {
		errMsg := "failed to join hive"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	ginutil.JSON(c, nil, "Hive joined successfully")
}

func (s *Service) LeaveHive(c *gin.Context, hiveID string) {
	ctx := c.Request.Context()
	err := s.HiveService.LeaveHive(ctx, hiveID, ginutil.UserIDFromJWT(c))
	if err != nil {
		errMsg := "failed to leave hive"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	ginutil.JSON(c, nil, "Hive left successfully")
}

func (s *Service) GetHivesFollowing(c *gin.Context, params GetHivesFollowingParams) {
	ctx := c.Request.Context()
	hive, err := s.HiveService.GetHivesIFollow(ctx, ginutil.UserIDFromJWT(c), params.Offset, params.Limit)
	if err != nil {
		errMsg := "failed to get following hives"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}
	if len(hive) == 0 {
		ginutil.JSON(c, []HiveShortResp{}, "No hives found")
		return
	}
	ginutil.JSON(c, convertHiveToHiveShortResponse(hive), "Hives fetched successfully")
}

func convertHiveToHiveShortResponse(hives []model.HiveShortResponse) []HiveShortResp {
	result := make([]HiveShortResp, len(hives))
	for i, hive := range hives {
		result[i] = HiveShortResp{
			DocumentID: hive.DocumentID,
			Name:       hive.Name,
		}
	}
	return result
}
