package model

import (
	"OnCallAgent/pkg/config"
	"context"
	"github.com/cloudwego/eino-ext/components/model/openai"
)

func NewOpenaiModel(ctx context.Context, config *config.Config) (*openai.ChatModel, error) {
	return openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  config.OpenAI.APIKey,
		Model:   config.OpenAI.Model,
		BaseURL: config.OpenAI.APIBase,
	})
}
