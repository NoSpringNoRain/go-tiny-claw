// cmd/claw/main.go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/larksuite/oapi-sdk-go/v3/core/httpserverext"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/feishu"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

func main() {
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please set ZHIPU_API_KEY (export it or put it in .env)")
	}

	// 1. Initialize the LLM provider
	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")

	// 2. Register tools and create the engine (all chats share one working directory)
	workDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get working directory: %v", err)
	}
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))
	registry.Register(tools.NewEditFileTool(workDir))
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true) // enable slow thinking

	// 3. Initialize the Feishu bot event dispatcher
	bot := feishu.NewFeishuBot(eng)
	handler := httpserverext.NewEventHandlerFunc(bot.GetEventDispatcher())

	// 4. Register the route and start the HTTP server
	http.HandleFunc("/webhook/event", handler)

	port := ":48080"
	log.Printf("🚀 go-tiny-claw Feishu server started, listening on %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
