package main

import (
	"context"
	"log"
	"os"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// Upgraded Mock Provider
type mockProvider struct {
	turn int
}

func (m *mockProvider) Generate(ctx context.Context, msgs []schema.Message, tools []schema.ToolDefinition) (*schema.Message, error) {
	// If the tool list is empty, this is the engine's Phase 1: Thinking stage
	if len(tools) == 0 {
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "[Reasoning] The goal is to check the files. I can't just guess blindly; I need to call the bash tool to run ls first, see what's in the current directory, and then decide.",
		}, nil
	}

	// If the tool list is not empty, this is Phase 2: Action stage
	m.turn++
	if m.turn == 1 {
		// First Action round: follow the earlier Thinking and call the tool precisely
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "I'm going to carry out the step I just planned.",
			ToolCalls: []schema.ToolCall{
				{ID: "call_123", Name: "bash", Arguments: []byte(`{"command": "ls -la"}`)},
			},
		}, nil
	}

	// Second Action round: summarize and exit
	return &schema.Message{
		Role:    schema.RoleAssistant,
		Content: "Based on the tool's result, I can see main.go. Task completed successfully!",
	}, nil
}

type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition {
	// Return a fake tool definition list so Phase 2 can detect tools
	return []schema.ToolDefinition{{Name: "bash"}}
}

func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "-rw-r--r--  1 user group  234 Oct 24 10:00 main.go\n",
		IsError:    false,
	}
}

func main() {
	workDir, _ := os.Getwd()

	p := &mockProvider{}
	r := &mockRegistry{}

	// Create the engine with EnableThinking = true
	eng := engine.NewAgentEngine(p, r, workDir, true)

	err := eng.Run(context.Background(), "Help me check the files in the current directory")
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}
