package main

import (
	"context"
	"log"
	"os"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	//"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	//"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

// ==========================================
// 1. Mock LLM Provider
// ==========================================
type mockProvider struct {
	turn int
}

func (m *mockProvider) Generate(ctx context.Context, msgs []schema.Message, _ []schema.ToolDefinition) (*schema.Message, error) {
	m.turn++
	if m.turn == 1 {
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "Let me check on files in current directory...",
			ToolCalls: []schema.ToolCall{
				{ID: "call_123", Name: "bash", Arguments: []byte(`{"command": "ls -la"}`)},
			},
		}, nil
	}

	return &schema.Message{
		Role:    schema.RoleAssistant,
		Content: "I got the file list. Task completed!",
	}, nil
}

// ==========================================
// 2. Mock Tool Registry
// ==========================================
type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition { return nil }

func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "-rw-r--r--  1 user group  234 Oct 24 10:00 main.go\n",
		IsError:    false,
	}
}

// ==========================================
// 3. Test Engine
// ==========================================
func main() {
	workDir, _ := os.Getwd()

	p := &mockProvider{}
	r := &mockRegistry{}

	eng := engine.NewAgentEngine(p, r, workDir)

	err := eng.Run(context.Background(), "Check files in current directory")
	if err != nil {
		log.Fatalf("Engine error: %v", err)
	}
}
