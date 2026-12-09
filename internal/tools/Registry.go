// internal/tools/registry.go
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// BaseTool is the common interface every concrete tool must implement
type BaseTool interface {
	// Name returns the tool's globally unique name (the LLM calls the tool by this name)
	Name() string

	// Definition returns the tool metadata and parameter JSON Schema sent to the LLM
	Definition() schema.ToolDefinition

	// Execute receives the JSON arguments produced by the LLM and runs the tool's logic
	// Note: the arguments are json.RawMessage; each concrete tool handles its own deserialization
	Execute(ctx context.Context, args json.RawMessage) (string, error)
}

// internal/tools/registry.go (continued)

// Registry defines the interface for registering and dispatching tools
type Registry interface {
	// Register adds a new tool to the system
	Register(tool BaseTool)

	// GetAvailableTools returns the schemas of all registered tools, which the Main Loop passes to the Provider
	GetAvailableTools() []schema.ToolDefinition

	// Execute routes and runs the tool call requested by the model
	Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult
}

// registryImpl is the default implementation of the Registry interface
type registryImpl struct {
	// A map keyed by tool Name gives fast O(1) routing lookups
	tools map[string]BaseTool
}

func NewRegistry() Registry {
	return &registryImpl{
		tools: make(map[string]BaseTool),
	}
}

func (r *registryImpl) Register(tool BaseTool) {
	name := tool.Name()
	if _, exists := r.tools[name]; exists {
		log.Printf("[Warning] Tool '%s' is already registered and will be overwritten.\n", name)
	}
	r.tools[name] = tool
	log.Printf("[Registry] Registered tool: %s\n", name)
}

func (r *registryImpl) GetAvailableTools() []schema.ToolDefinition {
	var defs []schema.ToolDefinition
	for _, tool := range r.tools {
		defs = append(defs, tool.Definition())
	}
	return defs
}

func (r *registryImpl) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	// 1. Route lookup: if the tool isn't in the registry, the model hallucinated it, so return an error to the model
	tool, exists := r.tools[call.Name]
	if !exists {
		errMsg := fmt.Sprintf("Error: no tool named '%s' exists in the system.", call.Name)
		return schema.ToolResult{
			ToolCallID: call.ID,
			Output:     errMsg,
			IsError:    true, // mark as an error so the model will try to correct itself
		}
	}

	// 2. Run the tool: pass the raw JSON bytes straight to the concrete tool
	output, err := tool.Execute(ctx, call.Arguments)

	// 3. Wrap the result: package the output or underlying error and return it to the Main Loop
	if err != nil {
		errMsg := fmt.Sprintf("Error executing %s: %v", call.Name, err)
		return schema.ToolResult{
			ToolCallID: call.ID,
			Output:     errMsg,
			IsError:    true,
		}
	}

	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     output,
		IsError:    false,
	}
}
