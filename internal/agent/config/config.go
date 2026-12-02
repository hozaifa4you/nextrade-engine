package config

import (
	"context"
	"errors"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
)

type Config struct {
	APIKey  string
	Model   string
	BaseURL string
}

func EnvOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func GetLLMConfig() Config {
	return Config{
		APIKey:  EnvOrDefault("OPENROUTER_API_KEY", ""),
		Model:   EnvOrDefault("OPENROUTER_MODEL", "deepseek/deepseek-v4.1-flash-1017"),
		BaseURL: EnvOrDefault("OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1"),
	}
}

func GetChatModelConfig() (*openai.ChatModel, error) {
	cfg := GetLLMConfig()
	if cfg.APIKey == "" {
		return nil, errors.New("OPENROUTER_API_KEY is required")
	}

	chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})

	if err != nil {
		return nil, err
	}

	return chatModel, nil
}
