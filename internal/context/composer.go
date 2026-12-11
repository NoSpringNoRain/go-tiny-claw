// internal/context/composer.go
package context

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

// PromptComposer builds the system prompt from the workspace contents
type PromptComposer struct {
	workDir     string
	skillLoader *SkillLoader
}

func NewPromptComposer(workDir string) *PromptComposer {
	return &PromptComposer{
		workDir:     workDir,
		skillLoader: NewSkillLoader(workDir),
	}
}

// Build assembles and returns the complete RoleSystem message
func (c *PromptComposer) Build() schema.Message {
	var promptBuilder strings.Builder

	// 1. Minimal core
	// Only the basic identity and the non-negotiable rules
	promptBuilder.WriteString(`# Identity
You are go-tiny-claw, a seasoned software engineering assistant built on harness engineering.
You are minimalist and skip filler. Using the built-in tools, you can create, read, edit and run code in the workspace.

# Core rules (CRITICAL)
1. To check whether a file exists, use bash ls or test -f, not read_file on a directory.
2. To create a new file, use write_file and provide both the path and content arguments.
3. Before editing a file, always read it first to understand the context.
4. Whenever you need to write code or create a file, use the write_file tool directly.
5. When a tool returns an error, read stderr carefully, fix the command yourself and retry.
6. Always respond in English, including when you describe your progress and reasoning.
`)

	// 2. Externalized state: load project-specific guidelines (AGENTS.md)
	agentsMDPath := filepath.Join(c.workDir, "AGENTS.md")
	content, err := os.ReadFile(agentsMDPath)
	if err == nil {
		promptBuilder.WriteString("\n# Project guidelines (from AGENTS.md)\n")
		promptBuilder.WriteString("These are the architecture rules and notes for this workspace. You must follow them strictly:\n")
		promptBuilder.WriteString("```markdown\n")
		promptBuilder.WriteString(string(content))
		promptBuilder.WriteString("\n```\n")
	}

	// 3. Load skills dynamically
	skillsContent := c.skillLoader.LoadAll()
	if skillsContent != "" {
		promptBuilder.WriteString(skillsContent)
	}

	return schema.Message{
		Role:    schema.RoleSystem,
		Content: promptBuilder.String(),
	}
}
