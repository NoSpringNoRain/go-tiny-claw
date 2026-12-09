// cmd/claw/main.go
package main

import (
	"context"
	"log"
	"os"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

func main() {
	// Make sure ZHIPU_API_KEY is set
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please export the ZHIPU_API_KEY environment variable first")
	}

	// 1. Get the workspace's physical boundary
	workDir, _ := os.Getwd()

	// 2. Initialize the real "brain" (pointing to Zhipu GLM-4.5, using the OpenAI adapter from the previous lesson)
	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")

	// 3. Initialize the real Tool Registry
	registry := tools.NewRegistry()

	// 4. Register the real ReadFile tool in the registry
	readFileTool := tools.NewReadFileTool(workDir)
	registry.Register(readFileTool)

	// 5. Instantiate the core engine; the task is simple, so disable the thinking phase (EnableThinking = false) for speed
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// 6. Issue a task that can only be completed with a real tool
	prompt := "Please use a tool to read the contents of hello.txt in the current workspace directory, and summarize what it says in one sentence."

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}
