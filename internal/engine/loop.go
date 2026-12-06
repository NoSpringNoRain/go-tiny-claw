package engine

import (
	"context"
	"fmt"
	"log"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

type AgentEngine struct {
	provider       provider.LLMProvider
	registry       tools.Registry
	WorkDir        string
	EnableThinking bool
}

func NewAgentEngine(p provider.LLMProvider, r tools.Registry, workDir string, enableThinking bool) *AgentEngine {
	return &AgentEngine{
		provider:       p,
		registry:       r,
		WorkDir:        workDir,
		EnableThinking: enableThinking,
	}
}

func (e *AgentEngine) Run(ctx context.Context, userPrompt string) error {
	log.Printf("[Engine] Engine started, workspace locked to: %s\n", e.WorkDir)
	log.Printf("[Engine] Slow-thinking mode (Thinking Phase): %v\n", e.EnableThinking)

	contextHistory := []schema.Message{
		{
			Role:    schema.RoleSystem,
			Content: "You are go-tiny-claw, an expert coding assistant. You have full access to tools in the workspace.",
		},
		{
			Role:    schema.RoleUser,
			Content: userPrompt,
		},
	}

	turnCount := 0

	for {
		turnCount++
		log.Printf("\n========== [Turn %d] Start ==========\n", turnCount)

		// Get all currently registered tool definitions
		availableTools := e.registry.GetAvailableTools()

		// ====================================================================
		// Phase 1: Slow thinking (Thinking) - withhold tools, force planning
		// ====================================================================
		if e.EnableThinking {
			log.Println("[Engine][Phase 1] Withholding tool access, forcing slow thinking and planning...")

			// Core mechanism: availableTools is passed as nil!
			// The model sees no JSON Schema, so it can only output its reasoning as plain text.
			thinkResp, err := e.provider.Generate(ctx, contextHistory, nil)
			if err != nil {
				return fmt.Errorf("Thinking phase generation failed: %w", err)
			}

			// If the model produced reasoning, append it to the context as an Assistant message
			if thinkResp.Content != "" {
				fmt.Printf("🧠 [Internal Thinking Trace]: %s\n", thinkResp.Content)
				contextHistory = append(contextHistory, *thinkResp)
			}
		}

		// ====================================================================
		// Phase 2: Action - restore tools, execute according to the plan
		// ====================================================================
		log.Println("[Engine][Phase 2] Tools restored, waiting for the model to act...")

		// contextHistory now includes the model's own Thinking Trace from the previous phase.
		// The model follows its own reasoning and uses the restored availableTools to make precise tool calls.
		actionResp, err := e.provider.Generate(ctx, contextHistory, availableTools)
		if err != nil {
			return fmt.Errorf("Action phase generation failed: %w", err)
		}

		contextHistory = append(contextHistory, *actionResp)

		if actionResp.Content != "" {
			fmt.Printf("🤖 [Public Reply]: %s\n", actionResp.Content)
		}

		// ====================================================================
		// Exit and execution logic (same as the previous lesson)
		// ====================================================================
		if len(actionResp.ToolCalls) == 0 {
			log.Println("[Engine] Model requested no tool calls; task complete.")
			break
		}

		log.Printf("[Engine] Model requested %d tool call(s)...\n", len(actionResp.ToolCalls))

		for _, toolCall := range actionResp.ToolCalls {
			log.Printf("  -> 🛠️ Executing tool: %s, arguments: %s\n", toolCall.Name, string(toolCall.Arguments))

			result := e.registry.Execute(ctx, toolCall)

			if result.IsError {
				log.Printf("  -> ❌ Tool execution error: %s\n", result.Output)
			} else {
				log.Printf("  -> ✅ Tool executed successfully (returned %d bytes)\n", len(result.Output))
			}

			// Append the tool's observation to the context for the next turn
			observationMsg := schema.Message{
				Role:       schema.RoleUser,
				Content:    result.Output,
				ToolCallID: toolCall.ID,
			}
			contextHistory = append(contextHistory, observationMsg)
		}
	}

	return nil
}
