// cmd/claw/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

func main() {
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please export the ZHIPU_API_KEY environment variable first")
	}

	// Recreate the scratch workspace from testdata/ so every run starts clean
	// and the agent can only touch throwaway copies, never the real source code.
	workDir, err := prepareWorkspace("testdata", "workspace")
	if err != nil {
		log.Fatalf("Failed to prepare workspace: %v", err)
	}

	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")
	registry := tools.NewRegistry()

	// Register the full tool set
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))

	// [Newly registered]
	registry.Register(tools.NewEditFileTool(workDir))

	// Instantiate the engine with EnableThinking = true
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// Issue an instruction that requires a local edit
	prompt := `
    There is a server.go file in my current directory.
    Please replace the entire if statement below "TODO: add authentication logic" with:
    if user == nil {
        fmt.Println("Forbidden!")
        return
    }
    `

	err = eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("Engine crashed: %v", err)
	}
}

// prepareWorkspace deletes dstDir, recreates it, and copies every file from
// srcDir into it. It returns the absolute path of dstDir.
func prepareWorkspace(srcDir, dstDir string) (string, error) {
	if err := os.RemoveAll(dstDir); err != nil {
		return "", fmt.Errorf("failed to clear %s: %w", dstDir, err)
	}
	err := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
	if err != nil {
		return "", fmt.Errorf("failed to copy %s to %s: %w", srcDir, dstDir, err)
	}
	return filepath.Abs(dstDir)
}
