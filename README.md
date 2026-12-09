# go-tiny-claw

A minimal coding agent in Go. The engine runs a loop: the model plans, calls tools, reads their results, and repeats until it has an answer.

## Run

1. Put your keys in `.env` at the repo root (git-ignored):
   ```
   ZHIPU_API_KEY=your-key
   FEISHU_APP_ID=...
   FEISHU_APP_SECRET=...
   FEISHU_VERIFY_TOKEN=...   # optional
   FEISHU_ENCRYPT_KEY=...    # optional
   ```
2. Run from the repo root:
   ```
   go run ./cmd/claw
   ```
3. In the Feishu developer console, set the event subscription URL to `https://<public-host>/webhook/event` (the server listens on `:48080`).

Every message starts its own agent run in a new goroutine. All runs share one engine and work in the directory the server was started from.

## Layout

```
cmd/claw/            entry point: provider, tools, engine, Feishu webhook server
internal/
  config/            loads .env before main() runs
  engine/            agent loop: thinking phase, action phase, parallel tool calls
  feishu/            Feishu bot: receives message events, reports progress back to the chat
  provider/          LLM clients (OpenAI- and Anthropic-compatible, pointed at Zhipu)
  schema/            shared message, tool-call and tool-definition types
  tools/             tool registry and tools: read_file, write_file, edit_file, bash
testdata/            sample files for manual testing
_workspace/          scratch directory (git-ignored, ignored by Go)
```
