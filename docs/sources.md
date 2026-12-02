# Sources

These pages were written from the files below. When one of them changes, update the page listed beside it.

## Markdown files in this repository

`CLAUDE.md` and `.env.example` were read directly. The design files after them hold the reasoning behind each feature. Read them when a page needs more depth than the code shows.

| File | Used for |
| --- | --- |
| `CLAUDE.md` | Package states, invariants, make targets, and operator pitfalls. Feeds every page. |
| `Backend Architecture BYOK LLM Gateway (Go).md` | The authoritative design: the request pipeline, the two planes, and failover rules. Background for [How the gateway works](concepts.md). |
| `features-specs/free-first-and-cache/design.md` | Free-first routing and the exact cache. Feeds [Control caching](guides/caching.md) and [Set up failover and free-first routing](guides/routes-and-failover.md). |
| `features-specs/semantic-cache/design.md` | The semantic cache. Feeds [Control caching](guides/caching.md). |
| `features-specs/phase-2/map.md` and `features-specs/phase-2/context-handoff/` | Context handoff and custom endpoints. Feeds the route and custom-endpoint guides. |
| `features-specs/roadmap/map.md` | What is built and what is planned, so the docs describe only built features. |
| `features-specs/mock-provider-v1/design.md` | The mock provider. Feeds [Self-hosting](self-hosting.md). |
| `.env.example` | Every environment variable and its default. Feeds [Self-hosting](self-hosting.md). |

## Code the reference pages mirror

The reference pages describe behavior, so they were checked against the handlers rather than the specs.

| Code | Page |
| --- | --- |
| `internal/api/routes.go`, `auth.go`, `credentials.go`, `gateway_keys.go`, `gateway_routes.go`, `usage.go`, `logs.go`, `workspace_settings.go`, `budgets.go`, `health.go` | [Control plane API](reference/control-plane-api.md) |
| `internal/gateway/routes.go`, `chat.go`, `models.go`, `auth.go` | [Data plane API](reference/data-plane-api.md) |
| `internal/gateway/errors.go`, `internal/api/errors.go` | [Errors](reference/errors.md) |
| `internal/gateway/chat.go`, `cache.go`, `budget.go`, `internal/router/rules.go` | [Response headers](reference/headers.md) |
| `internal/config/config.go`, `internal/gateway/limit.go`, `internal/api/auth.go` | [Limits](reference/limits.md) |
| `internal/provider/provider.go`, `internal/provider/vendor.go` | Request fields and provider names |
| `internal/cache/exact.go` | Cache rules |
| `internal/promptlog/redact.go` | Prompt log redaction |

## Writing standard

The pages follow the `technical-writing` skill from pstack: one Diátaxis mode per page (tutorial, how-to, reference, or explanation), Google developer style sentences, and Simplified Technical English rules for procedures.

## Gaps to watch

- Model names in examples, such as `llama-3.3-70b-versatile` and `gemini-2.5-flash`, are the providers' own and change often. Check them before publishing.
- `https://gateway.example.com` is a placeholder. Replace it with the real address in the frontend.
- The dashboard's button labels (**Sign up**, **Add credential**, **Create key**) are written as the dashboard is expected to label them. Match them to the real UI.
