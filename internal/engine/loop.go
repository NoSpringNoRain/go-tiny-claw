package engine

import (
	"context"
	"fmt"
	"log"
	"sync"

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
		// Exit and execution logic
		// ====================================================================
		if len(actionResp.ToolCalls) == 0 {
			log.Println("[Engine] Model requested no tool calls; task complete.")
			break
		}

		log.Printf("[Engine] Model requested %d concurrent tool call(s)...\n", len(actionResp.ToolCalls))

		// [Core change]: evolve from sequential to parallel tool execution

		// 1. Pre-allocate a fixed-length slice to safely hold each concurrent tool's result (Observation).
		// Its length matches the number of ToolCalls exactly.
		observationMsgs := make([]schema.Message, len(actionResp.ToolCalls))

		// 2. Declare a WaitGroup to block until all goroutines finish
		var wg sync.WaitGroup

		// 3. Iterate over every tool the model requested and fork a goroutine for each one
		for i, toolCall := range actionResp.ToolCalls {
			wg.Add(1) // increment the counter

			// Start the goroutine. Pass the index i and toolCall as arguments to the anonymous
			// function to avoid the closure variable-capture trap!
			go func(idx int, call schema.ToolCall) {
				defer wg.Done() // decrement the counter when the goroutine finishes

				log.Printf("  -> [Go-%d] 🛠️ Starting parallel execution: %s\n", idx, call.Name)

				// Run the tool through the underlying Registry (physical operation)
				result := e.registry.Execute(ctx, call)

				if result.IsError {
					log.Printf("  -> [Go-%d] ❌ Tool execution error: %s\n", idx, result.Output)
				} else {
					log.Printf("  -> [Go-%d] ✅ Tool executed successfully (returned %d bytes)\n", idx, len(result.Output))
				}

				// Wrap the result as a user message (RoleUser)
				obsMsg := schema.Message{
					Role:       schema.RoleUser,
					Content:    result.Output,
					ToolCallID: call.ID,
				}

				// [Thread safety]: each goroutine writes to a different index of the
				// pre-allocated slice, so no lock (Mutex) is needed. Very fast!
				observationMsgs[idx] = obsMsg
			}(i, toolCall) // pass arguments into the closure
		}

		// 4. Join: block the main loop until every concurrent goroutine has finished
		wg.Wait()
		log.Println("[Engine] All concurrent tools finished; aggregating observations...")

		// 5. Aggregate: append the parallel results to the context timeline in their original order
		contextHistory = append(contextHistory, observationMsgs...)

		// Loop back to the top; the model continues its next round of thinking with this new batch of Observations...
	}

	return nil
}
