// internal/engine/loop.go
package engine

import (
	"context"
	"fmt"
	"log"
	"sync"

	ctxpkg "github.com/NoSpringNoRain/go-tiny-claw/internal/context"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

type AgentEngine struct {
	provider       provider.LLMProvider
	registry       tools.Registry
	EnableThinking bool
}

// Note: the engine no longer has a WorkDir; the WorkDir now belongs to each Session.
func NewAgentEngine(p provider.LLMProvider, r tools.Registry, enableThinking bool) *AgentEngine {
	return &AgentEngine{
		provider:       p,
		registry:       r,
		EnableThinking: enableThinking,
	}
}

// Run takes a Session instead of a userPrompt
func (e *AgentEngine) Run(ctx context.Context, session *Session, reporter Reporter) error {
	log.Printf("[Engine] Resuming session [%s], workspace locked to: %s\n", session.ID, session.WorkDir)

	// Build the latest system prompt from this session's workspace
	composer := ctxpkg.NewPromptComposer(session.WorkDir)
	systemMsg := composer.Build()

	for {
		availableTools := e.registry.GetAvailableTools()

		// 1. [Context assembly]: system prompt + the last 6 messages as working memory
		// In practice tool results can be long, so 6-10 messages of working memory is usually enough for a coherent conversation
		workingMemory := session.GetWorkingMemory(6)

		var contextHistory []schema.Message
		contextHistory = append(contextHistory, systemMsg)
		contextHistory = append(contextHistory, workingMemory...)

		// 2. ================= Phase 1: Thinking =================
		if e.EnableThinking {
			if reporter != nil {
				reporter.OnThinking(ctx)
			}

			thinkResp, err := e.provider.Generate(ctx, contextHistory, nil)
			if err != nil {
				return fmt.Errorf("thinking phase failed: %w", err)
			}
			if thinkResp.Content != "" {
				// Persist the thinking to the session
				session.Append(*thinkResp)
				// Add it to this turn's temporary context for the action phase
				contextHistory = append(contextHistory, *thinkResp)
			}
		}

		// 3. ================= Phase 2: Action =================
		actionResp, err := e.provider.Generate(ctx, contextHistory, availableTools)
		if err != nil {
			return fmt.Errorf("action phase failed: %w", err)
		}

		// Persist the model's action response to the session
		session.Append(*actionResp)
		contextHistory = append(contextHistory, *actionResp)

		if actionResp.Content != "" && reporter != nil {
			reporter.OnMessage(ctx, actionResp.Content)
		}

		if len(actionResp.ToolCalls) == 0 {
			// No tool calls means the task is done: leave the ReAct loop and wait for the user's next message
			break
		}

		// 4. ================= Run tools concurrently =================
		observationMsgs := make([]schema.Message, len(actionResp.ToolCalls))
		var wg sync.WaitGroup

		for i, toolCall := range actionResp.ToolCalls {
			wg.Add(1)

			go func(idx int, call schema.ToolCall) {
				defer wg.Done()

				if reporter != nil {
					reporter.OnToolCall(ctx, call.Name, string(call.Arguments))
				}

				result := e.registry.Execute(ctx, call)

				if reporter != nil {
					displayOutput := result.Output
					if len(displayOutput) > 200 {
						displayOutput = displayOutput[:200] + "... (truncated)"
					}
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

		// Persist all tool results (observations) to the session for the next round of reasoning
		session.Append(observationMsgs...)
	}

	return nil
}
