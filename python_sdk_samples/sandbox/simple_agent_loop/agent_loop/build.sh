#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
IMAGE="${CLAUDE_AGENT_IMAGE:-local/claude-agent-loop:latest}"
TAR="${TMPDIR:-/tmp}/claude-agent-loop.tar"

docker build -t "$IMAGE" -f "$ROOT/agent_loop.dockerfile" "$ROOT"
docker image save "$IMAGE" -o "$TAR"
sbx template load "$TAR"
echo "Loaded template $IMAGE"
