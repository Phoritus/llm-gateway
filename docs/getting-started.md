# Getting started

In this tutorial, we create an account, add a provider key, build a route, mint a gateway key, and send a first chat completion through the gateway. At the end you have an OpenAI-compatible endpoint that any OpenAI SDK can call.

You need:

- An API key from one provider. A free Groq key or a free Gemini key works. This tutorial uses Groq.
- `curl`, or the dashboard. Every step shows the dashboard action and the matching API call.

The API calls in steps 1 to 5 use the control plane (`/api`). The control plane uses a session cookie and a CSRF token, so the examples keep cookies in a file named `cookies.txt`.

## Step 1: Create an account

In the dashboard, open **Sign up** and enter your email, a password of at least 12 characters, and a workspace name.

With the API:

```sh
curl -s -X POST https://gateway.example.com/api/auth/signup \
	-H 'Content-Type: application/json' \
	-d '{"email":"you@example.com","password":"a-long-password-123","workspace_name":"My team"}'
```

You see:

```json
{"status":"pending_verification"}
```

## Step 2: Confirm your email address

Open the email the gateway sent you and follow the link. The dashboard shows a confirmation page.

You cannot use credentials, routes, gateway keys, or `/v1` until the address is confirmed. If the email did not arrive, call `POST /api/auth/resend-verification` with `{"email":"you@example.com"}`.

## Step 3: Sign in

In the dashboard, open **Sign in**.

With the API, sign in and save the cookies:

```sh
curl -s -c cookies.txt -X POST https://gateway.example.com/api/auth/login \
	-H 'Content-Type: application/json' \
	-d '{"email":"you@example.com","password":"a-long-password-123"}'
```

The response describes your user, workspace, and session. Two cookies are now in `cookies.txt`: the session cookie (`gw_session`) and the CSRF cookie (`gw_csrf`). In production their names carry a `__Host-` prefix.

Every later `POST`, `PUT`, and `DELETE` to `/api` must send the CSRF cookie's value in the `X-CSRF-Token` header. Read it into a shell variable:

```sh
CSRF=$(awk '/gw_csrf/ {print $7}' cookies.txt)
```

## Step 4: Add a provider credential

A credential is one of your provider keys, stored encrypted. In the dashboard, open **Credentials**, select **Add credential**, choose **Groq**, and paste your key.

With the API:

```sh
curl -s -b cookies.txt -X POST https://gateway.example.com/api/credentials \
	-H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
	-d '{"provider":"groq","name":"Groq free","secret":"gsk_your_groq_key"}'
```

You see the credential with only the last 4 characters of the key:

```json
{"id":"7f1c...","provider":"groq","name":"Groq free","last4":"ab12","base_url":null,"created_at":"2026-12-02T10:00:00Z","last_check":null}
```

Save the `id`. To check that the key works, call `POST /api/credentials/{id}/test`. A working key answers `{"ok":true}`.

## Step 5: Create a route

A route is the model name your app sends. It maps to one or more provider models, tried in order. Create a route named `chat` that sends requests to Groq's `llama-3.1-8b-instant`:

```sh
curl -s -b cookies.txt -X POST https://gateway.example.com/api/routes \
	-H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
	-d '{"alias":"chat","targets":[{"credential_id":"7f1c...","model":"llama-3.1-8b-instant"}]}'
```

You see the route with its defaults filled in: `cache` is `auto`, `context_handoff` is `reorder`, and `max_hops` is `3`.

## Step 6: Create a gateway key

A gateway key is what your app sends instead of a provider key. In the dashboard, open **Gateway keys** and select **Create key**.

With the API:

```sh
curl -s -b cookies.txt -X POST https://gateway.example.com/api/gateway-keys \
	-H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
	-d '{"name":"laptop"}'
```

The response contains a `key` that starts with `gwk_`. Copy it now. The gateway stores only its hash and never shows it again.

## Step 7: Send your first chat completion

Call `/v1/chat/completions` with the gateway key and the route name as `model`:

```sh
curl -s https://gateway.example.com/v1/chat/completions \
	-H 'Authorization: Bearer gwk_...' \
	-H 'Content-Type: application/json' \
	-d '{"model":"chat","messages":[{"role":"user","content":"Say hello in five words."}]}'
```

You see an OpenAI-shaped answer:

```json
{
	"id": "chatcmpl-...",
	"object": "chat.completion",
	"model": "llama-3.1-8b-instant",
	"choices": [{"index": 0, "message": {"role": "assistant", "content": "Hello there, nice to meet!"}, "finish_reason": "stop"}],
	"usage": {"prompt_tokens": 14, "completion_tokens": 7, "total_tokens": 21}
}
```

Run the same command with `-i` to see the gateway's headers. `X-Fallback-Trail: groq/llama-3.1-8b-instant=ok` names the target that answered.

## Step 8: Send the same request with the OpenAI SDK

The gateway speaks OpenAI's format, so the official SDK works unchanged. Point `base_url` at the gateway:

```python
from openai import OpenAI

client = OpenAI(base_url="https://gateway.example.com/v1", api_key="gwk_...")
reply = client.chat.completions.create(
	model="chat",
	messages=[{"role": "user", "content": "Say hello in five words."}],
)
print(reply.choices[0].message.content)
```

## Step 9: See the cache answer

A route with the default `cache: auto` caches requests that set `temperature` to `0`. Add `temperature=0` to the call above and run it twice. The second answer comes from the cache: it carries `X-Cache: HIT` and makes no provider call.

## Next steps

- Add a second provider and make the route fail over to it: [Set up failover and free-first routing](guides/routes-and-failover.md).
- Connect your IDE or another tool: [Use the gateway from your code and tools](guides/sdks-and-tools.md).
- See your requests and costs: `GET /api/usage`, described in the [Control plane API](reference/control-plane-api.md#usage).
