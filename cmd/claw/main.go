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
		log.Fatal("Please set ZHIPU_API_KEY (export it or put it in .env)")
	}

	// Recreate the scratch workspace from testdata/ so every run starts clean
	// and the agent can only touch throwaway copies, never the real source code.
	workDir, err := prepareWorkspace("testdata", "_workspace")
	if err != nil {
		log.Fatalf("Failed to prepare workspace: %v", err)
	}

	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air")

	// Register the minimal tool set
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))
	registry.Register(tools.NewEditFileTool(workDir))

	// Create the engine with EnableThinking = true (slow thinking makes the model plan up front)
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)

	// A task that needs information from several sources
	prompt := `
    There are three files in the current directory: a.txt, b.txt and c.txt.
    To save time, read all three at once, combine their contents, and tell me what kind of information each one records.
    `

	if err := eng.Run(context.Background(), prompt); err != nil {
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
