# go-tiny-claw

A minimal coding agent in Go. The engine runs a loop: the model plans, calls tools, reads their results, and repeats until it has an answer.

## Run

1. Put your Zhipu (Z.ai) API key in `.env` at the repo root (git-ignored):
   ```
   ZHIPU_API_KEY=your-key
   ```
2. Run from the repo root:
   ```
   go run ./cmd/claw
   ```

Each run copies `testdata/` into a fresh `_workspace/` and the agent works only there, so test files are never modified and every run starts clean.

## Layout

```
cmd/claw/            entry point: sets up the workspace, provider, tools and task
internal/
  config/            loads .env before main() runs
  engine/            agent loop: thinking phase, action phase, parallel tool calls
  provider/          LLM clients (OpenAI- and Anthropic-compatible, pointed at Zhipu)
  schema/            shared message, tool-call and tool-definition types
  tools/             tool registry and tools: read_file, write_file, edit_file, bash
testdata/            fixture files copied into _workspace/ on each run
_workspace/          scratch copy the agent works in (git-ignored, ignored by Go)
```
