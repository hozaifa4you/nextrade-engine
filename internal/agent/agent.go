package agent

import (
	"context"
	"errors"
	"nextrade-engine/internal/config"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type Config struct {
	APIKey  string
	Model   string
	BaseURL string
}

func New(ctx context.Context) (*openai.ChatModel, error) {
	cfg := Config{
		APIKey:  os.Getenv("OPENROUTER_API_KEY"),
		Model:   config.EnvOrDefault("OPENROUTER_MODEL", "deepseek/deepseek-v4.1-flash-1017"),
		BaseURL: config.EnvOrDefault("OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1"),
	}
	if cfg.APIKey == "" {
		return nil, errors.New("OPENROUTER_API_KEY is required")
	}

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}

	return chatModel, nil
}

type PriceInput struct {
	Symbol string `json:"symbol" jsonschema:"description=Trading symbol such as EURUSD"`
}

func getPrice(ctx context.Context, input PriceInput) (string, error) {
	return "DEMO price (not a real market price) for " + input.Symbol + ": 1.34224", nil
}

func RunAgent(ctx context.Context, messages []adk.Message) (string, error) {
	chatModel, err := New(ctx)
	if err != nil {
		return "", err
	}

	priceTool, err := utils.InferTool("get_price", "Get the current price of a trading symbol", getPrice)
	if err != nil {
		return "", err
	}

	assistant, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Model:       chatModel,
		Name:        "Assistant",
		Description: "Answers questions about the price of EURUSD.",
		Instruction: "Use the get_price tool for prices. If the price is a demo, say so clearly. Never make up a price.",
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{priceTool},
			},
		},
	})
	if err != nil {
		return "", err
	}

	events := assistant.Run(ctx, &adk.AgentInput{Messages: messages})

	answer := ""
	for {
		event, ok := events.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return "", event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}
		message, err := event.Output.MessageOutput.GetMessage()
		if err != nil {
			return "", err
		}
		// Skip tool calls and tool results; keep the final reply.
		if message.Role == schema.Assistant && len(message.ToolCalls) == 0 {
			answer = message.Content
		}
	}

	if answer == "" {
		return "", errors.New("agent returned no answer")
	}
	return answer, nil
}

func planAgent()   {}
func searchAgent() {}
func tradeAgent()  {}

func SequentialAgentRun(ctx context.Context, messages []adk.Message) (string, error) {
	pipeline, err := adk.NewSequentialAgent(ctx, &adk.SequentialAgentConfig{
		Name:      "trade_agent",
		SubAgents: []adk.Agent{planAgent, searchAgent, tradeAgent},
	})
	if err != nil {
		return "", err
	}

	return "fooo", nil
}
