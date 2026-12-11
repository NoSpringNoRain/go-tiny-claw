package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
)

type BashTool struct {
	workDir string // workspace constraint
}

func NewBashTool(workDir string) *BashTool {
	return &BashTool{workDir: workDir}
}

func (t *BashTool) Name() string {
	return "bash"
}

func (t *BashTool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{
		Name:        t.Name(),
		Description: "Run any bash command in the current workspace. Supports chained commands (e.g. &&). Returns standard output (stdout) and standard error (stderr).",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"command": map[string]interface{}{
					"type":        "string",
					"description": "The bash command to run, e.g. ls -la or go test ./...",
				},
			},
			"required": []string{"command"},
		},
	}
}

type bashArgs struct {
	Command string `json:"command"`
}

func (t *BashTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var input bashArgs
	if err := json.Unmarshal(args, &input); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	// [Guardrail 1]: Time budgeting (time budget and timeout control)
	// Give the bash command a maximum run time so the LLM can't hang the process (e.g. by running top or a long-lived web server)
	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// On macOS/Linux, we wrap the command in `bash -c` to support complex shell syntax such as environment variables, pipes and logical AND (&&).
	cmd := exec.CommandContext(timeoutCtx, "bash", "-c", input.Command)

	// [Guardrail 2]: Bind execution to the workspace directory
	// Make sure commands run in the user-specified WorkDir by default, not the engine's launch path.
	cmd.Dir = t.workDir

	// [Guardrail 2b]: Don't hand the server's secrets (API keys, app secrets)
	// to the command or anything it starts. Only pass through what tools need.
	cmd.Env = bashEnv(os.Environ())

	// Run and capture CombinedOutput (stdout and stderr merged)
	out, err := cmd.CombinedOutput()
	outputStr := string(out)

	// If the command timed out, return a warning so the model knows
	if timeoutCtx.Err() == context.DeadlineExceeded {
		return outputStr + "\n[Warning: the command timed out (30s) and was forcibly terminated by the system. If you are starting a long-running service, try running it in the background.]", nil
	}

	// [Guardrail 3]: Pass errors back as-is (self-correction mechanism)
	// When bash fails (err != nil), we must never return a Go error that stops the program!
	// Instead, combine err and outputStr into a string and return it, so the LLM can analyze the error and correct itself!
	if err != nil {
		return fmt.Sprintf("Execution error: %v\nOutput:\n%s", err, outputStr), nil
	}

	// If there is no terminal output (e.g. just a mkdir), give the model explicit feedback that it succeeded
	if outputStr == "" {
		return "Command succeeded with no terminal output.", nil
	}

	// [Guardrail 4]: Length truncation (prevents OOM)
	const maxLen = 8000
	if len(outputStr) > maxLen {
		return fmt.Sprintf("%s\n\n...[Terminal output too long; truncated to the first %d bytes]...", outputStr[:maxLen], maxLen), nil
	}

	return outputStr, nil
}

// bashEnvAllowlist lists the environment variables passed to bash. Everything
// else, including ZHIPU_API_KEY, FEISHU_APP_SECRET and BASH_ENV (a file bash
// would source on startup), is dropped.
var bashEnvAllowlist = map[string]bool{
	"PATH": true, "HOME": true, "USER": true, "LANG": true, "LC_ALL": true,
	"TMPDIR": true, "TERM": true,
	"GOPATH": true, "GOROOT": true, "GOCACHE": true, "GOMODCACHE": true,
	"GOPROXY": true, "GOFLAGS": true,
}

func bashEnv(environ []string) []string {
	var env []string
	for _, kv := range environ {
		key, _, _ := strings.Cut(kv, "=")
		if bashEnvAllowlist[key] {
			env = append(env, kv)
		}
	}
	return env
}
