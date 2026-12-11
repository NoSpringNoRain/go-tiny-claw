# go-tiny-claw

A minimal coding agent in Go. The engine runs a loop: the model plans, calls tools, reads their results, and repeats until it has an answer.

## Status

| Module | Status | Notes |
|---|---|---|
| Agent loop | Done | A thinking phase plans, then an action phase calls tools; repeats until the model stops calling tools |
| Tools | Done | `read_file`, `write_file`, `edit_file`, `bash`, dispatched through a registry |
| Parallel tool calls | Done | All tool calls in one turn run concurrently; results keep their original order |
| LLM providers | Done | OpenAI-compatible and Anthropic-compatible clients, pointed at Zhipu |
| Feishu bot | Done | A webhook receives messages; a `Reporter` interface sends progress back to the chat |
| Safety | Partial | Tools work in `workspace/` instead of the repo root; secrets are kept out of `bash`'s environment. Nothing yet stops a tool from reaching outside the workspace. See [Safety](#safety) |
| **Memory** | **Next** | Per-chat conversation history, so follow-ups like "edit that file again" work |
| Context engineering | Planned | Trim or summarize long histories and large tool outputs to stay within the context window |
| Self-correction | Partial | Today: tool errors go back to the model as text instead of ending the run, so it can retry. Planned: a verify step (e.g. run tests after an edit) and retry limits |
| Token tracking | Planned | Record input and output tokens per call and per run |
| Evaluation | Planned | A fixed set of tasks with pass/fail checks, to catch regressions |
| Multi-agent | Planned | A planner agent that hands sub-tasks to worker agents |

Planned modules are listed in the order they will be built.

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

Every message starts its own agent run in a new goroutine. All runs share one engine and work in `workspace/`, which has its own git repo so the agent's commits stay out of this project's history.

## Safety

The bot takes commands from chat and can run `bash`, so tool calls go through these checks:

- **Separate workspace.** Tools start in `workspace/`, not the repo root, so the agent doesn't edit this project's source by default.
- **No secrets in `bash`.** `bash` gets a short list of environment variables (`PATH`, `HOME`, Go settings). API keys and app secrets are not passed on.
- **Limits.** Each `bash` command times out after 30s; tool output is truncated before it reaches the model.

**What this does not cover.** These checks lower the risk; they are not a sandbox. Paths are not checked: file tools accept absolute paths and `../`, and `bash` can run any command with the server's permissions, so both can read or change files outside the workspace. To expose the bot to people you don't fully trust, run it in a container with no credentials and limited network access.

## Layout

```
cmd/claw/            entry point: provider, tools, engine, Feishu webhook server
internal/
  config/            loads .env before main() runs
  engine/            agent loop: thinking phase, action phase, parallel tool calls
  feishu/            Feishu bot: receives message events, reports progress back to the chat
  provider/          LLM clients (OpenAI- and Anthropic-compatible, pointed at Zhipu)
  schema/            shared message, tool-call and tool-definition types
  tools/             tool registry, tools: read_file, write_file, edit_file, bash
workspace/           the directory the agent works in: its own git repo, AGENTS.md, skills in .claw/,
                     and sample files in testdata/ (git-ignored by this repo)
```
