// cmd/claw/main.go
package main

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/provider"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/tools"
)

func main() {
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("Please set the ZHIPU_API_KEY environment variable")
	}

	llmProvider := provider.NewZhipuOpenAIProvider("glm-4.5-air") // Zhipu or Claude

	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool("/tmp/project_front"))

	// The engine itself is stateless and not bound to a WorkDir (this demo only)
	eng := engine.NewAgentEngine(llmProvider, registry, false)
	reporter := engine.NewTerminalReporter()

	var wg sync.WaitGroup

	// ================= Simulated concurrent scenario 1: Feishu frontend chat =================
	wg.Add(1)
	go func() {
		defer wg.Done()
		sessionA := engine.GlobalSessionMgr.GetOrCreate("chat_front_001", "/tmp/project_front")

		// Turn 1: fetch the secret
		log.Println("\n>>> 🙋‍♂️ [Session A / Turn 1]: What secret key is recorded in README.md?")
		sessionA.Append(schema.Message{Role: schema.RoleUser, Content: "What secret key is recorded in README.md?"})
		_ = eng.Run(context.Background(), sessionA, reporter)

		// Pad the conversation with filler to push the secret out of memory (working memory limit = 6)
		for i := 0; i < 6; i++ {
			sessionA.Append(schema.Message{Role: schema.RoleUser, Content: "This is just a small-talk placeholder."})
			sessionA.Append(schema.Message{Role: schema.RoleAssistant, Content: "OK, noted."})
		}

		// Turn 2: check memory truncation (the secret from turn 1 is no longer in working memory)
		log.Println("\n>>> 🙋‍♂️ [Session A / Turn 2]: Tell me directly: what was the secret key you found in the first turn?")
		sessionA.Append(schema.Message{Role: schema.RoleUser, Content: "Tell me directly: what was the secret key you found in the first turn? Do not call any tools!"})
		_ = eng.Run(context.Background(), sessionA, reporter)
	}()

	// ================= Simulated concurrent scenario 2: Feishu backend chat =================
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Start this request slightly later
		time.Sleep(1 * time.Second)

		sessionB := engine.GlobalSessionMgr.GetOrCreate("chat_back_002", "/tmp/project_back")

		log.Println("\n>>> 🙋‍♂️ [Session B]: Someone else found a secret key. Can you see it from here?")
		sessionB.Append(schema.Message{Role: schema.RoleUser, Content: "Someone else found a secret key. Can you see it from here? Do not call any tools!"})
		_ = eng.Run(context.Background(), sessionB, reporter)
	}()

	wg.Wait()
}
