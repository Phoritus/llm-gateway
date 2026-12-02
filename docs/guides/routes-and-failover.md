# Set up failover and free-first routing

A route sends a request to its first target and, if that target fails before answering, to the next. This guide builds a route with three providers.

## Add a credential for each provider

Add one credential per provider key with `POST /api/credentials`. The `provider` field takes one of these values:

| `provider` | Service |
| --- | --- |
| `groq` | Groq |
| `gemini` | Google Gemini, through its OpenAI-compatible endpoint |
| `openrouter` | OpenRouter |
| `cerebras` | Cerebras |
| `mistral` | Mistral |
| `openai` | OpenAI |
| `anthropic` | Anthropic |
| `custom` | Your own OpenAI-compatible server. See [Connect a custom endpoint](custom-endpoints.md) |

Test each key with `POST /api/credentials/{id}/test` before you use it in a route.

## Create a route with several targets

List the targets in the order you want them tried:

```json
{
	"alias": "chat",
	"max_hops": 3,
	"targets": [
		{"credential_id": "<groq id>", "model": "llama-3.3-70b-versatile"},
		{"credential_id": "<gemini id>", "model": "gemini-2.5-flash"},
		{"credential_id": "<openrouter id>", "model": "meta-llama/llama-3.3-70b-instruct:free"}
	]
}
```

Send it with `POST /api/routes`. The model names are the provider's own. Check the provider's model list, because providers rename and retire models often.

`max_hops` is how many targets one request may try, from 1 to 10. A request that fails on every target it tries gets one error:

- `429` with `Retry-After` if any target was rate limited.
- `400` with `context_length_exceeded` if every target said the conversation was too long.
- `502` otherwise.

## Put free tiers first

To try targets that still have free quota before the paid ones, set `"free_first": true`. The gateway moves the targets that have free quota left to the front and keeps your order inside each group.

A target counts as free only when the provider's model is in the gateway's free-quota catalogue. A paid target stays where you put it.

## Give a slow model more time

The gateway waits 30 seconds for a target's first chunk before it moves on. A reasoning model can take longer to start. To give one target more time, set `first_byte_timeout_seconds` on it, from 1 to 300:

```json
{"credential_id": "<openai id>", "model": "o3", "first_byte_timeout_seconds": 120}
```

## Handle long conversations

`context_handoff` decides what the route does with a conversation that may not fit every target. It takes effect only when the operator has turned on `CONTEXT_HANDOFF`.

| Value | What the route does |
| --- | --- |
| `reorder` | Default. Tries the targets whose context window fits the conversation first. |
| `trim` | Also shortens the conversation to fit a smaller target. It keeps system messages, tools, and the latest turn, and removes older turns. |
| `off` | Tries targets in the order listed, whatever their size. |

The `X-Context-Handoff` response header says what happened. An answer to a trimmed request is never cached.

## Change a route

`PUT /api/routes/{id}` replaces the whole route, including the full target list. Send every field you want to keep.

Any `PUT` makes the route's cached answers stale, even one that changes nothing.

## See which target answered

Every response carries `X-Fallback-Attempts` and `X-Fallback-Trail`. For example:

```
X-Fallback-Attempts: 2
X-Fallback-Trail: groq/llama-3.3-70b-versatile=rate_limited, gemini/gemini-2.5-flash=ok
```

See [Response headers](../reference/headers.md) for every outcome.
