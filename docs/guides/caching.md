# Control caching

The gateway can answer a repeated request from a cache instead of calling a provider. A cache hit spends no provider quota, no free quota, and no budget.

## Know what the exact cache stores

The exact cache matches a request byte for byte, after it drops `model`, `stream`, `stream_options`, and `user`. A streaming request and a non-streaming one with the same messages share an entry.

The gateway never caches:

- A request with `tools`, `functions`, or a `tool` message.
- An answer that holds a tool call or did not finish.
- An error.
- An answer to a request that context handoff trimmed.

Entries last one hour by default. The operator sets this with `CACHE_TTL`.

## Set a route's cache mode

Each route has a `cache` field:

| Value | Meaning |
| --- | --- |
| `auto` | Default. Cache only requests that set `"temperature": 0` and that the rules above allow. A request with any other temperature, or none, asks for varied answers, so `auto` does not cache it. |
| `always` | Cache every request the rules above allow, whatever its temperature. |
| `off` | Never cache this route. |

Set it in `POST /api/routes` or `PUT /api/routes/{id}`.

## Turn caching off for the whole workspace

Send `"cache_enabled": false` in `PUT /api/workspace/settings`. This setting overrides every route.

`PUT /api/workspace/settings` replaces the whole settings document. Read the settings with `GET`, change the one field, and send the whole object back.

## Turn on the semantic cache

The semantic cache also answers a request whose last message is worded differently but means the same thing, when the conversation before it is identical.

To use it:

1. Confirm that the operator runs the gateway with `SEMANTIC_CACHE=on`.
2. Add a credential that can compute embeddings. A Gemini credential works.
3. Send `"semantic_cache_enabled": true` in `PUT /api/workspace/settings`.

## Tell a hit from a miss

Read the `X-Cache` response header:

- `HIT`: the answer came from a cache. `X-Fallback-Attempts` is `0`.
- `MISS`: the request could be cached but was not in the cache. The answer is stored after it finishes.
- No header: the request could not be cached.

In `GET /api/usage`, each day shows `cache_hits`, and each recent event shows `cached`.
