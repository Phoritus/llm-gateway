# LLM Gateway documentation

LLM Gateway is an OpenAI-compatible API that sits in front of your own provider keys. You bring keys for providers such as Groq, Gemini, OpenRouter, OpenAI, Mistral, Cerebras, and Anthropic. The gateway gives your apps one endpoint and one key, and it handles failover between providers, free-tier-first routing, response caching, usage tracking, and monthly budgets.

These pages are the source for the documentation section of the dashboard. Each file is plain Markdown with one `#` heading, so the frontend can render each one as a page and build the menu from the table below.

## Pages

The pages are grouped by what the reader wants to do. Read them in this order if you are new.

| Order | Page | Kind | Read it to |
| --- | --- | --- | --- |
| 1 | [Getting started](getting-started.md) | Tutorial | Go from a new account to your first chat completion |
| 2 | [How the gateway works](concepts.md) | Explanation | Understand workspaces, credentials, routes, targets, and gateway keys |
| 3 | [Use the gateway from your code and tools](guides/sdks-and-tools.md) | How-to | Connect the OpenAI SDKs, curl, and IDE tools |
| 4 | [Set up failover and free-first routing](guides/routes-and-failover.md) | How-to | Chain several providers behind one model name |
| 5 | [Control caching](guides/caching.md) | How-to | Turn the exact and semantic caches on or off |
| 6 | [Set a monthly budget](guides/budgets.md) | How-to | Cap spend per workspace or per gateway key |
| 7 | [Log prompts and answers](guides/prompt-logs.md) | How-to | Turn prompt logging on, read logs, and delete them |
| 8 | [Connect a custom endpoint](guides/custom-endpoints.md) | How-to | Use any OpenAI-compatible server you host |
| 9 | [Data plane API (`/v1`)](reference/data-plane-api.md) | Reference | Look up the endpoints your apps call |
| 10 | [Control plane API (`/api`)](reference/control-plane-api.md) | Reference | Look up the endpoints the dashboard calls |
| 11 | [Response headers](reference/headers.md) | Reference | Read what `X-Cache`, `X-Fallback-Trail`, and the other headers mean |
| 12 | [Errors](reference/errors.md) | Reference | Look up every error code and what to do about it |
| 13 | [Limits](reference/limits.md) | Reference | Look up rate limits, size limits, and count limits |
| 14 | [Self-hosting](self-hosting.md) | How-to | Run your own gateway and set its environment variables and feature flags |
| 15 | [Sources](sources.md) | Reference | See which files in this repository these pages were written from |

## Conventions

- `https://gateway.example.com` stands for your gateway's address. Replace it with your own.
- `gwk_...` stands for a gateway key. A real key is shown once, when you create it.
- Every example request and response was checked against the handlers in `internal/api` and `internal/gateway`.
