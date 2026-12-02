# Sandboxed Agent Loop

This sample shows how to run an Anthropic-compatible agent loop as a Cadence activity inside a Docker Sandboxes (`sbx`) microVM. The workflow schedules the activity on an isolated task list; the activity creates a short-lived sandbox from a packaged template image, runs the loop, captures stdout, then removes the sandbox. That keeps untrusted or heavy agent work off the worker host while Cadence still owns retries, timeouts, and visibility.

By default the loop talks to a local [Ollama](https://ollama.com/) server through the Anthropic Messages API compatibility layer. You can point it at Anthropic instead by setting `ANTHROPIC_API_KEY` and `ANTHROPIC_BASE_URL`.

## Prerequisites

- [uv](https://docs.astral.sh/uv/getting-started/installation/)
- Docker Desktop
- [Docker Sandboxes CLI (`sbx`)](https://docs.docker.com/ai/sandboxes/) — sign in with `sbx login`
- [Ollama](https://ollama.com/) (for the default local model path)

## Setup Cadence Server

Refer to step 3 of the [Quick Start](../../README.md) in `python_sdk_samples/README.md`:

```bash
curl -LO https://raw.githubusercontent.com/cadence-workflow/cadence/refs/heads/master/docker/docker-compose.yml && docker-compose up --wait
```

Cadence Web UI: [http://localhost:8088](http://localhost:8088)

## Setup the model (Ollama)

```bash
ollama serve   # if not already running
ollama pull qwen2.5-coder:1.5b-instruct
```

Optional: use another model (for example `qwen3-coder`):

```bash
ollama pull qwen3-coder
export CLAUDE_MODEL=qwen3-coder
```

## Build the agent loop image

The activity runs inside `local/claude-agent-loop:latest`. Build it and load it into `sbx` once (or again after changing the Dockerfile/script):

```bash
cd python_sdk_samples
./sandbox/simple_agent_loop/agent_loop/build.sh
```

## Install Python deps and start the sample

```bash
cd python_sdk_samples
uv sync
export ANTHROPIC_API_KEY=ollama   # placeholder when using Ollama
uv run python -m sandbox.simple_agent_loop.main
```

`main.py` starts the workflow and activity workers, then starts a `ClaudeLoopWorkflow` with a sample prompt. Watch progress in Cadence Web or with:

```bash
cadence --address localhost:7833 --domain default --env development --transport grpc workflow list
```

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `ANTHROPIC_API_KEY` | (required by `sbx -e`) | API key, or `ollama` for local Ollama |
| `ANTHROPIC_BASE_URL` | `http://host.docker.internal:11434` | Anthropic-compatible endpoint (host Ollama from inside the sandbox) |
| `CLAUDE_MODEL` | `qwen2.5-coder:1.5b-instruct` | Model name |
| `CLAUDE_AGENT_IMAGE` | `local/claude-agent-loop:latest` | Template image loaded into `sbx` |

## Layout

```text
sandbox/simple_agent_loop/
├── main.py                   # Cadence workers + workflow starter
├── agentic_workflow.py       # Workflow + sandboxed activity
├── agent_loop/               # Customer Agent Loop
│   ├── agent_loop.dockerfile # sbx image
│   ├── agent_loop.yaml       # sbx kit policy descriptor
│   ├── claude_agent_loop.py  # Customer Agent Loop core logic
│   └── build.sh              # docker build + sbx template load
└── README.md
```
