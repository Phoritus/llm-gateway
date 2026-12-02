# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project state

The skeleton, the control plane and the Phase 1 data plane are implemented. Read a package's `doc.go` to learn what belongs in it before
adding files.

| Package | State |
| --- | --- |
| `config`, `store` | Built: env loading, pgx pool, goose migrations, Redis. `store.Credentials` seals provider keys (AAD binds workspace, row and vendor, and a `custom` credential's `base_url`; at most 50 per workspace). Routes and their targets, with composite foreign keys holding a target's credential to the route's workspace; a route carries `free_first` and a `store.CacheMode` (`auto`, `always`, `off`), and `ResolveRoute` returns both with a `Version` taken from `updated_at`, and the workspace's `WorkspaceSettings` (the `settings` jsonb, every field defaulting at its zero value; `PromptLogging` and `PromptLogRetentionDays`, 7 when zero) read in the same query. `FreeQuotas` reads the seeded `free_quota_catalog`. `ClaimDueChecks` and `RecordCheck` hold each credential's key health (`check_due_at`, `check_result`, `checked_at`). `request_logs` holds prompt logs, keyed by their usage event's id and never in `usage_events`: `WriteRequestLogs`, `RequestLogs` (newest first, keyset paged by `(created_at, id)`), `DeleteRequestLogs`, and `PruneRequestLogs`, by each workspace's own retention read from `settings`. `model_prices` (USD per million tokens, read as pico-USD per token by `ModelPrices`, each row with `checked_on` and `source`) sits beside the free catalog; `usage_events.cost_micro_usd` (null when unpriced) rolls up into `usage_daily.cost_micro_usd` and `unpriced`; a gateway key and `WorkspaceSettings.Budget` carry a `store.Budget` (micro-USD and `block` or `warn`), the key's read by `ActiveGatewayKeyByHash` so Authenticate's cache carries it; `SetGatewayKeyBudget`, `BudgetContact` |
| `telemetry` | Built: request id, redacting access log (with `trace_id`), OpenTelemetry setup over OTLP (metrics, traces, and every slog record exported as a log beside stdout, linked to its trace; the resource names the host for Grafana's Application Observability billing: `host.id` from Azure's metadata service in production, and the hostname as `service.instance.id` and `grafana.host.id`, which `deploy/compose.yml` sets to `gateway-a`/`gateway-b`), bounded `http.route` labelling, `postgres.up`/`redis.up` gauges. `store` adds the pool gauges and `ratelimit` the `ratelimit.rejections` counter |
| `auth` | Sessions, argon2id passwords, CSRF, email verification, password reset. `GatewayKeys`: minting (`gwk_` + 32 random bytes, SHA-256 stored) and `Authenticate` through a 1s in-process cache, with `last_used_at` flushed once a minute. `/v1` authenticates with it |
| `api` | Auth endpoints, health probes, `GET/POST /api/credentials` (a `custom` credential needs an https `base_url` with no user, query or fragment, on no non-public address or `localhost`, and no other takes one), `DELETE /api/credentials/{id}` (last 4 characters only) and `POST /api/credentials/{id}/test` (its result recorded; `GET` shows each credential's `last_check`, null until one ran), `GET/POST /api/gateway-keys` and `DELETE /api/gateway-keys/{id}` (full key returned once, at creation; delete revokes), `GET/POST /api/routes` and `PUT/DELETE /api/routes/{id}` (PUT replaces the ordered target chain; `cache` is `auto`, `always` or `off`, `auto` when omitted; `context_handoff` is `off`, `reorder` or `trim`, `reorder` when omitted; a target may carry `first_byte_timeout_seconds`, 1 to 300, null for the default), `GET /api/usage?from=&to=&route=` (each day carries `cache_hits`, `cost_usd` and `unpriced_requests`, each recent event `cached`, `context_handoff` and `cost_usd`, null when unpriced, and a `budget` object: the workspace's `monthly_budget_usd`, `budget_action`, `spent_this_month_usd`, `period` and `resets_at`), `GET/PUT /api/workspace/settings` (`cache_enabled`, true by default, and `semantic_cache_enabled` and `prompt_logging_enabled`, false by default, and `prompt_log_retention_days`, 1 to 30, 7 when omitted or 0, and `monthly_budget_usd`, null for none and 0 a real budget, with `budget_action`, `block` when omitted; PUT replaces the whole document), the same two budget fields on `POST /api/gateway-keys` and on each key `GET` lists, with its `spent_this_month_usd`, and `PUT /api/gateway-keys/{id}/budget` replacing them, `GET /api/logs?route=&from=&to=&cursor=&limit=` (RFC 3339 `from`, exclusive `to`, an opaque `next_cursor`, `limit` 20 by default and at most 50, encoded without HTML escaping; every page carries a `logging` object saying whether logging is on, its retention, and that turning it off keeps stored logs until retention) and `DELETE /api/logs` (204, every log of the workspace now, though a request that ended in the last few seconds may still log after it) |
| `ratelimit` | Redis token bucket (`AllowN`, the auth endpoints, failing closed) and `Take`/`Settle`, several buckets spent all or nothing in one Lua call. `Peek` reads the levels of several buckets without spending, creating or refreshing any. `Local` is the same in process; `FailOpen` falls back to it when Redis errors and skips Redis for 5s after |
| `provider`, `provider/mock` | `Vendor`, the fixed set of upstreams a credential can name, including `mock`, which production refuses. The one-method `Provider` interface (`ChatStream` → pull `Stream`), the OpenAI wire types, typed errors, and an `Assembler` that builds a non-streaming response from chunks. The mock is scripted by model name: `mock/echo`, `slow`, `rate-limited`, `fail`, `context-too-long`, `break`, and `window-<N>`, which refuses a prompt over N tokens stating both numbers the way OpenAI does. `ContextTooLong` reads the window and request size out of each vendor's wording into `Error.Window` and `Requested`. `Embedder` is the separate embeddings interface, served by `provider/openai` and by the mock (a bag-of-words vector, so shared words score high) |
| `gateway` | `GET /v1/models` (the workspace's route aliases in OpenAI's list shape, never the upstream models; authenticated and limited as chat, one request and no tokens) and `POST /v1/chat/completions`, streaming and not. Authenticates the bearer gateway key (and the owner's email verification), limits the request (failed authentications per IP, in-flight requests per workspace, requests and estimated tokens per minute per key and per workspace, reconciled against reported usage), resolves `model` to the workspace's route, answers a cacheable request from the exact cache when it holds the answer (`X-Cache: HIT`, zero attempts, the token reservation refunded, no free quota spent; `MISS` on a cacheable request that missed, no header otherwise), puts a free-first route's targets with free quota left first, and fails over across the targets through `router`, setting `X-Fallback-Attempts` and `X-Fallback-Trail`. A miss whose stream ran to its end is stored, detached. Records one usage event per request that resolved a route, and the `gateway.*` and `router.*` request metrics, labelled by vendor and outcome only (a hit's vendor label is `cache`), plus `gateway.cache` by `result`. With `CONTEXT_HANDOFF` on it routes by each route's `context_handoff`, sets `X-Context-Handoff` (`reordered`, `trimmed; omitted=N; cleared_tool_results=M`, or `unfittable`), marks a fitted target `+trimmed` on the trail, records the action on the usage event and in `gateway.context_handoff` by action, and never caches an answer to a trimmed request. With `Deps.Budget` set, a cache miss is checked against the workspace's and the key's budgets right before routing (never when neither has one): a spent blocking one narrows the route to its free-tier targets, so a budget of 0 means free tiers only, and with none answers 429 `insufficient_quota`/`budget_exceeded` with no `Retry-After` and no upstream call; a hit is still served; a request a budget covers gets `X-Budget-Remaining-USD` and `X-Budget-Cost-Basis` (`listed`, `free`, `unpriced`, `cached`), and `finish` puts the cost on the usage event and adds it to the ledger, detached. When the route's workspace set `PromptLogging`, `finish` hands `Deps.PromptLog` the body as received and what the client was sent (the assembled answer, streaming or not and whole or as far as it got, or the error body), each through `promptlog.Prepare`, under the usage event's id, which `finish` now mints. Mounted in production with the OpenAI-compatible and Anthropic adapters; the mock is registered outside production only |
| `crypto` | AES-256-GCM `Keyring`: `Seal`/`Open` with caller-supplied AAD, a key id derived from each key, older keys accepted for rotation. Used by `store.Credentials`, keyed by `config.MasterKey` | `make rotate-keys` (the binary's `rotate-keys` subcommand) re-seals every credential under `MASTER_KEY`, opening old ones with `MASTER_KEY_PREVIOUS`, a row per transaction, safe to rerun, and reports how many each key still seals. On the VM: new key in `MASTER_KEY`, old in `MASTER_KEY_PREVIOUS`, `make deploy`, then `docker compose run --rm gateway-a rotate-keys`; drop the old key once it seals none |
| `provider/openai`, `provider/sse` | One adapter per OpenAI-compatible vendor (OpenAI, Groq, Cerebras, OpenRouter, Mistral, Gemini), base URLs fixed in `openai.Endpoints`, plus `openai.NewCustom` for the `custom` vendor, whose base URL is each credential's and whose every call goes through `egress`. Since a user may now choose the upstream, `sse` caps one event at `MaxEvent` (4 MiB) and the gateway fails an answer past `provider.MaxAnswerBytes` (8 MiB), and an adapter's error detail leaves out the URL; status and error-body classification into the typed errors, Google's array-wrapped error shape included; `CheckKey` for the credential test. `sse` is the shared event-stream reader |
| `provider/anthropic` | Translates OpenAI chat to the Messages API (`anthropic-version: 2026-10-21`) and its event stream back to OpenAI chunks. System and developer messages go to top-level `system`, tool messages become `tool_result` blocks, same-role turns merge; `temperature` and `top_p` are dropped. A request with no Anthropic equivalent (`n` > 1, `json_object`, an unknown content part) is refused locally as `ErrInvalidRequest` |
| `router` | `Run` tries a route's targets in order, up to `MaxHops` and a 45s budget (the first retry always allowed, and a target's first-byte wait above the default adds the difference), failing over only before the first chunk. Each target gets `FirstByteTimeout(t)`, 30s unless the route sets its own, enforced by the gateway's `attempt`, not the adapters. The spec's skip table is `rules.go`: skips, a per-vendor breaker (per credential for `custom`, so one workspace's broken server opens no one else's) and a per-credential-and-model bench live in Redis with TTLs, read in one MGET with a 1s in-process copy, falling back to in-process state when Redis errors. Exhaustion reduces to one `*provider.Error`: rate limited if any target was, else the failure every attempt shared (a context error carrying the largest window stated), else upstream. Context handoff, by the route's `context_handoff`: `reorder` and `trim` try the targets whose known window fits first; `trim` also sends a target with a known window the conversation fitted to it, and calls a target once more when its context error makes the fitted request smaller. A target whose window cannot hold even the pinned messages is still sent the request as it came, since the window may be the catalogue's guess. The ratio of upstream to estimated tokens an error shows is kept per vendor, for that request only. Windows stated in errors live in `ctxwin:{credential}:{model}` for 7 days, read in the same MGET as the skips; the catalogue is the fallback. `Result.Handoff` says what was done |
| `batch` | The generic bounded queue under `usage` and `promptlog`: `Record` never blocks (a full queue drops its oldest item), `Run` writes batches, a batch that fails twice is written one item at a time, `Close` flushes inside its deadline, and drops are counted by `reason` (`overflow`, `write_failed`, `shutdown`) on a counter each queue names |
| `promptlog` | Opt-in prompt logging's write side. `Prepare` makes a body valid UTF-8, cuts it to 32 KiB on a UTF-8 boundary (back to the last space, quote or comma within 512 bytes, so a secret the cut split leaves no stub) and then redacts secrets with a named table of hand-written scanners, about 0.15 ms per 32 KiB: bearer tokens, prefixed keys (`sk-`, `gwk_`, `AIza`, `AKIA`, `ghp_`/`gho_`/`ghs_`/`ghu_`/`ghr_`, `glpat-`, `xoxb-`, `ya29.`, `nvapi-` and others), JWTs, PEM private key blocks, URL credentials, and the value of any field or variable whose name holds a secret word (`aws_secret_access_key`, `token`, `private_key`, `Authorization: Basic`), in JSON, escaped JSON and quoted or bare `name=value` text. The gateway prepares a log on its own goroutine after the handler returns, so a client has its whole response first, and cuts the answer's text to 32 KiB before encoding it. `Recorder` is a `batch` queue of 256 logs (16 MiB over two 32 KiB sides), 50 a write, counted on `prompt_log.entries.dropped`. `RunRetention` prunes hourly by each workspace's retention; turning logging off deletes nothing |
| `usage` | The write side of usage: `Recorder.Record` never blocks (a full queue drops its oldest event and counts it), `Run` writes batches through `store.WriteBatch`, one statement that inserts `usage_events` and adds the rows it actually inserted to the `usage_daily` rollup. Each event carries a UUID minted at `Record`, so a retried batch counts once. A batch that fails twice is written one event at a time, so one unstorable event costs only itself. `Close` flushes on shutdown, inside `SHUTDOWN_TIMEOUT`. Drops are counted by reason: `overflow`, `write_failed`, `shutdown`. `RunRetention` prunes raw events past `USAGE_RETENTION`; the rollup is kept. `GET /api/usage` is the read side, from the rollup plus the 50 latest events |
| `cache` | The exact cache. `Key` is `cache:{workspace}:{sha256}` over the route id, its `Version` and the request with `model`, `stream`, `stream_options` and `user` dropped and the rest re-encoded. `RequestCacheable` (the route's mode, unless the workspace turned caching off; never a request with tools, functions, or a tool message) and `ResponseCacheable` (every choice finished, no tool calls) are the only two places that decide, except that the gateway never stores an answer to a request context handoff trimmed: only it knows, after routing, that the request sent was not the one keyed. `Replay` turns a stored answer back into a `provider.Stream`. `Exact` is the Redis store: `CACHE_TTL`, at most 256 KiB an entry, a 250ms lookup. `Families` names each embedding family (`gemini-embedding-2` and `bge-m3` at 1024, `mock`) and the model each vendor serves it under; `Embeddings.Embed` tries a workspace's credentials in order inside one family under one deadline, sends `dimensions` only to a Matryoshka family, and returns a unit vector, any error being a miss. `Semantic` is the semantic cache's store, in the Redis 8 named by `VECTOR_REDIS_URL`: per workspace and family a Q8 vector set, an age sorted set and an answer hash, written in one Lua script, 1000 entries oldest-first, 7 days idle expiry. `Lookup` is a `VSIM` filtered on `ContextHash` (the exact key's hash without the last message), `Family.Threshold` (cosine, 0.95) converted to `EPSILON`. `Embeddings.Plan` picks the family and targets (`gemini-embedding-2`, `bge-m3`, then `mock`, only among adapters registered). The gateway tries it after an exact miss, when `SEMANTIC_CACHE` is on and the workspace set `semantic_cache_enabled`; a hit is `X-Cache: HIT` counted as `semantic_hit`, and a miss stores its vector with the answer, detached |
| `handoff` | Context handoff's pure half. `Fit` keeps every system and developer message, the tools and the final unit, clears old tool results (keeping the newest 3), then drops whole middle units in quarter steps behind one marker message, never parting a tool result from its call. `Budget` turns a window into estimated tokens (answer reserved, 90%, 1.25 upstream tokens per estimated one until an error says). `Window` reads `windows.json`, built by `make windows` from OpenRouter's and LiteLLM's published data |
| `egress` | The SSRF guard for calling a URL a user chose (custom endpoints, ticket 09). `Check` refuses every non-public IANA special-purpose range, IPv4-mapped forms judged as IPv4 and NAT64, 6to4 and Teredo refused outright. `Transport` runs it in the dialer's `Control` on each resolved address, so DNS rebinding cannot pass, with no proxy from the environment; `Client` calls only https and never follows a redirect |
| `keycheck` | The key health check. `Checker.Run`, in every instance, claims up to 5 due credentials a minute, each due once a day, with `SKIP LOCKED` so instances never check one key twice, and records what the adapter's `CheckKey` says (`ok`, `key_rejected`, `quota_exhausted`, `rate_limited`, `provider_timeout`, `provider_error`, `provider_unavailable`). `Check` and `Result` also serve the manual credential test. It never calls `router`, so skip and breaker state stay driven by real traffic |
| `quota` | Free-first routing. `Catalog` holds `free_quota_catalog` in memory, keyed by vendor and model, reloaded every 10 minutes; a failed load keeps the previous one. `Tracker.Spend` counts an answer against its credential-and-model buckets, or its credential's alone when the row is `per_account` (OpenRouter's `:free` models share one daily allowance) (`free:rpm`, `free:rpd`, `free:tpm`, `free:tpd`; daily ones live 25h) and `Tracker.Prioritize` moves the targets with a catalog entry and room left to the front, keeping the route's order within each group. Exhausted free targets are demoted, never dropped |
| `budget` | Monthly budgets in money, per workspace and per gateway key. `Prices` holds `model_prices` in memory, reloaded every 10 minutes like the free catalog. `Pricer.Charge` prices an answer as int64 micro-USD, rounded up, with a `Basis`: `free` when the free-quota catalog lists the model, `listed` from a price row, `unpriced` (costs 0, so custom endpoints and new models keep working) otherwise; the gateway marks a hit `cached`. `Ledger` counts spend per UTC calendar month in Redis (`spend:{scope}:{id}:{period}`, kept a week past the month), reads several in one MGET failing open, and mails the workspace owner once per budget at 80% and 100% per month (`budgetmail:` SET NX, cleared when the mail fails). Money is not reserved: overshoot is bounded by the requests in flight. A spent blocking budget still allows `free` targets; `unpriced` ones do not count as free |

