package main

import (
	"context"
	"log"
	"os"
	"time"

	"nextrade-engine/internal/agent"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

func main() {
	chatModel, err := agent.New(context.Background(), agent.Config{
		APIKey:  os.Getenv("OPENROUTER_API_KEY"),
		Model:   envOrDefault("OPENROUTER_MODEL", "deepseek/deepseek-v4.1-flash-1017"),
		BaseURL: envOrDefault("OPENROUTER_BASE_URL", ""),
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	events := chatModel.Run(ctx, &adk.TypedAgentInput[*schema.Message]{
		Messages: []*schema.Message{schema.UserMessage("What is the current price of EURUSD?")},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	log.Println("Waiting for AI response...")

	for {
		event, ok := events.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			log.Fatal(event.Err)
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			message, err := event.Output.MessageOutput.GetMessage()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("AI agent response: ", message.Content)
		}
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
