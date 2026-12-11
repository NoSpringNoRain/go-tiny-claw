// internal/context/skill.go
package context

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Skill is a skill parsed from a SKILL.md file
type Skill struct {
	Name        string
	Description string
	Body        string // Markdown body with the instructions
}

// SkillLoader loads and parses skill files from the local file system
type SkillLoader struct {
	workDir string
}

func NewSkillLoader(workDir string) *SkillLoader {
	return &SkillLoader{workDir: workDir}
}

// LoadAll scans .claw/skills, parses every SKILL.md and formats them as a string to inject into the context
func (s *SkillLoader) LoadAll() string {
	skillBaseDir := filepath.Join(s.workDir, ".claw", "skills")

	// If the directory doesn't exist, the workspace has no skills; return quietly
	if _, err := os.Stat(skillBaseDir); os.IsNotExist(err) {
		return ""
	}

	var skillsBuilder strings.Builder
	skillsBuilder.WriteString("\n### Available skills\n")
	skillsBuilder.WriteString("These are the skills available to you. When a situation matches a skill's description, follow its instructions strictly:\n\n")

	// Walk the directory looking for SKILL.md
	err := filepath.WalkDir(skillBaseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Only handle files named SKILL.md
		if !d.IsDir() && d.Name() == "SKILL.md" {
			content, err := os.ReadFile(path)
			if err == nil {
				skill := parseSkillMD(string(content))

				// Inject the parsed skill in a fixed structure
				skillsBuilder.WriteString(fmt.Sprintf("#### Skill: %s\n", skill.Name))
				skillsBuilder.WriteString(fmt.Sprintf("**When to use**: %s\n\n", skill.Description))
				skillsBuilder.WriteString("**Instructions**:\n")
				skillsBuilder.WriteString(skill.Body)
				skillsBuilder.WriteString("\n\n---\n")
			}
		}
		return nil
	})

	if err != nil || skillsBuilder.Len() < 100 {
		return ""
	}

	return skillsBuilder.String()
}

// parseSkillMD does minimal parsing of Markdown with YAML frontmatter
func parseSkillMD(content string) Skill {
	skill := Skill{
		Name:        "Unknown Skill",
		Description: "No description provided.",
		Body:        content, // by default the whole content is the body
	}

	// Simple parsing of YAML frontmatter (wrapped in ---)
	if strings.HasPrefix(content, "---\n") || strings.HasPrefix(content, "---\r\n") {
		parts := strings.SplitN(content, "---", 3)
		if len(parts) == 3 {
			frontmatter := parts[1]
			skill.Body = strings.TrimSpace(parts[2])

			// Extract metadata line by line
			lines := strings.Split(frontmatter, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "name:") {
					skill.Name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
				} else if strings.HasPrefix(line, "description:") {
					skill.Description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
				}
			}
		}
	}

	return skill
}
