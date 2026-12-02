package main

import (
	"context"
	"log"
	"time"

	"nextrade-engine/internal/agent"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	log.Println("Waiting for AI response...")

	answer, err := agent.SequentialAgentRun(ctx, []adk.Message{schema.UserMessage("What is the current price of EURUSD?")})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("AI agent response:", answer)
}