Build-order steps 1 to 7 are done, which is the whole Phase 1 build order. **The work left is
an ordered ticket list in `features-specs/roadmap/map.md`, and Phase 2's in
`features-specs/phase-2/map.md`** -- read both at the start of a session and
take the next unblocked ticket, finishing the first map's before Phase 2's. The step 2 design is in
`features-specs/mock-provider-v1/design.md`, and the free-first and exact cache
design in `features-specs/free-first-and-cache/design.md`.

The design is already settled and written down. `Backend Architecture BYOK LLM Gateway (Go).md` at the repo root is the authoritative spec — read it before any non-trivial change. It also exists as a live Claude Docs document at https://claude.ai/artifact/KiGTMPuYo84W15uVSzNM1j, which is read through the Claude Docs connector rather than WebFetch. The two can drift; prefer the local file for code decisions.

## Commands

**Every command needed to work on this repo is a `make` target.** Run `make`
with no arguments to list them. When a new step becomes part of starting,
running, testing or releasing the service, add it as a target in `Makefile`
and document it here — a command that only lives in someone's shell history
does not count as a command this project has.

Each target is a one-line delegation to a script in `scripts/`, so the same
work runs without GNU make (`scripts/deps.sh up`, `scripts/run.sh`, …). Put
the logic in the script, not in the Makefile recipe.

