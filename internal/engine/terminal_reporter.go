// internal/engine/terminal_reporter.go
package engine

import (
	"context"
	"fmt"
	"strings"
)

// TerminalReporter implements Reporter and prints the agent's progress to the terminal
type TerminalReporter struct{}

func NewTerminalReporter() *TerminalReporter {
	return &TerminalReporter{}
}

func (r *TerminalReporter) OnThinking(ctx context.Context) {
	fmt.Printf("\n[🤔 Thinking] The model is reasoning...\n")
}

func (r *TerminalReporter) OnToolCall(ctx context.Context, toolName string, args string) {
	fmt.Printf("[🛠️ Tool call] %s\n", toolName)
	// Truncate long arguments to keep the terminal readable
	displayArgs := strings.ReplaceAll(args, "\n", "\\n")
	displayArgs = strings.ReplaceAll(displayArgs, "\r", "\\r")
	if len(displayArgs) > 150 {
		displayArgs = displayArgs[:150] + "... (truncated)"
	}
	fmt.Printf("   Args: %s\n", displayArgs)
}

func (r *TerminalReporter) OnToolResult(ctx context.Context, toolName string, result string, isError bool) {
	if isError {
		fmt.Printf("[❌ Failed] %s\n", toolName)
		// Show the error message
		if result != "" {
			fmt.Printf("   Error: %s\n", result)
		}
	} else {
		fmt.Printf("[✅ Succeeded] %s\n", toolName)
	}
}

func (r *TerminalReporter) OnMessage(ctx context.Context, content string) {
	if content == "" {
		return
	}
	fmt.Printf("\n🤖 Agent reply:\n%s\n\n", content)
}
