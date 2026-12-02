# Response headers

The gateway adds these headers to `/v1` responses. OpenAI's SDKs ignore them, so reading them is optional.

## `X-Request-Id`

A unique id for the request. Every response carries it, on `/v1` and `/api`. Quote it when you report a problem: the gateway's logs and traces carry the same id.

## `X-Cache`

| Value | Meaning |
| --- | --- |
| `HIT` | The answer came from the exact cache or the semantic cache. No provider was called. |
| `MISS` | The request could be cached, and the cache did not hold it. The answer is stored when it finishes. |
| (absent) | The request could not be cached. See [Control caching](../guides/caching.md). |

## `X-Fallback-Attempts`

How many targets the gateway called for this request. `0` on a cache hit.

## `X-Fallback-Trail`

Each target the gateway considered, in order, as `vendor/model=outcome`, separated by `, `:

```
X-Fallback-Trail: groq/llama-3.3-70b-versatile=rate_limited, gemini/gemini-2.5-flash=ok
```

A target sent a shortened conversation by context handoff carries `+trimmed`, as in `gemini/gemini-2.5-flash=ok+trimmed`.

| Outcome | Meaning |
| --- | --- |
| `ok` | The target answered |
| `skipped` | Not called, because a recent failure, the circuit breaker, or a bench put it aside |
| `rate_limited` | The provider answered 429 |
| `quota` | The key's quota is used up |
| `auth` | The provider refused the key |
| `model_unavailable` | The key cannot use this model |
| `context_too_long` | The conversation does not fit the model's context window |
| `invalid_request` | The provider refused the request as invalid |
| `timeout` | No first chunk within the target's first-byte timeout |
| `upstream_error` | The provider failed in another way |
| `unavailable` | This gateway has no adapter for the provider |

## `X-Context-Handoff`

Present when context handoff changed the request. The operator must have set `CONTEXT_HANDOFF=on`.

| Value | Meaning |
| --- | --- |
| `reordered` | Targets whose window fits the conversation were tried first |
| `trimmed; omitted=N; cleared_tool_results=M` | The answering target got a shortened conversation: `N` messages left out and `M` old tool results cleared |
| `unfittable` | No target's window could hold even the messages that are never removed. The request was sent as it came. |

## `X-Budget-Remaining-USD`

US dollars left this month in the tightest budget that covers the request, read before the request ran. Present only when the workspace or the key has a budget and the spend could be read.

## `X-Budget-Cost-Basis`

How this request's cost was counted: `listed`, `free`, `unpriced`, or `cached`. See [Set a monthly budget](../guides/budgets.md#know-how-cost-is-counted).

## `Retry-After`

Seconds to wait before retrying. Sent with every `429` except `budget_exceeded`.
