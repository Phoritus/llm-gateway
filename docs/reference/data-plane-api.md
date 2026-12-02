# Data plane API (`/v1`)

The data plane is the OpenAI-compatible API that apps call. Base URL: `https://gateway.example.com/v1`.

## Authentication

Every request sends a gateway key:

```
Authorization: Bearer gwk_...
```

The scheme name is matched without regard to case. A missing, unknown, or revoked key gets `401` with code `invalid_api_key` and a `WWW-Authenticate: Bearer realm="llm-gateway"` header. A key whose workspace owner has not confirmed their email gets `403` with code `email_not_verified`.

## `POST /v1/chat/completions`

Creates a chat completion. Request and response follow OpenAI's Chat Completions format.

### Request body

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `model` | string | Yes | A route alias in the key's workspace. Not an upstream model name. |
| `messages` | array | Yes | At least one message. `role` is `system`, `developer`, `user`, `assistant`, or `tool`. `content` is a string, an array of content parts, or `null`. |
| `stream` | boolean | No | `true` sends server-sent events. |
| `stream_options` | object | No | `{"include_usage": true}` adds a final chunk with `usage`. |
| `temperature` | number | No | `0` makes the request cacheable on a route with `cache: auto`. Dropped for Anthropic targets. |
| `top_p` | number | No | Dropped for Anthropic targets. |
| `max_tokens` | integer | No | |
| `stop` | string or array | No | |
| `tools` | array | No | A request with tools is never cached. |
| `tool_choice` | string or object | No | |
| `user` | string | No | Not part of the cache key. |
| Any other field | any | No | Forwarded to the provider unchanged, such as `seed`, `response_format`, `n`, and `logprobs`. |

The body is at most 4 MiB.

### Response

Without `stream`, the response is a `chat.completion` object:

```json
{
	"id": "chatcmpl-...",
	"object": "chat.completion",
	"created": 1764669600,
	"model": "llama-3.3-70b-versatile",
	"choices": [
		{"index": 0, "message": {"role": "assistant", "content": "..."}, "finish_reason": "stop"}
	],
	"usage": {"prompt_tokens": 12, "completion_tokens": 40, "total_tokens": 52}
}
```

`model` is the upstream model that answered.

With `stream: true`, the response is `text/event-stream`. Each event is `data: <chat.completion.chunk JSON>`, and the stream ends with `data: [DONE]`.

### Streaming failures

The gateway reads the provider's first chunk before it sends any header. If the provider fails before that chunk, the gateway can try the next target, and an error comes back as a normal HTTP status.

After the first chunk is sent, the status is already `200`. If the provider then fails, the gateway sends one final event with an error and ends the stream:

```
data: {"error":{"message":"The upstream provider failed to answer.","type":"server_error","param":null,"code":"upstream_error"}}
```

### Response headers

| Header | When |
| --- | --- |
| `X-Request-Id` | Always |
| `X-Cache` | `HIT` or `MISS` on a cacheable request |
| `X-Fallback-Attempts` | When the request was routed or answered from the cache |
| `X-Fallback-Trail` | When the request was routed |
| `X-Context-Handoff` | When context handoff changed the request |
| `X-Budget-Remaining-USD`, `X-Budget-Cost-Basis` | When a budget covers the request |
| `Retry-After` | On `429`, except `budget_exceeded` |

See [Response headers](headers.md) for values.

### Timeouts

- One request, streaming included, may take up to `V1_REQUEST_TIMEOUT`, 5 minutes by default.
- Each target has 30 seconds to send its first chunk, unless the route sets `first_byte_timeout_seconds`.
- Failover across targets stops after 45 seconds.

When the client disconnects, the gateway cancels the provider call.

## `GET /v1/models`

Lists the route aliases in the key's workspace, in OpenAI's list shape. It never lists upstream models.

```json
{
	"object": "list",
	"data": [
		{"id": "chat", "object": "model", "created": 1764669600, "owned_by": "llm-gateway"}
	]
}
```

This call counts as one request against the key's rate limit and uses no tokens.

## Rate limits

Each key and each workspace has a request and token budget per minute, and each workspace has a cap on requests in progress. See [Limits](limits.md).
