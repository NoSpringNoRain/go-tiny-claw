package tools

import (
	"context"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// Tool registries and execution
type Registry interface {
	GetAvailableTools() []schema.ToolDefinition
	Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult
}