From a fresh checkout:

```sh
make setup      # write .env.dev with generated secrets, start Postgres and Redis
make run        # run the service with .env.dev loaded
```

Day to day:

| Command | What it does |
| --- | --- |
| `make` | List every target |
| `make dev` | Start the dependencies, then the service |
| `make run` | Run the service with `.env.dev` loaded (creates it if missing); `ENV_FILE=…` picks another file |
| `make build` | Compile to `bin/gateway` |
| `make rotate-keys` | Re-seal every provider credential under `MASTER_KEY`, the old ones opened with `MASTER_KEY_PREVIOUS`; safe to stop and rerun |
| `make windows` | Rebuild `internal/handoff/windows.json`, the context window catalogue, from OpenRouter's and LiteLLM's published data. Commit the result |
| `make deps-up` / `deps-down` | Start or stop Postgres and Redis, waiting for health |
| `make deps-reset` | Stop them and drop the volumes |
| `make psql` / `make redis-cli` | A shell on either dependency |
| `make grafana` | Apply `deploy/grafana` (the LLM Gateway dashboard and its 7 alert rules) to `GRAFANA_URL` with `GRAFANA_TOKEN`, or to the local Grafana. Idempotent; edit the JSON and run it again. The alerts' Prometheus is found by uid (`grafanacloud-prom`, `prometheus`) or named by `GRAFANA_PROM_UID` |
| `make obs-up` / `obs-down` / `obs-status` | Start, stop or show the local Grafana stack (`grafana/otel-lgtm`, Grafana on `127.0.0.1:3000`, admin/admin). Opt-in: `deps-up` never starts it, and `deps-down` does not stop it |
| `make check` | `fmt-check`, `vet`, `build`, unit tests — must pass before a commit |
| `make test` | Unit tests; the ones needing a database skip |
| `make test-int` | Every test, starting a throwaway Postgres and Redis first |
| `make test-race` | The same under the race detector (needs cgo and a C compiler) |
| `make compat` | With `make run` going: the OpenAI Python SDK and the Continue CLI against the mock (needs `uv` and `npx`; each run adds a throwaway account to the dev database) |
| `make live` | With `make run` going: each vendor whose key is in `.env.dev` (`GROQ_API_KEY`, `GEMINI_API_KEY`, `CEREBRAS_API_KEY`, `OPENROUTER_API_KEY`, `OPENAI_API_KEY`, `MISTRAL_API_KEY`, `ANTHROPIC_API_KEY`) through the real adapter, then failover, the cache and usage. Spends a few free-tier requests; `LIVE_VENDORS=groq,gemini` and `LIVE_MODEL_<VENDOR>=�` narrow it |
| `make loadtest` | Start a gateway on `LOAD_PORT` (18081) with the `/v1` limits raised, load `mock/echo` with vegeta at `LOAD_RATE` (100/s) for `LOAD_DURATION` (30s), streaming and not, and fail unless p50 is under 10ms and peak memory under 256 MB. Needs `deps-up` and `uv`, not `make run` |
| `make env-secrets` | Fill in a missing or placeholder `MASTER_KEY`/`SESSION_SECRET` |
| `make docker-build` | Build the container image |
| `make ssh` / `make deploy` / `make vm-logs` | Open a shell on the deployed VM, pull `main` there and run `deploy/roll.sh`, or follow both gateways' logs. `roll.sh` restarts the two gateways one at a time behind Caddy: on SIGTERM a gateway answers `/healthz` with 503 for 3s, so Caddy's 1s health check takes it out of rotation before it stops accepting, then it drains inside `SHUTDOWN_TIMEOUT`. Caddy is reloaded, never recreated by it. Rehearsed locally under load: no request dropped. Reads `VM_HOST`, `VM_USER` and `VM_KEY` from `.env.dev` |
| `make cloudflare-ips` | Rewrite `deploy/trusted-proxies.env` from Cloudflare's published ranges. Commit it, then `make deploy` |

