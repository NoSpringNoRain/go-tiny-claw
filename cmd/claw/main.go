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
		log.Fatal("Please set the ZHIPU_API_KEY environment variable")
	}

	workDir, _ := os.Getwd()
	workDir += "/workspace"

	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")
	registry := tools.NewRegistry()

	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))
	registry.Register(tools.NewEditFileTool(workDir))

	// Create the engine with slow thinking enabled
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)
	// Use the terminal reporter
	reporter := engine.NewTerminalReporter()

	prompt := `
    Create a ping.go in the current directory that serves a simple HTTP ping endpoint.
    When you're done, commit the code with git.
    `

	err := eng.Run(context.Background(), prompt, reporter)
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}
