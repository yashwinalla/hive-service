package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/internal/types"
	"go.uber.org/zap"
)

func GetHiveHoneycombsFromAi(ctx context.Context, config *config.Config, logger *zap.Logger, title string, description string) ([]types.Honeycomb, error) {
	var honeycombs []types.Honeycomb

	prompt := buildHiveHoneycombsFromAiPrompt(title, description)

	response, err := callAIAPI(config, logger, prompt)
	if err != nil {
		return []types.Honeycomb{}, err
	}
	if len(response.Choices) == 0 {
		errMsg := "no response choices returned from call to ai api"
		logger.Error(errMsg)
		return []types.Honeycomb{}, errors.New(errMsg)
	}

	jsonStr := response.Choices[0].Message.Content
	jsonStr = SanitizeInvalidEscapes(jsonStr)
	jsonStr = ExtractJSON(jsonStr)

	err = json.Unmarshal([]byte(jsonStr), &honeycombs)
	if err != nil {
		return []types.Honeycomb{}, fmt.Errorf("failed to unmarshal honeycombs: %w", err)
	}

	return honeycombs, nil
}
