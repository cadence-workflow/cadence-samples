import os
import subprocess
import uuid
from datetime import timedelta
from pathlib import Path

from cadence import Registry, workflow

registry = Registry()

KIT_DIR = Path(__file__).resolve().parent / "agent_loop"
DEFAULT_IMAGE = "local/claude-agent-loop:latest"


@registry.activity(name="claude_agent_loop")
def claude_agent_loop(prompt: str, max_turns: int = 4) -> str:
    """Run the agent loop inside an sbx microVM using the packaged template image."""
    image = os.getenv("CLAUDE_AGENT_IMAGE", DEFAULT_IMAGE)
    name = f"claude-loop-{uuid.uuid4().hex[:8]}"
    base_url = os.getenv(
        "ANTHROPIC_BASE_URL", "http://host.docker.internal:11434"
    )
    model = os.getenv("CLAUDE_MODEL", "qwen2.5-coder:1.5b-instruct")

    # sbx v0.55: custom kits validate/build, but run requires a built-in agent
    # plus --template for the custom image (see agent_loop/).
    create_cmd = [
        "sbx",
        "run",
        "-d",
        "--name",
        name,
        "--cpus",
        "1",
        "--memory",
        "512m",
        "-e",
        "ANTHROPIC_API_KEY",
        "-e",
        f"ANTHROPIC_BASE_URL={base_url}",
        "-e",
        f"CLAUDE_MODEL={model}",
        "--template",
        image,
        "shell",
    ]
    exec_cmd = [
        "sbx",
        "exec",
        name,
        "python",
        "/app/claude_agent_loop.py",
        prompt,
        str(max_turns),
    ]

    try:
        subprocess.run(create_cmd, check=True, text=True, capture_output=True)
        result = subprocess.run(
            exec_cmd, check=True, text=True, capture_output=True
        )
        return result.stdout.strip()
    except subprocess.CalledProcessError as exc:
        detail = (exc.stderr or exc.stdout or str(exc)).strip()
        raise RuntimeError(
            f"sbx agent loop failed: {detail}\n"
            f"If the template is missing, run: {KIT_DIR / 'build.sh'}"
        ) from exc
    finally:
        subprocess.run(
            ["sbx", "rm", "--force", name],
            check=False,
            text=True,
            capture_output=True,
        )


@registry.workflow(name="ClaudeLoopWorkflow")
class ClaudeLoopWorkflow:
    @workflow.run
    async def run(self, prompt: str) -> str:
        return await workflow.execute_activity(
            "claude_agent_loop",
            str,
            prompt,
            4,
            task_list="claude-activity-isolated",
            start_to_close_timeout=timedelta(minutes=5),
            schedule_to_close_timeout=timedelta(minutes=5),
        )
