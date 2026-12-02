# Control plane API (`/api`)

The control plane is the API the dashboard calls to manage a workspace. Base URL: `https://gateway.example.com/api`.

## Conventions

- Request and response bodies are JSON. A request body must be one JSON object of at most 64 KiB, with `Content-Type: application/json`.
- A body field the endpoint does not know is refused with `400` and code `unknown_field`.
- Lists come back as `{"data": [...]}`.
- Times are RFC 3339 in UTC.
- Money is US dollars as a number.
- Errors use the shape described in [Errors](errors.md).

## Authentication

`POST /api/auth/login` sets two cookies:

| Cookie | Readable by JavaScript | Purpose |
| --- | --- | --- |
| `gw_session` | No (`HttpOnly`) | The session |
| `gw_csrf` | Yes | The CSRF token |

In production the names carry a `__Host-` prefix, or `__Secure-` when `COOKIE_DOMAIN` is set. Both cookies use `SameSite=Lax`.

Every authenticated `POST`, `PUT`, `PATCH`, and `DELETE` must send the CSRF cookie's value in the `X-CSRF-Token` header. A browser request must also come from an origin in `ALLOWED_ORIGINS`. Cross-origin requests from an allowed origin must send credentials (`fetch(..., {credentials: "include"})`).

A session lasts up to `SESSION_TTL` (14 days by default) and ends sooner after `SESSION_IDLE_TTL` (24 hours by default) without use.

Endpoints marked **Verified** need a confirmed email address. Without one they answer `403` with code `email_not_verified`.

## Auth

### `POST /api/auth/signup`

Body: `email`, `password` (at least 12 characters), `workspace_name`.

Returns `201` with `{"status": "pending_verification"}` and sends a confirmation email. The response is the same whether or not the address already has an account.

### `POST /api/auth/login`

Body: `email`, `password`.

Returns `200`, sets the cookies, and returns the same body as `GET /api/me`. Wrong credentials return `401` with code `invalid_credentials`. An account with an unconfirmed address can still sign in.

### `POST /api/auth/logout`

Ends the current session and clears the cookies. Returns `{"status": "signed_out"}`.

### `GET /api/auth/verify-email?token=...` and `POST /api/auth/verify-email`

Confirms an email address. `POST` takes `{"token": "..."}`. Returns `{"status": "email_verified"}`. A bad, used, or expired token returns `400` with code `invalid_token`. Tokens last `VERIFICATION_TTL` (24 hours by default).

### `POST /api/auth/resend-verification`

Body: `email`. Returns `202` with `{"status": "verification_sent"}`.

### `POST /api/auth/forgot-password`

Body: `email`. Returns `202` with `{"status": "reset_requested"}` and emails a reset link if the account exists. Reset tokens last `RESET_TTL` (15 minutes by default).

### `POST /api/auth/reset-password`

Body: `token`, `password`. Returns `{"status": "password_reset"}` and ends every session of the account.

## Account

These endpoints need a session but not a confirmed address.

### `GET /api/me`

```json
{
	"user": {"id": "...", "email": "you@example.com", "email_verified": true, "email_verified_at": "2026-12-02T10:00:00Z"},
	"workspace": {"id": "...", "name": "My team"},
	"session": {"expires_at": "2026-12-16T10:00:00Z"}
}
```

### `POST /api/auth/change-password`

Body: `current_password`, `new_password`. A wrong current password returns `403` with code `invalid_credentials`. Returns `{"status": "password_changed"}`.

### `POST /api/auth/logout-all`

Ends every session of the account. Returns `{"status": "all_sessions_signed_out"}`.

## Credentials

**Verified.**

### `GET /api/credentials`

Returns the workspace's credentials:

```json
{"data": [{
	"id": "...",
	"provider": "groq",
	"name": "Groq free",
	"last4": "ab12",
	"base_url": null,
	"created_at": "2026-12-02T10:00:00Z",
	"last_check": {"result": "ok", "checked_at": "2026-12-02T11:00:00Z"}
}]}
```

`last_check` is `null` until a check has run. The gateway checks each key once a day.

### `POST /api/credentials`