`make` needs bash on `PATH`; on Windows run it from Git Bash. If `make` itself
is missing: `winget install ezwinports.make`.

### Things that catch people out

**The `http.route` label must never be a raw URL path.** `telemetry.Route`
reports a registered pattern (`/healthz`, `/api/me`, chi's `/api/auth/*`) or
the fixed `unmatched`, and `api.routeTelemetry` feeds it chi's pattern, because
`otelhttp` cannot see a sub-router's match. A path with an id in it would mint
a new metric series per id, and Grafana Cloud's free tier accepts about 10k
active series before it drops data. The same goes for any label you add to a
metric: use a value from a fixed set (`ratelimit.rejections` is labelled by
`scope`, a literal at every call site, and never by the id). Telemetry is off
when `OTEL_EXPORTER_OTLP_ENDPOINT` is empty; production logs a warning.

**The first byte to the client is the point of no return, and it is the first
*chunk*, not the provider call.** The `/v1` handler reads the upstream's first
chunk before writing any header, so a provider that accepts the request and
fails on its first read is still answered with a status (and can fail over
once routing lands). After that, failure is a final `data: {"error":…}` event.
A provider must make `Next` return promptly when its context ends: that is what
stops an abandoned generation, and `TestClientDisconnectStopsTheUpstream` holds
it to that.

**A request deadline has to reach the socket, not just the context.** A
handler blocked reading a body the client is dripping, or writing to a client
that stopped reading, never looks at its context. `/v1` sets read and write
deadlines through `http.ResponseController`, which works only because every
wrapper in the chain (`otelhttp`'s httpsnoop, `telemetry`'s `statusRecorder`)
implements `Unwrap`. A new response-writer wrapper must too, or the deadline
silently stops applying; `TestDeadlineCoversASlowBody` and
`TestDeadlineReleasesAClientThatStopsReading` run the production chain to catch
that.

**`OTEL_EXPORTER_OTLP_HEADERS` is a secret.** For Grafana Cloud it holds the
access token. `config` deliberately does not read it, the OTLP exporters read
it from the environment themselves, and nothing may log it. Set it in the
deployment's own settings, not in a file that is committed or shared, and never
in `.env.prod` on the user's behalf.

**A placeholder `MASTER_KEY` stops the service from starting.** The config
loader requires 32 bytes of base64 and refuses to run without it, by design.
`make env-secrets` generates only that and `SESSION_SECRET`, leaving every
other line of an existing `.env.dev` byte for byte — which matters when it
holds real provider URLs and tokens.

**The free quota counts are this gateway's, not the upstream's.** A key used
from anywhere else, or a catalog row that has gone stale, makes them wrong, so
`quota` only ever reorders: a free target that looks exhausted is tried after
the others, and a free target that is really exhausted answers 429 and the
router's skip rules take it from there. The catalog's seed rows were checked
with free keys on 2026-11-15 (Groq, Gemini, OpenRouter) and hold only what a
vendor reports, so most limits are null. Vendors rename and retire free models
often: every model the first seed named was gone within weeks. Correcting a row
is an `UPDATE free_quota_catalog`, picked up within 10 minutes.

**A cache hit is recorded under the vendor that produced the stored answer,
but measured under `cache`.** The usage event keeps the real vendor and model
with `cached = true` and zero tokens, so history shows where the answer came
from; the metrics use the vendor label `cache`, so a hit's near-zero time to
first token does not pull a real vendor's histogram down. The cache key
includes the route's `updated_at`, so any PUT on a route, even one that
changes nothing, stops its stored answers being served.

**Rate limits are keyed on the client address, so `TRUSTED_PROXIES` is a
security setting.** `X-Forwarded-For` is believed only when the request's TCP
peer is a trusted proxy: the private ranges always are (no internet client can
reach you from one), loopback deliberately is not, and public proxy ranges —
Cloudflare's, here — come from `TRUSTED_PROXIES`. The two ways to get it wrong
look completely different: a missing range means everyone behind one CDN edge
node shares a bucket and legitimate users get 429s, while a range listed that
is not really a proxy lets anyone inside it choose its own bucket and the limit
stops existing. IPv6 is bucketed per `/64`, not per address, because a single
client is routinely handed the whole prefix. On the VM, Caddy sits between
Cloudflare and the gateway and drops `X-Forwarded-For` from any peer outside
its own `trusted_proxies`, so both read the one list in
`deploy/trusted-proxies.env`, which overrides `TRUSTED_PROXIES` in `.env.prod`.

**`internal/config` is the only place a duration or an origin policy is
decided.** `config.Load` validates every lifetime the service runs on
(`SESSION_TTL`, `SESSION_IDLE_TTL`, `VERIFICATION_TTL`, `RESET_TTL`) and
`auth.Config` defaults none of them, so a zero passed in is a zero at runtime
rather than a quietly substituted default. A second layer of defaults inside
`internal/auth` used to shadow this: dead in production, and the owner of two
values `config` had no field for, which made them documented policy that
nothing could configure. Allowed origins are normalized once, into the
`config.Origins` type, because two readers -- the CORS headers and
`auth.RequireSameOrigin` -- compare against the same list and had drifted.
`ALLOWED_ORIGINS` is required in production: an empty list makes the
same-origin guard refuse every state-changing request a browser sends, so the
control plane answers 403 to its own dashboard.

**Password rules are enforced by `auth.HashPassword`, not by callers.**
Hashing is the only door to a stored password, so signup, reset and change all
pass through it and a path that forgets to validate cannot exist. Handlers
translate the refusal with `auth.IsPasswordRejected` instead of pre-checking;
when they pre-checked, the handler and the service each decided the ordering
and which failure a client saw depended on which layer ran first.

**Development and production read different variable names for their
dependencies.** `APP_ENV=development` reads `DATABASE_URL_LOCAL` and
`REDIS_URL_LOCAL`; `APP_ENV=production` reads `DATABASE_URL` and `REDIS_URL`.
Neither name falls back to the other, so a local and a deployed URL can sit in
the same env file without either one shadowing the other. With one name for both
they competed for the same line, the later one won in silence, and a service
started for local work migrated and wrote to the production database with
nothing in its output to say which it had opened. `load_env` now also refuses
to start when any key appears twice.

**The integration tests' Postgres port can be unbindable with nothing
listening on it.** `TEST_PG_PORT` defaults to 55432, which falls inside a
Hyper-V excluded range on some Windows machines (`netsh int ipv4 show
excludedportrange protocol=tcp`). Nothing is listening, so the script's
free-port check cannot see it and docker's refusal to publish is the only
signal. `scripts/test.sh` now names `TEST_PG_PORT` in that refusal, cleans up
the half-created container, and recreates the container when its published
port no longer matches: `TEST_PG_PORT=55032 make test-int`.

**A Postgres installed on the host shadows the compose container.** Docker's
published port loses that race silently, so connections reach the other server
and fail *authentication* rather than failing to connect. `POSTGRES_PORT` and
`REDIS_PORT` in `.env.dev` set what compose publishes, and `make env` picks free
ports when the defaults are taken. The integration tests sidestep it entirely
by running their own Postgres on `55432`.

### Tests

`make test-int` sets `DATABASE_TEST_URL` and `REDIS_TEST_URL` and manages the
containers. The database-backed tests skip unless both are set, and they
truncate every table, so they must never point at a database anyone cares
about. To run them by hand:

```sh
DATABASE_TEST_URL=postgres://gateway:gateway@127.0.0.1:55432/llm_gateway_test?sslmode=disable \
REDIS_TEST_URL=redis://127.0.0.1:6379/1 \
go test -count=1 ./...
```

They cover the token bucket's Lua script (`internal/ratelimit`), the store's
transaction boundaries and single-use tokens (`internal/store`), and the whole
control plane, including cross-tenant isolation (`internal/api`).

**`internal/store`'s tests create a database of their own**, named after
`DATABASE_TEST_URL`'s with a `_store` suffix, so the test user needs
`CREATE DATABASE` rights. The compose and throwaway containers give it. They
need their own database for the same reason no test may `FLUSHDB`: `internal/api`
truncates every table in the database it is handed, `go test ./...` runs the
packages in parallel, and a truncate there would otherwise land in the middle of
a test here. A single
test: `go test ./internal/auth -run TestVerifyCSRF -v`.

**No test may `FLUSHDB`.** `REDIS_TEST_URL` names one logical database and
`go test ./...` runs the packages in parallel, so a flush in one package lands
in the middle of another's. It did: it refilled a token bucket mid-drain and
`internal/ratelimit` reported one request allowed past its burst, intermittently
and in a package the flushing fixture never touched. Clean up by deleting your
own keys — `internal/api` drops `rl:*`, and the bucket tests key themselves
under `rltest:<test name>`.

## Module path

The module is the bare path `llm-gateway`, so internal imports read `llm-gateway/internal/router`. Publishing this later means changing `go.mod` and every import.

## Architecture

One Go binary serves two planes that share the key, encryption and storage code:

- **Data plane** (`/v1`, `internal/gateway`) — apps authenticate with a gateway key. OpenAI-compatible, streaming, latency-critical.
- **Control plane** (`/api`, `internal/api`) — the dashboard authenticates with a session cookie, rate limited on its own.

Splitting these into separate services later must not require interface changes.

### The request pipeline

`POST /v1/chat/completions` runs seven ordered steps spanning most of `internal/`. Reordering or skipping one is an architectural change, not a refactor:

1. **Authenticate** — SHA-256 the bearer key, look it up in an in-memory cache backed by Postgres, resolve to a workspace
2. **Parse and validate** — decode OpenAI format, enforce size limits
3. **Rate limit** — Redis token bucket per gateway key and per workspace; reserve estimated tokens now. Then resolve `model` to a workspace-owned route alias: after the limit, because the lookup is a Postgres query the limit protects
4. **Cache lookup** — exact-match hash in Phase 1; a hit returns immediately and skips the provider
5. **Route and call** — `internal/router` orders targets, then applies skip rules and the circuit breaker
6. **Stream back** — copy provider chunks through, flushing each one
7. **Finish** — reconcile the reservation, store the response if cacheable, push a usage event to a buffered channel

### Invariants that cut across packages

- **Failover is legal only before the first byte reaches the client.** After that, an upstream failure must end the stream with an error event. This makes step 6 a point of no return.
- **Every tenant row and query carries `workspace_id`**, enforced in one data-access layer, and handlers take it from the session — never from the request body.
- **Shared mutable state lives in Redis with a TTL** (buckets, skip flags, breaker state) so all instances agree and expiry is automatic. In-process copies are fine but must stay around a second.
- **`/v1` rate limiting fails open, the control plane fails closed.** When Redis errors, `/v1` limits through an in-process bucket rather than refusing, since its limits guard the workspace's own provider budget; the auth endpoints refuse, since theirs guard passwords.
- **Rate limiting reserves then reconciles** — estimate before the call, then add or refund against the provider's reported usage. There is no exact Go tokenizer, so an estimate only has to be good enough to reserve against.
- **Usage logging never delays a response.** Events go to a buffered channel; a background worker batches them into Postgres.
- **Errors use the OpenAI error shape** so SDKs and IDE clients need no special handling. Upstream trouble is never a 500 — exhaustion returns 429 with `Retry-After` if any failure was a limit, 400 `context_length_exceeded` if all were context-length errors (OpenAI's wording, with the largest window a target stated, so clients can shorten their own history), otherwise 502.
- **Never cache** tool-call requests, error responses, or workspaces that turned caching off.
- **The request context carries a deadline and is cancelled on client disconnect**, which stops the upstream call so abandoned generations aren't paid for.

### Providers

`internal/provider` defines one interface; the core speaks a single internal shape (OpenAI chat format) and each adapter translates to and from it. Adapters return typed errors (`ErrAuth`, `ErrQuota`, `ErrRateLimited`, `ErrContextTooLong`, `ErrUpstream`, `ErrTimeout`) so the router picks a skip rule without parsing messages.

Most free providers already speak OpenAI format, so `provider/openai` with a configurable base URL covers Groq, Cerebras, OpenRouter, Mistral and Gemini (through Google's OpenAI-compatible endpoint); Anthropic needs its own adapter.

`provider/mock` is load-bearing, not a placeholder. It must be able to return slow, rate-limited, failing and mid-stream-broken responses so fallback behavior is testable without spending provider quota.

## Configuration

Environment variables only — see `.env.example`. The service must refuse to start when `MASTER_KEY` is absent. `SEMANTIC_CACHE` and `CONTEXT_HANDOFF` gate Phase 2 features and default off. `VECTOR_REDIS_URL` (`VECTOR_REDIS_URL_LOCAL` in development) names the Redis 8 with vector sets that the semantic cache needs, and is required only when `SEMANTIC_CACHE` is on: Upstash has no vector sets, so `REDIS_URL` cannot stand in. A down vector Redis is logged at startup and every lookup misses; `/readyz` does not depend on it. `CACHE_TTL` (default 1h) is how long the exact cache keeps an answer, and 0 turns it off. `.env.dev` holds the local secrets and is gitignored. The scripts read it for local work (`ENV_FILE=<file>` picks another) and refuse `ENV_FILE=.env.prod` by name, so no `make` target can open the production file.

## Phasing

Production runs on one Azure VM (two gateways, Caddy and a Redis for vectors, `deploy/`, at most 832 MiB, so a 2 GiB VM since the image builds there) behind Cloudflare, with Azure's managed Postgres (replacing Neon), Upstash Redis and Grafana Cloud. The spec's Render host and self-hosted Prometheus were dropped by the owner on 2026-11-23. Phase 2 adds the semantic cache, context handoff, Grafana Cloud dashboards and alerts, and custom endpoints behind an SSRF guard. Keep Phase 2 work out of Phase 1 paths except behind the flags above.

Build order from the spec: skeleton (config, connections, migrations, health endpoints, request id, logging) → mock provider streaming through `/v1`, the first thing to demo → gateway keys, encrypted credentials, routes, control plane → real adapters → rate limiting, then routing with fallback → usage events and metrics (**Gate A: free launch**) → free-first routing and exact cache → Phase 2 (**Gate B: go live**).

## Already decided — don't re-litigate

The spec's open-decisions table resolves these: semantic cache and context handoff are Phase 2; default max fallback hops is 3, configurable per route; email-and-password sign-in first; `chi` for routing; an Anthropic-native endpoint comes later.

**There are no roles, and `workspace_members` has no role column.** Phase 1
gives a workspace exactly one member — the person who signed up, recorded
again as `workspaces.owner_id` — so a role would have stored a value derived
from `owner_id` and gated nothing but the member-administration endpoints,
which the spec itself places in Phase 2. Membership *is* the authorisation
model: a session carries the workspace it was created against, and
`IdentityByTokenHash` joins `workspace_members`, so a request from a
non-member resolves to no identity. Do not add a role "for later". Add it when
invites land, which is when a workspace can first hold someone who should not
be able to read or rotate its provider credentials or mint gateway keys — the
one boundary in this product that a role genuinely earns.

**Email verification is required to use the service, and mail is therefore
load-bearing.** `auth.RequireVerifiedEmail` gates the `/api` route group that
feature routes mount inside, so a route added there inherits the gate the same
way it inherits the per-user rate limit. Four endpoints are deliberately
exempt — `/me`, `/auth/logout`, `/auth/logout-all` and
`/auth/change-password` — because someone who cannot yet use the service must
still be able to see why, sign out everywhere and secure the account. Login
still succeeds and still issues a session for an unverified account: the
dashboard needs one to show the "confirm your address" state and to call
resend-verification. Because an unconfirmed address now blocks the whole
product, `SMTP_URL` is required in production, along with `MAIL_FROM` and an
https `PUBLIC_BASE_URL` — without a relay the only mailer writes the reset
link to the log, and without a correct base URL it mails links pointing at the
recipient's own machine.

Library choices are provisional (`pgx`, `go-redis`, the OpenTelemetry Go SDK, `golang-migrate` or `goose`, `golang.org/x/crypto`) — prefer the standard library wherever it is enough.

## Agent skills

### Issue tracker

Issues and specs are local markdown under `features-specs/<feature>/`; this repo has no git remote. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical labels, unchanged, applied as the `Status:` line in an issue file. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the root, neither created yet. See `docs/agents/domain.md`.
