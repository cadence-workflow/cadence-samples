import asyncio
from datetime import timedelta

from cadence import Client
from cadence.worker import Worker

from .agentic_workflow import registry


async def main():
    async with Client(domain="default", target="localhost:7833") as client:
        async with (
            Worker(
                client, "claude-workflow", registry, disable_activity_worker=True
            ),
            Worker(
                client,
                "claude-activity-isolated",
                registry,
                disable_workflow_worker=True,
            ),
        ):
            execution = await client.start_workflow(
                "ClaudeLoopWorkflow",
                "Summarize why sandboxed activities are useful.",
                task_list="claude-workflow",
                execution_start_to_close_timeout=timedelta(minutes=10),
            )
            print(
                f"Started workflow_id={execution.workflow_id} run_id={execution.run_id}",
                flush=True,
            )
            await asyncio.sleep(3600)


if __name__ == "__main__":
    asyncio.run(main())
