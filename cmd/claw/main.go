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
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please export the ZHIPU_API_KEY environment variable first")
	}

	workDir, _ := os.Getwd()

	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")
	registry := tools.NewRegistry()

	// Register the minimal tool set
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))

	// Instantiate the core engine with the slow-thinking phase off: YOLO fast mode
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// Issue a task that needs a sequence of real actions
	prompt := `
    Please do the following:
    1. Use bash to check the Go version on my computer.
    2. Write a simple helloworld.go file that prints "Hello, go-tiny-claw!".
    3. Use bash to build and run this Go file and confirm it works.
    `

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}
