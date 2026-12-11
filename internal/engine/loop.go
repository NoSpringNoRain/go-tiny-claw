// internal/engine/loop.go
package engine

import (
	"context"
	"fmt"
	"log"
	"sync"

	ctxpkg "github.com/NoSpringNoRain/go-tiny-claw/internal/context" // the new context package
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

type AgentEngine struct {
	provider       provider.LLMProvider
	registry       tools.Registry
	WorkDir        string
	EnableThinking bool
	composer       *ctxpkg.PromptComposer // the engine owns a prompt composer
}

func NewAgentEngine(p provider.LLMProvider, r tools.Registry, workDir string, enableThinking bool) *AgentEngine {
	return &AgentEngine{
		provider:       p,
		registry:       r,
		WorkDir:        workDir,
		EnableThinking: enableThinking,
		composer:       ctxpkg.NewPromptComposer(workDir), // create the composer
	}
}

func (e *AgentEngine) Run(ctx context.Context, userPrompt string, reporter Reporter) error {
	log.Printf("[Engine] Engine started, workspace locked to: %s\n", e.WorkDir)

	// Build the system prompt dynamically instead of using a hard-coded prompt
	systemMsg := e.composer.Build()

	contextHistory := []schema.Message{
		systemMsg, // core rules, AGENTS.md and skills
		{Role: schema.RoleUser, Content: userPrompt},
	}

	turnCount := 0

	for {
		turnCount++
		availableTools := e.registry.GetAvailableTools()

		// ================= Phase 1: Thinking =================
		if e.EnableThinking {
			if reporter != nil {
				// [Reporter]: slow thinking starts
				reporter.OnThinking(ctx)
			}

			thinkResp, err := e.provider.Generate(ctx, contextHistory, nil)
			if err != nil {
				return fmt.Errorf("thinking generation failed: %w", err)
			}
			if thinkResp.Content != "" {
				contextHistory = append(contextHistory, *thinkResp)
			}
		}

		// ================= Phase 2: Action =================
		actionResp, err := e.provider.Generate(ctx, contextHistory, availableTools)
		if err != nil {
			return fmt.Errorf("action generation failed: %w", err)
		}

		contextHistory = append(contextHistory, *actionResp)

		if actionResp.Content != "" && reporter != nil {
			// [Reporter]: emit an interim summary or the final reply
			reporter.OnMessage(ctx, actionResp.Content)
		}

		// ================= Exit check and concurrency control =================
		if len(actionResp.ToolCalls) == 0 {
			break
		}

		observationMsgs := make([]schema.Message, len(actionResp.ToolCalls))
		var wg sync.WaitGroup

		for i, toolCall := range actionResp.ToolCalls {
			wg.Add(1)

			go func(idx int, call schema.ToolCall) {
				defer wg.Done()

				if reporter != nil {
					// [Reporter]: announce the tool about to run
					reporter.OnToolCall(ctx, call.Name, string(call.Arguments))
				}

				result := e.registry.Execute(ctx, call)

				if reporter != nil {
					// Large outputs (e.g. big file reads) would make chat messages too long, so we report a shortened version
					// Note: observationMsgs sent to the LLM still contain the full output; only the human-facing Reporter sees the truncated version
					displayOutput := result.Output
					if len(displayOutput) > 200 {
						displayOutput = displayOutput[:200] + "... (truncated)"
					}
					// [Reporter]: report the tool's result
					reporter.OnToolResult(ctx, call.Name, displayOutput, result.IsError)
				}

				observationMsgs[idx] = schema.Message{
					Role:       schema.RoleUser,
					Content:    result.Output,
					ToolCallID: call.ID,
				}
			}(i, toolCall)
		}

		wg.Wait()

		for _, obs := range observationMsgs {
			contextHistory = append(contextHistory, obs)
		}
	}

	return nil
}
