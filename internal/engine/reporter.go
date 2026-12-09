// internal/engine/reporter.go
package engine

import "context"

// Reporter defines how the agent engine sends output to the outside world.
// This lets the engine switch freely between front ends such as a CLI, Feishu, DingTalk or a web UI.
type Reporter interface {
	// OnThinking is called when the model starts slow thinking (reasoning)
	OnThinking(ctx context.Context)

	// OnToolCall is called when the model decides to call a tool
	OnToolCall(ctx context.Context, toolName string, args string)

	// OnToolResult is called when a tool finishes and returns its result
	OnToolResult(ctx context.Context, toolName string, result string, isError bool)

	// OnMessage is called when the model outputs text to the user, including its final answer
	OnMessage(ctx context.Context, content string)
}
