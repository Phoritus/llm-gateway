# Use the gateway from your code and tools

The gateway accepts any client that speaks OpenAI's Chat Completions API. Every client needs the same three values:

| Setting | Value |
| --- | --- |
| Base URL | `https://gateway.example.com/v1` |
| API key | Your gateway key, `gwk_...` |
| Model | A route alias from your workspace, such as `chat` |

To list the model names a key can use, call `GET /v1/models`. It returns your workspace's route aliases.

## Call the gateway with curl

```sh
curl https://gateway.example.com/v1/chat/completions \
	-H 'Authorization: Bearer gwk_...' \
	-H 'Content-Type: application/json' \
	-d '{"model":"chat","messages":[{"role":"user","content":"Hello"}]}'
```

To stream the answer, add `"stream": true`. The gateway sends server-sent events, one `data:` line per chunk, and ends with `data: [DONE]`.

## Call the gateway from Python

Install the official SDK with `pip install openai`.

```python
from openai import OpenAI

client = OpenAI(base_url="https://gateway.example.com/v1", api_key="gwk_...")

stream = client.chat.completions.create(
	model="chat",
	messages=[{"role": "user", "content": "Write a haiku about routers."}],
	stream=True,
)
for chunk in stream:
	print(chunk.choices[0].delta.content or "", end="")
```

To read the gateway's headers, use `with_raw_response`:

```python
raw = client.chat.completions.with_raw_response.create(model="chat", messages=[{"role": "user", "content": "Hi"}])
print(raw.headers.get("X-Fallback-Trail"), raw.headers.get("X-Cache"))
reply = raw.parse()
```

## Call the gateway from JavaScript or TypeScript

Install the official SDK with `npm install openai`.

```ts
import OpenAI from "openai";

const client = new OpenAI({ baseURL: "https://gateway.example.com/v1", apiKey: "gwk_..." });

const reply = await client.chat.completions.create({
	model: "chat",
	messages: [{ role: "user", content: "Hello" }],
});
console.log(reply.choices[0].message.content);
```

## Use the gateway in an IDE or a CLI tool

Any tool that lets you set an OpenAI-compatible provider works. Choose its "OpenAI" or "OpenAI-compatible" provider and enter the base URL, the gateway key, and the route alias as the model.

For example, in a Continue `config.yaml`:

```yaml
models:
	- name: Gateway chat
		provider: openai
		model: chat
		apiBase: https://gateway.example.com/v1
		apiKey: gwk_...
```

The repository checks the OpenAI Python SDK and the Continue CLI against the gateway with `make compat`.

## Send tools, JSON mode, and other parameters

The gateway forwards every top-level field of the request to the provider, including fields it does not know, such as `seed`, `response_format`, `logprobs`, and penalties. Tool calls work through the normal `tools` and `tool_choice` fields.

Two differences apply when a route sends a request to Anthropic:

- `temperature` and `top_p` are dropped.
- A request with no Anthropic equivalent is refused with `400`. Such requests include `n` greater than 1, `response_format` of type `json_object`, and an unknown content part.

## Handle errors

Errors use OpenAI's error shape, so the SDKs raise their normal exception types. The SDKs retry a `429` after `Retry-After` by themselves. A `429` with code `budget_exceeded` has no `Retry-After`, because the wait is until the next month. See [Errors](../reference/errors.md) for every code.

## Keep keys safe

- Create one gateway key per app or per machine. To cut off one app, revoke only its key.
- Never put a gateway key in browser code or a mobile app. Anyone who has the key can spend your provider quota.
- To cap what one key can spend, give it a budget. See [Set a monthly budget](budgets.md).
