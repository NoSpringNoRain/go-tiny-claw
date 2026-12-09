// internal/tools/edit_file.go
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

type EditFileTool struct {
	workDir string
}

func NewEditFileTool(workDir string) *EditFileTool {
	return &EditFileTool{workDir: workDir}
}

func (t *EditFileTool) Name() string {
	return "edit_file"
}

func (t *EditFileTool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{
		Name:        t.Name(),
		Description: "Make a local string replacement in an existing file. This is safer and faster than rewriting the whole file. Include enough old_text context to make the match unique.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Path of the file to modify",
				},
				"old_text": map[string]interface{}{
					"type":        "string",
					"description": "The existing text in the file. Must include enough context (a few extra lines above and below is recommended) to be unique in the file. Copy it exactly, including indentation.",
				},
				"new_text": map[string]interface{}{
					"type":        "string",
					"description": "The new text to replace it with",
				},
			},
			"required": []string{"path", "old_text", "new_text"},
		},
	}
}

type editFileArgs struct {
	Path    string `json:"path"`
	OldText string `json:"old_text"`
	NewText string `json:"new_text"`
}

// fuzzyReplace implements a four-level fallback replacement algorithm.
// It returns the new content and whether an inexact (fuzzy) match was used,
// so the caller can warn the model to double-check the result.
func fuzzyReplace(originalContent, oldText, newText string) (string, bool, error) {
	// L1: Exact match
	count := strings.Count(originalContent, oldText)
	if count == 1 {
		return strings.Replace(originalContent, oldText, newText, 1), false, nil
	}
	if count > 1 {
		return "", false, fmt.Errorf("old_text matched %d locations; provide more surrounding code to make it unique", count)
	}

	// From here on we work on LF-normalized text. If the file used CRLF line
	// endings, convert the result back so the file's line endings are preserved.
	usesCRLF := strings.Contains(originalContent, "\r\n")
	restore := func(s string) string {
		if usesCRLF {
			return strings.ReplaceAll(s, "\n", "\r\n")
		}
		return s
	}

	normalizedContent := strings.ReplaceAll(originalContent, "\r\n", "\n")
	normalizedOld := strings.ReplaceAll(oldText, "\r\n", "\n")
	normalizedNew := strings.ReplaceAll(newText, "\r\n", "\n")

	// L2: Line-ending normalization (convert \r\n to \n)
	count = strings.Count(normalizedContent, normalizedOld)
	if count == 1 {
		return restore(strings.Replace(normalizedContent, normalizedOld, normalizedNew, 1)), false, nil
	}

	// L3: Trim-space match (ignore leading/trailing blank lines and spaces)
	trimmedOld := strings.TrimSpace(normalizedOld)
	if trimmedOld != "" {
		count = strings.Count(normalizedContent, trimmedOld)
		if count == 1 {
			// Only the trimmed part is replaced, so the whitespace around it
			// (including the first line's indentation) stays in the file.
			// Trim newText the same way so that indentation isn't doubled.
			return restore(strings.Replace(normalizedContent, trimmedOld, strings.TrimSpace(normalizedNew), 1)), true, nil
		}
	}

	// L4: Line-by-line match ignoring indentation (the strongest fallback:
	// tolerates the model getting indentation wrong)
	result, err := lineByLineReplace(normalizedContent, normalizedOld, normalizedNew)
	if err != nil {
		return "", false, err
	}
	return restore(result), true, nil
}