| Field | Rules |
| --- | --- |
| `provider` | `openai`, `groq`, `cerebras`, `openrouter`, `mistral`, `gemini`, `anthropic`, or `custom` |
| `name` | 1 to 100 characters |
| `secret` | 20 to 512 printable ASCII characters, no spaces |
| `base_url` | Required for `custom` and refused for every other provider. See [Connect a custom endpoint](../guides/custom-endpoints.md). |

Returns `201` with the credential. A workspace holds at most 50: the 51st returns `409` with code `credential_limit_reached`.

### `DELETE /api/credentials/{id}`

Returns `204`. A credential a route still uses returns `409` with code `credential_in_use`.

### `POST /api/credentials/{id}/test`

Calls the provider with the key and records the result in `last_check`.

```json
{"ok": false, "code": "key_rejected", "message": "..."}
```

| `code` | Meaning |
| --- | --- |
| (none, `ok: true`) | The key works |
| `key_rejected` | The provider refused the key |
| `quota_exhausted` | The key has no quota left |
| `rate_limited` | The provider is rate limiting the key |
| `provider_timeout` | The provider did not answer in time |
| `provider_error` | The provider returned an error |
| `provider_unavailable` | This gateway has no adapter for the provider |

## Gateway keys

**Verified.**

### `GET /api/gateway-keys`

```json
{"data": [{
	"id": "...",
	"name": "laptop",
	"prefix": "gwk_AbCd",
	"created_at": "2026-12-02T10:00:00Z",
	"last_used_at": "2026-12-02T10:05:00Z",
	"revoked_at": null,
	"monthly_budget_usd": null,
	"budget_action": "block",
	"spent_this_month_usd": 0.42
}]}
```

`last_used_at` is updated about once a minute.

### `POST /api/gateway-keys`

Body: `name`, and optionally `monthly_budget_usd` and `budget_action`. Returns `201` with the key's fields and a `key` field holding the full key. The full key is shown only in this response. A workspace holds at most 50 active keys: the 51st returns `409` with code `gateway_key_limit_reached`.

### `PUT /api/gateway-keys/{id}/budget`

Body: `monthly_budget_usd` (a number from 0 to 1000000000, or `null` for none) and `budget_action` (`block` or `warn`, `block` when omitted). Returns the key.

### `DELETE /api/gateway-keys/{id}`

Revokes the key. Returns `204`. The key stops working within about one second.

## Routes

**Verified.**

### Route object

| Field | Type | Default | Rules |
| --- | --- | --- | --- |
| `id` | string | | Read only |
| `alias` | string | | 1 to 64 characters of letters, digits, `.`, `_`, `-`, `:`, or `/`, starting with a letter or digit. Unique in the workspace. |
| `free_first` | boolean | `false` | |
| `cache` | string | `auto` | `auto`, `always`, or `off` |
| `context_handoff` | string | `reorder` | `off`, `reorder`, or `trim` |
| `max_hops` | integer | `3` | 1 to 10 |
| `targets` | array | | 1 to 10 targets, no target repeated |
| `targets[].credential_id` | string | | A credential in the workspace |
| `targets[].model` | string | | The provider's model name, 1 to 200 printable ASCII characters, no spaces |
| `targets[].first_byte_timeout_seconds` | integer or null | `null` (30 s) | 1 to 300 |
| `created_at`, `updated_at` | time | | Read only |

### `GET /api/routes`

Returns `{"data": [route, ...]}`.

### `POST /api/routes`

Creates a route. Returns `201`. An alias in use returns `409` with code `alias_taken`. A workspace holds at most 100 routes: the 101st returns `409` with code `route_limit_reached`.

### `PUT /api/routes/{id}`

Replaces the route, including the whole target list. Returns `200`. Any `PUT` stops the route's cached answers from being served.

### `DELETE /api/routes/{id}`

Returns `204`.

## Usage

**Verified.**

### `GET /api/usage?from=&to=&route=`

| Parameter | Format | Default |
| --- | --- | --- |
| `from` | `YYYY-MM-DD` | 30 days before `to` |
| `to` | `YYYY-MM-DD`, inclusive | Today (UTC) |
| `route` | A route alias | Every route |

