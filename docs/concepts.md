# How the gateway works

This page explains the parts of the gateway and why it is shaped the way it is. For steps, read [Getting started](getting-started.md).

## Bring your own keys

The gateway does not sell model access. You add keys you already have, from Groq, Gemini, OpenRouter, OpenAI, Mistral, Cerebras, Anthropic, or any OpenAI-compatible server. The gateway encrypts each key with AES-256-GCM before storing it and never returns it. The dashboard shows only its last 4 characters.

Your provider pays for nothing you did not ask for, and your provider's terms still apply. The gateway's job is to make those keys easier and safer to use from many apps.

## Two planes, two kinds of authentication

The gateway serves two APIs from one service:

- The **data plane**, under `/v1`, is what your apps call. It is OpenAI-compatible and authenticates with a gateway key in `Authorization: Bearer gwk_...`.
- The **control plane**, under `/api`, is what the dashboard calls. It authenticates with a session cookie, and every state-changing request carries a CSRF token.

A gateway key cannot call `/api`, and a session cannot call `/v1`. A leaked gateway key can spend your provider quota through `/v1` until you revoke it. It cannot read your provider keys, mint more gateway keys, or change routes.

## Workspaces

Everything you create belongs to a workspace: credentials, routes, gateway keys, usage history, settings, and logs. Signing up creates one workspace with you as its only member. No request can read or change another workspace's data.

## Credentials, routes, and targets

A **credential** is one provider key. A workspace holds up to 50.

A **route** is a model name you invent, such as `chat` or `coder`. Your app sends that name as `model`. The gateway never exposes upstream model names in `GET /v1/models`. It lists only your routes.

A route holds an ordered list of 1 to 10 **targets**. A target is a pair: a credential and the upstream model to ask for with it, such as Groq's key with `llama-3.3-70b-versatile`.

Routes are the reason the gateway exists. Your app code says `model="chat"` once. You change which providers answer, and in what order, in the dashboard, without a deploy.

## Failover

The gateway tries a route's targets in order. When a target fails with a rate limit, a quota error, a timeout, a bad key, or a server error, the gateway tries the next one. It stops after `max_hops` attempts (3 by default) or 45 seconds.

Failover happens only before the first chunk of the answer reaches your app. After the gateway has sent a chunk, it cannot take it back, so a failure mid-stream ends the stream with an error event instead. This rule keeps every answer coming from one model.

The gateway also remembers failures for a short time. A target that just returned 429 is skipped for a while, a provider that keeps failing is skipped by a circuit breaker, and a model a key cannot use is benched. These skips are shared by every gateway instance.

`X-Fallback-Trail` shows each target the request went through and how it ended. See [Response headers](reference/headers.md).

## Free-first routing

A route with `free_first` on moves the targets that have free quota left to the front, keeping your order within each group. The gateway counts free-tier requests and tokens itself, from a catalogue of each provider's published free limits.

These counts are the gateway's own. A key you also use outside the gateway makes them wrong. So the gateway only reorders. It never drops a target, and a free target that is really exhausted answers 429 and the next target runs.

## Caching

The **exact cache** stores an answer under a hash of the route and the request. When an identical request arrives, the gateway answers from the cache, makes no provider call, and spends no quota. By default it stores answers to requests that set `temperature` to `0` and use no tools, for one hour. A route set to `always` caches any temperature.

The **semantic cache** also answers a request that is worded differently but means the same thing. It is off by default, needs the operator to enable it, and needs your workspace to opt in. See [Control caching](guides/caching.md).

Any change to a route, even saving it unchanged, stops its old cached answers from being served.

## Context handoff

Providers differ in how much conversation they accept. With context handoff, a route can send a long conversation to the targets whose context window fits it first (`reorder`, the default), or also shorten the conversation to fit a smaller target (`trim`). Trimming keeps every system message, the tools, and the latest turn, and removes whole older turns. The operator turns this feature on with `CONTEXT_HANDOFF`.

## Budgets

A budget caps what a workspace or one gateway key spends in a calendar month (UTC), in US dollars. The gateway prices each answer from a table of list prices. When a blocking budget is spent, the route narrows to free-tier targets, and if none is left, the request is refused with `budget_exceeded`. See [Set a monthly budget](guides/budgets.md).

## Usage and logs

The gateway records one usage event per request: route, provider, model, status, tokens, latency, cost, and whether it was a cache hit. It never records the prompt in usage history.

Prompt logging is separate and off by default. When you turn it on, the gateway stores each request body and answer, with secrets such as API keys, bearer tokens, and private keys redacted, for 1 to 30 days. See [Log prompts and answers](guides/prompt-logs.md).
