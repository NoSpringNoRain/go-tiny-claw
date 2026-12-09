// internal/tools/read_file.go
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// ReadFileTool implements a tool that reads the contents of a local file
type ReadFileTool struct {
	// The engine's WorkDir is injected into the tool, restricting it to this directory and its subdirectories
	workDir string
}

func NewReadFileTool(workDir string) *ReadFileTool {
	return &ReadFileTool{workDir: workDir}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

// Definition clearly describes the tool's purpose and parameter format to the LLM
func (t *ReadFileTool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{
		Name:        t.Name(),
		Description: "Read the contents of the file at the given path. Provide a path relative to the workspace.",
		// Parameters are defined following the JSON Schema specification
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Path of the file to read, e.g. cmd/claw/main.go",
				},
			},
			"required": []string{"path"},
		},
	}
}

// readFileArgs is the internal struct used for deserialization
type readFileArgs struct {
	Path string `json:"path"`
}

func (t *ReadFileTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	// 1. Deferred parsing: decode the LLM's JSON arguments into a strongly typed struct
	var input readFileArgs
	if err := json.Unmarshal(args, &input); err != nil {
		// A returned error is caught by the Registry and passed to the LLM, so the model learns its JSON was malformed
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	// 2. Build the absolute path (note: production code needs path-traversal checks to block things like ../../etc/passwd)
	fullPath := filepath.Join(t.workDir, input.Path)

	// 3. Perform the physical I/O
	file, err := os.Open(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file contents: %w", err)
	}

	// 4. [Core safeguard] Length truncation
	// To prevent the LLM from reading a log file of hundreds of MB and instantly blowing up the context (OOM),
	// we truncate the content directly inside the tool.
	const maxLen = 8000
	if len(content) > maxLen {
		truncatedMsg := fmt.Sprintf("%s\n\n...[Content too long; truncated by the system to the first %d bytes]...", string(content[:maxLen]), maxLen)
		return truncatedMsg, nil
	}

	return string(content), nil
}