A range covers at most 366 days.

```json
{
	"days": [{
		"day": "2026-12-02", "route": "chat", "vendor": "groq", "model": "llama-3.3-70b-versatile",
		"requests": 120, "errors": 2, "prompt_tokens": 40000, "completion_tokens": 9000,
		"avg_latency_ms": 820, "cache_hits": 15, "cost_usd": 0.031, "unpriced_requests": 0
	}],
	"recent": [{
		"created_at": "2026-12-02T10:05:00Z", "route": "chat", "vendor": "groq", "model": "llama-3.3-70b-versatile",
		"status": 200, "outcome": "ok", "attempts": 1, "prompt_tokens": 300, "completion_tokens": 80,
		"latency_ms": 900, "ttft_ms": 210, "cached": false, "context_handoff": null, "cost_usd": 0.0002
	}],
	"budget": {
		"monthly_budget_usd": 20, "budget_action": "block", "spent_this_month_usd": 3.12,
		"period": "2026-12", "resets_at": "2027-01-01T00:00:00Z"
	}
}
```

`recent` holds the 50 latest events of the workspace. An event's `cost_usd` is `null` when the model has no price. `outcome` is one of `ok`, `stream_error`, `client_gone`, `budget_exceeded`, or a router outcome listed in [Response headers](headers.md#x-fallback-trail).

## Logs

**Verified.** See [Log prompts and answers](../guides/prompt-logs.md).

### `GET /api/logs?route=&from=&to=&cursor=&limit=`

| Parameter | Format | Default |
| --- | --- | --- |
| `route` | A route alias | Every route |
| `from` | RFC 3339, inclusive | No lower bound |
| `to` | RFC 3339, exclusive | No upper bound |
| `cursor` | The previous page's `next_cursor` | First page |
| `limit` | 1 to 50 | 20 |

```json
{
	"logging": {"enabled": true, "retention_days": 7, "on_disable": "kept until retention; ..."},
	"logs": [{
		"id": "...", "created_at": "2026-12-02T10:05:00Z", "key_id": "...", "route": "chat",
		"vendor": "groq", "model": "llama-3.3-70b-versatile", "status": 200, "outcome": "ok",
		"request": "{\"model\":\"chat\",...}", "response": "{...}",
		"request_truncated": false, "response_truncated": false
	}],
	"next_cursor": null
}
```

Logs come newest first.

### `DELETE /api/logs`

Deletes every log of the workspace. Returns `204`.

## Workspace settings

**Verified.**

### `GET /api/workspace/settings`

```json
{
	"cache_enabled": true,
	"semantic_cache_enabled": false,
	"prompt_logging_enabled": false,
	"prompt_log_retention_days": 7,
	"monthly_budget_usd": null,
	"budget_action": "block"
}
```

### `PUT /api/workspace/settings`

Replaces the whole document. A field left out takes its default, not its current value.

| Field | Default | Rules |
| --- | --- | --- |
| `cache_enabled` | `true` | Overrides every route's `cache` when `false` |
| `semantic_cache_enabled` | `false` | Has an effect only when the operator set `SEMANTIC_CACHE=on` |
| `prompt_logging_enabled` | `false` | |
| `prompt_log_retention_days` | `7` | 1 to 30. `0` means 7. |
| `monthly_budget_usd` | `null` | 0 to 1000000000, or `null` for no budget |
| `budget_action` | `block` | `block` or `warn` |

## Health

These endpoints sit at the server root, outside `/api`, and need no authentication.

| Endpoint | Answer |
| --- | --- |
| `GET /healthz` | `200 {"status":"ok"}` while serving. `503 {"status":"draining"}` while shutting down. |
| `GET /readyz` | `200 {"status":"ready","checks":{...}}` when Postgres and Redis answer. Otherwise `503` with `"status":"not_ready"`, and each check is `ok` or `unreachable`. |

## Control plane rate limits

See [Limits](limits.md#control-plane). A refused request gets `429` with code `rate_limit_exceeded` and `Retry-After`.
