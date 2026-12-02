package agent

import (
	"context"
	"errors"
	"nextrade-engine/internal/agent/config"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type PriceInput struct {
	Symbol string `json:"symbol" jsonschema:"description=Trading symbol such as EURUSD"`
}

func getPrice(ctx context.Context, input PriceInput) (string, error) {
	return "DEMO price (not a real market price) for " + input.Symbol + ": 1.34224", nil
}

func RunAgent(ctx context.Context, messages []adk.Message) (string, error) {
	chatModel, err := config.GetChatModelConfig()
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
		if message.Role == schema.Assistant && len(message.ToolCalls) == 0 {
			answer = message.Content
		}
	}

	if answer == "" {
		return "", errors.New("agent returned no answer")
	}
	return answer, nil
}

func priceAgent(ctx context.Context) (adk.Agent, error) {
	chatModel, err := config.GetChatModelConfig()
	if err != nil {
		return nil, err
	}

	assistant, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "price_agent",
		Description: "Get the current price for a trading symbol",
		Instruction: "Get the current price of a trading symbol using the get_price tool. If the price is a demo, say so clearly. Never make up a price.",
		Model:       chatModel,
	})
	if err != nil {
		return nil, err
	}
	return assistant, nil
}

func searchAgent(ctx context.Context) (adk.Agent, error) {
	chatModel, err := config.GetChatModelConfig()
	if err != nil {
		return nil, err
	}

	assistant, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "search_agent",
		Description: "Search news related context for trading symbols",
		Instruction: "Search news related context for trading symbols. If the price is a demo, say so clearly. Never make up a price.",
		Model:       chatModel,
	})
	if err != nil {
		return nil, err
	}

	return assistant, nil
}

func tradeAgent(ctx context.Context) (adk.Agent, error) {
	chatModel, err := config.GetChatModelConfig()
	if err != nil {
		return nil, err
	}

	assistant, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "trade_agent",
		Description: "Execute trades based on the current price and news context for trading symbols",
		Instruction: "Execute trades based on the current price and news context for trading symbols. If the price is a demo, say so clearly. Never make up a price.",
		Model:       chatModel,
	})
	if err != nil {
		return nil, err
	}
	return assistant, nil
}

func SequentialAgentRun(ctx context.Context, messages []adk.Message) (string, error) {
	price, err := priceAgent(ctx)
	if err != nil {
		return "", err
	}

	search, err := searchAgent(ctx)
	if err != nil {
		return "", err
	}

	trade, err := tradeAgent(ctx)
	if err != nil {
		return "", err
	}

	pipeline, err := adk.NewSequentialAgent(ctx, &adk.SequentialAgentConfig{
		Name:        "trade_agent",
		Description: "You have to get the current price of a trading symbol, search news related context for trading symbols, and execute trades based on the current price and news context for trading symbols. If the price is a demo, say so clearly. Never make up a price.",
		SubAgents:   []adk.Agent{price, search, trade},
	})
	if err != nil {
		return "", err
	}

	events := pipeline.Run(ctx, &adk.AgentInput{Messages: messages})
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
		if message.Role == schema.Assistant && len(message.ToolCalls) == 0 {
			answer = message.Content
		}
	}

	return answer, nil
}
