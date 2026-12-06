// cmd/claw/main.go
package main

import (
	"context"
	"log"
	"os"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/joho/godotenv"
)

// Fake tool registry (used to test the Provider's tool-call extraction)
type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition {
	return []schema.ToolDefinition{
		{
			Name:        "get_weather",
			Description: "Get the current weather for the specified city.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"city": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{"city"},
			},
		},
	}
}

func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	log.Printf("  -> [Mock tool execution] Running %s to fetch the weather...\n", call.Name)
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "API response: It is sunny today, temperature 25°C.",
		IsError:    false,
	}
}

func main() {
	// Load variables from .env if present; already-exported env vars take precedence.
	_ = godotenv.Load()

	// Make sure ZHIPU_API_KEY is set
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please export the ZHIPU_API_KEY environment variable first")
	}

	workDir, _ := os.Getwd()

	// 1. Initialize the real Provider "brain" (pointing to Zhipu GLM-4.5)
	// You can freely switch between NewZhipuClaudeProvider and NewZhipuOpenAIProvider; the behavior is identical!
	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")

	// 2. Inject the fake tool registry
	registry := &mockRegistry{}

	// 3. Instantiate and run the engine with EnableThinking = true (enables the slow-thinking phase!)
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// Set up the test task
	prompt := "I want to go running in Beijing. Can you check whether the weather is suitable?"

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}
