# Errors

Every error from `/v1` and `/api` uses OpenAI's error shape:

```json
{
	"error": {
		"message": "The model `chatt` does not exist. Create a route with this alias first.",
		"type": "invalid_request_error",
		"param": "model",
		"code": "model_not_found"
	}
}
```

`param` names the field at fault, or is `null`. Branch on `code`, not on `message`: the wording of messages can change.

Problems at a provider never return `500`. A `500` with code `internal_error` means the gateway itself failed. Report it with the `X-Request-Id` header.

## Data plane errors (`/v1`)

| Status | `code` | Cause | What to do |
| --- | --- | --- | --- |
| 400 | `invalid_body` | The body could not be read | Send a complete body |
| 400 | `invalid_json` | The body is not valid JSON | Fix the JSON |
| 400 | `invalid_value` | A field is missing or wrong. `param` names it. | Fix the field |
| 400 | `context_length_exceeded` | Every target said the conversation is too long. The message states the largest window. | Shorten the conversation, or add a target with a larger window |
| 400 | `upstream_invalid_request` | The provider refused the request as invalid | Check the parameters the provider supports |
| 401 | `invalid_api_key` | The gateway key is missing, unknown, or revoked | Send a valid `Authorization: Bearer gwk_...` |
| 403 | `email_not_verified` | The workspace owner has not confirmed their email | Confirm the address |
| 404 | `model_not_found` | No route in the workspace has this alias | Create the route, or fix `model` |
| 408 | `request_timeout` | The client sent the body too slowly | Retry |
| 413 | `body_too_large` | The body is over 4 MiB | Send a smaller request |
| 429 | `rate_limit_exceeded` | A gateway rate limit for the key, the workspace, or the client address | Wait for `Retry-After` |
| 429 | `too_many_concurrent_requests` | The workspace has too many requests in progress | Wait for one to finish |
| 429 | `upstream_rate_limited` | Every target tried was rate limited or out of quota | Wait for `Retry-After`, or add targets |
| 429 | `budget_exceeded` | A blocking monthly budget is spent and no free target is left. `type` is `insufficient_quota`. No `Retry-After`. | Raise the budget, or wait for the month to reset |
| 502 | `upstream_model_unavailable` | The provider does not offer this model to the key | Fix the target's model name |
| 502 | `provider_unavailable` | The gateway has no adapter for the route's provider | Use a supported provider |
| 502 | `upstream_timeout` | The provider did not answer in time | Retry, or raise `first_byte_timeout_seconds` |
| 502 | `upstream_error` | The provider failed in another way | Retry |

When every target fails, the gateway returns one error: `429` if any target was rate limited, else `400 context_length_exceeded` if every target said the conversation was too long, else the failure all targets shared, else `502 upstream_error`.

A failure after streaming has started arrives as a final `data: {"error": ...}` event with one of the codes above. The HTTP status stays `200`.

## Control plane errors (`/api`)

| Status | `code` | Cause |
| --- | --- | --- |
| 400 | `missing_body`, `invalid_body`, `invalid_json` | The body is empty, unreadable, or not one JSON object |
| 400 | `unknown_field` | The body has a field the endpoint does not accept |
| 400 | `invalid_value` | A field is wrong. `param` names it. |
| 400 | `invalid_token` | A verification or reset token is bad, used, or expired |
| 401 | `not_authenticated` | No valid session |
| 401 | `invalid_credentials` | Wrong email or password at sign-in |
| 403 | `csrf_failed` | `X-CSRF-Token` is missing or does not match the session |
| 403 | `origin_not_allowed` | The request's `Origin` is not in `ALLOWED_ORIGINS` |
| 403 | `email_not_verified` | The endpoint needs a confirmed email address |
| 403 | `invalid_credentials` | Wrong current password when changing the password |
| 404 | `not_found` | No such resource in this workspace |
| 405 | `method_not_allowed` | The endpoint does not take this method |
| 409 | `alias_taken` | Another route has this alias |
| 409 | `credential_in_use` | A route still uses the credential |
| 409 | `credential_limit_reached`, `gateway_key_limit_reached`, `route_limit_reached` | The workspace is at its limit |
| 413 | `body_too_large` | The body is over 64 KiB |
| 415 | `unsupported_media_type` | `Content-Type` is not `application/json` |
| 429 | `rate_limit_exceeded` | Too many requests. See `Retry-After`. |
| 503 | `rate_limiter_unavailable` | The rate limiter cannot be reached. The control plane refuses rather than run unlimited. |
