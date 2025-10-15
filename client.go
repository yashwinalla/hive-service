package ai

import (
	"encoding/json"

	"github.com/go-resty/resty/v2"
	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/internal/types"

	"go.uber.org/zap"
)

func callAIAPI(config *config.Config, logger *zap.Logger, prompt string) (*types.ResponseFormat, error) {
	resp, err := resty.New().R().
		SetHeader("Authorization", "Bearer "+config.OpenRouterAPIKey).
		SetHeader("Content-Type", "application/json").
		SetBody(types.RequestBody{
			Model: config.LlmLiteModel,
			Messages: []types.Message{
				{Role: "user", Content: prompt},
			},
		}).
		Post(config.OpenRouterURL)
	if err != nil {
		logger.Error("Request to ai api failed",
			zap.Error(err))
		return nil, err
	}

	var response types.ResponseFormat
	err = json.Unmarshal(resp.Body(), &response)
	if err != nil {
		logger.Error("Failed to decode ai api response",
			zap.Error(err))
		return nil, err
	}

	return &response, nil
}
