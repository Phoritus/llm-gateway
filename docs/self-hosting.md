# Self-hosting

This page is for operators who run their own gateway. If you use a hosted gateway, you do not need it.

The gateway is one Go binary. It needs PostgreSQL and Redis. The semantic cache also needs a Redis 8 with vector sets.

## Run it locally

You need Go, Docker, GNU make, and bash. On Windows, run make from Git Bash, and install make with `winget install ezwinports.make` if it is missing.

1. Write `.env.dev` with generated secrets, and start Postgres and Redis:

	```sh
	make setup
	```

2. Start the gateway on port 8080:

	```sh
	make run
	```

3. Check that it is ready:

	```sh
	curl http://127.0.0.1:8080/readyz
	```

	You see `{"status":"ready","checks":{...}}`.

Outside production, the gateway also offers a `mock` provider for testing without spending quota. Its model names script its behavior: `mock/echo` echoes, and `slow`, `rate-limited`, `fail`, `context-too-long`, `break`, and `window-<N>` simulate failures.

Run `make` with no arguments to list every target. Each target calls a script in `scripts/`, so you can also run the scripts directly.

## Common make targets

| Target | What it does |
| --- | --- |
| `make dev` | Start the dependencies, then the gateway |
| `make run` | Run the gateway with `.env.dev` loaded. `ENV_FILE=...` picks another file. |
| `make build` | Compile to `bin/gateway` |
| `make check` | Format check, vet, build, and unit tests |
| `make test-int` | Every test, against a throwaway Postgres and Redis |
| `make compat` | Run the OpenAI Python SDK and the Continue CLI against a running gateway |
| `make live` | Call each provider whose key is in `.env.dev`, through the real adapters |
| `make loadtest` | Load-test the mock provider and fail on slow p50 or high memory |
| `make docker-build` | Build the container image |
| `make rotate-keys` | Re-encrypt every stored provider key under `MASTER_KEY` |
| `make obs-up` | Start a local Grafana stack on `127.0.0.1:3000` |

## Environment variables

The gateway reads configuration only from the environment. `.env.example` lists every variable with comments.

### Required

| Variable | Meaning |
| --- | --- |
| `MASTER_KEY` | 32 random bytes in base64. Encrypts provider keys. Generate with `openssl rand -base64 32`. The gateway refuses to start without it. |
| `SESSION_SECRET` | At least 32 characters. Generate with `openssl rand -base64 48`. |
| `DATABASE_URL`, `REDIS_URL` | Production connection strings, read when `APP_ENV=production` |
| `DATABASE_URL_LOCAL`, `REDIS_URL_LOCAL` | Development connection strings, read when `APP_ENV=development`. Neither pair falls back to the other. |
| `ALLOWED_ORIGINS` | The dashboard's exact origins, comma-separated, such as `https://app.example.com`. No wildcards. Required in production. |
| `PUBLIC_BASE_URL` | The dashboard's address, used in email links. `https` in production. |
| `SMTP_URL`, `MAIL_FROM` | Mail relay and sender. Required in production, because users must confirm their email. |

### Server

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Listening port |
| `APP_ENV` | `development` | `development` or `production` |
| `TRUSTED_PROXIES` | (empty) | Public CIDRs of proxies in front of the gateway, such as Cloudflare's. Rate limits key on the client address, so a wrong list either merges users into one bucket or lets clients choose their own. |
| `SHUTDOWN_TIMEOUT` | `25s` | Time to drain requests on shutdown |
| `COOKIE_DOMAIN` | (empty) | Set to share the session cookie across subdomains |

### Sessions and email tokens

| Variable | Default |
| --- | --- |
| `SESSION_TTL` | `336h` (14 days) |
| `SESSION_IDLE_TTL` | `24h` |
| `VERIFICATION_TTL` | `24h` |
| `RESET_TTL` | `15m` |

### `/v1` limits

| Variable | Default |
| --- | --- |
| `V1_REQUEST_TIMEOUT` | `5m` |
| `V1_KEY_RPM` | `120` |
| `V1_KEY_TPM` | `200000` |
| `V1_WORKSPACE_RPM` | `300` |
| `V1_WORKSPACE_TPM` | `500000` |
| `V1_WORKSPACE_CONCURRENCY` | `20` |

### Feature flags

| Variable | Default | Turns on |
| --- | --- | --- |
| `SEMANTIC_CACHE` | `off` | The semantic cache. Needs `VECTOR_REDIS_URL` (`VECTOR_REDIS_URL_LOCAL` in development) pointing at a Redis 8 with vector sets. Each workspace must also opt in. |
| `CONTEXT_HANDOFF` | `off` | Each route's `context_handoff` setting. When off, every route acts as if set to `off`. |

### Caching and usage

| Variable | Default | Meaning |
| --- | --- | --- |
| `CACHE_TTL` | `1h` | Exact cache lifetime. `0` turns the exact cache off. |
| `USAGE_QUEUE_SIZE` | `10000` | Usage events held in memory before the oldest is dropped |
| `USAGE_RETENTION` | `720h` | How long raw usage events are kept. Daily totals are kept. |

### Telemetry

| Variable | Meaning |
| --- | --- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Where to send metrics, traces, and logs over OTLP. Empty turns telemetry off. |
| `OTEL_EXPORTER_OTLP_HEADERS` | Authentication for the OTLP endpoint. This is a secret: set it in the host's environment, never in a committed file. |
| `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_PROTOCOL`, `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG` | Standard OpenTelemetry settings |

`make grafana` applies the dashboard and alert rules in `deploy/grafana` to `GRAFANA_URL` with `GRAFANA_TOKEN`.

## Rotate the master key

1. Put the new key in `MASTER_KEY` and the old one in `MASTER_KEY_PREVIOUS`.
2. Deploy.
3. Run `make rotate-keys`, or `rotate-keys` inside the container. It is safe to stop and run again.
4. Remove `MASTER_KEY_PREVIOUS` once the command reports that no credential still uses it.

## Deploy

`deploy/` holds the production setup: two gateway containers behind Caddy, with Cloudflare in front. `make deploy` pulls `main` on the VM and restarts the gateways one at a time, so no request is dropped. `make cloudflare-ips` refreshes the trusted proxy list.
