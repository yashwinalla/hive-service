package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hivemindd/hive-service/internal/model"
	"github.com/hivemindd/kit/errorsx"
	"github.com/hivemindd/kit/ginutil"
	"go.uber.org/zap"
)

func (s *Service) CreateReport(c *gin.Context, documentID string) {
	ctx := c.Request.Context()
	userID := ginutil.UserIDFromJWT(c)

	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.JSONError(c, http.StatusBadRequest, nil, "failed to parse JSON request")
		return
	}
	modelReq := model.ReportRequest{
		PostID:      documentID,
		Reason:      req.Reason,
		Description: req.Description,
		AgreedTC:    req.AgreedTC,
		ReporterID:  userID,
	}

	err := s.HiveService.CreateReport(ctx, modelReq)
	if err != nil {
		errMsg := "failed to create report"
		s.Logger.Error(errMsg, zap.Error(err))
		errorsx.HandleError(c, err)
		return
	}

	ginutil.JSON(c, nil, "Report created successfully")
}