// lineByLineReplace splits the text into lines and uses a sliding window to
// match them with leading/trailing whitespace ignored.
func lineByLineReplace(content, oldText, newText string) (string, error) {
	contentLines := strings.Split(content, "\n")
	oldLines := strings.Split(strings.TrimSpace(oldText), "\n")

	if len(oldLines) == 0 || len(contentLines) < len(oldLines) {
		return "", fmt.Errorf("code snippet not found")
	}

	// Keep the model's first old_text line (with its indentation) for re-indenting later
	modelFirstLine := oldLines[0]
	if firstNonBlank := firstNonBlankLine(oldText); firstNonBlank != "" {
		modelFirstLine = firstNonBlank
	}

	// Strip leading/trailing whitespace from each old line
	for i := range oldLines {
		oldLines[i] = strings.TrimSpace(oldLines[i])
	}

	matchCount := 0
	matchStartIndex := -1
	matchEndIndex := -1

	// Slide a window over the original file looking for a matching block
	for i := 0; i <= len(contentLines)-len(oldLines); i++ {
		isMatch := true
		for j := 0; j < len(oldLines); j++ {
			if strings.TrimSpace(contentLines[i+j]) != oldLines[j] {
				isMatch = false
				break
			}
		}

		if isMatch {
			matchCount++
			matchStartIndex = i
			matchEndIndex = i + len(oldLines)
		}
	}

	if matchCount == 0 {
		return "", fmt.Errorf("old_text not found in the file; call read_file first and check the file content and indentation carefully")
	}
	if matchCount > 1 {
		return "", fmt.Errorf("fuzzy match found %d similar code blocks; provide more surrounding lines to pinpoint the location", matchCount)
	}

	// Re-indent newText so it lines up with the indentation of the matched block
	// in the file, rather than whatever indentation the model happened to use.
	indentedNew := reindent(strings.Trim(newText, "\n"), contentLines[matchStartIndex], modelFirstLine)

	// Replace the matched line range with the re-indented new text
	var newContentLines []string
	newContentLines = append(newContentLines, contentLines[:matchStartIndex]...)
	newContentLines = append(newContentLines, indentedNew)
	newContentLines = append(newContentLines, contentLines[matchEndIndex:]...)

	return strings.Join(newContentLines, "\n"), nil
}

// reindent shifts every non-blank line of newText so that the indentation the
// model used (taken from its first old_text line) is replaced by the
// indentation actually used in the file (taken from the first matched line).
// Relative indentation between the lines of newText is preserved.
func reindent(newText, fileFirstLine, modelFirstLine string) string {
	fileIndent := leadingWhitespace(fileFirstLine)
	modelIndent := leadingWhitespace(modelFirstLine)
	if fileIndent == modelIndent {
		return newText
	}

	lines := strings.Split(newText, "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if strings.HasPrefix(l, modelIndent) {
			lines[i] = fileIndent + strings.TrimPrefix(l, modelIndent)
		} else {
			// The line is less indented than the model's base indentation;
			// fall back to the file's base indentation.
			lines[i] = fileIndent + strings.TrimLeft(l, " \t")
		}
	}
	return strings.Join(lines, "\n")
}

// leadingWhitespace returns the spaces/tabs at the start of s.
func leadingWhitespace(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, " \t"))]
}

// firstNonBlankLine returns the first line of s that isn't only whitespace.
func firstNonBlankLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			return l
		}
	}
	return ""
}

func (t *EditFileTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var input editFileArgs
	if err := json.Unmarshal(args, &input); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	fullPath := filepath.Join(t.workDir, input.Path)

	// 1. Read the original file
	contentBytes, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file; check that the path is correct: %w", err)
	}
	originalContent := string(contentBytes)

	// 2. Run the multi-level fuzzy replacement
	newContent, fuzzy, err := fuzzyReplace(originalContent, input.OldText, input.NewText)
	if err != nil {
		// [Harness philosophy] Return the specific reason (e.g. multiple matches) as-is so the model can correct itself
		return "", err
	}

	// 3. For Go files, run gofmt. This fixes any indentation problems, and a
	// failure means the edit produced invalid Go, which the model should know about.
	var formatErr error
	if strings.HasSuffix(fullPath, ".go") {
		if formatted, err := format.Source([]byte(newContent)); err == nil {
			newContent = string(formatted)
		} else {
			formatErr = err
		}
	}

	// 4. Write the new content back to disk
	if err := os.WriteFile(fullPath, []byte(newContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// 5. Tell the model exactly what happened so it can verify when needed
	msg := fmt.Sprintf("✅ Successfully edited file: %s", input.Path)
	if fuzzy {
		msg += "\nNote: old_text did not match exactly (whitespace/indentation differed), so a fuzzy match was used. Call read_file to check that the result is correct."
	}
	if formatErr != nil {
		msg += fmt.Sprintf("\nWarning: the file was saved, but gofmt reports it is not valid Go:\n%v\nFix the syntax error with another edit.", formatErr)
	}
	return msg, nil
}
