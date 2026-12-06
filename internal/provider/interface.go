package provider

import (
	"context"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// LLM Provider contract
type LLMProvider interface {
	Generate(ctx context.Context, messages []schema.Message, availableTools []schema.ToolDefinition) (*schema.Message, error)
}
