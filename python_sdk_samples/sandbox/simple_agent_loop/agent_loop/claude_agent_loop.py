import os
import sys

from anthropic import Anthropic

prompt = sys.argv[1]
max_turns = int(sys.argv[2])

client = Anthropic(
    api_key=os.getenv("ANTHROPIC_API_KEY", "ollama"),
    base_url=os.getenv("ANTHROPIC_BASE_URL", "http://host.docker.internal:11434"),
)
messages = [{"role": "user", "content": prompt}]
final_text = ""

for _ in range(max_turns):
    resp = client.messages.create(
        model=os.getenv("CLAUDE_MODEL", "qwen2.5-coder:1.5b-instruct"),
        max_tokens=512,
        messages=messages,
        system="Answer step-by-step. If complete, start with 'DONE:'.",
    )
    text = "".join(
        block.text for block in resp.content if getattr(block, "type", "") == "text"
    )
    final_text = text
    if text.startswith("DONE:"):
        print(text[len("DONE:") :].strip())
        raise SystemExit(0)

    messages.append({"role": "assistant", "content": text})
    messages.append(
        {
            "role": "user",
            "content": "Continue. If finished, respond with 'DONE: <answer>'.",
        }
    )

print(final_text)
