# Limits

Defaults below are the gateway's. An operator can change the `/v1` rate limits with the environment variables named in the table.

## Data plane

| Limit | Default | Variable |
| --- | --- | --- |
| Requests per minute, per gateway key | 120 | `V1_KEY_RPM` |
| Estimated tokens per minute, per gateway key | 200,000 | `V1_KEY_TPM` |
| Requests per minute, per workspace | 300 | `V1_WORKSPACE_RPM` |
| Estimated tokens per minute, per workspace | 500,000 | `V1_WORKSPACE_TPM` |
| Requests in progress, per workspace | 20 | `V1_WORKSPACE_CONCURRENCY` |
| Failed authentications per minute, per client address | 30 | |
| Request time, streaming included | 5 minutes | `V1_REQUEST_TIMEOUT` |
| Request body | 4 MiB | |
| Wait for a target's first chunk | 30 seconds, or 1 to 300 per target | |
| Time across all failover attempts | 45 seconds | |
| Targets tried per request | `max_hops`, 3 by default, 1 to 10 | |
| One streamed event from a provider | 4 MiB | |
| One answer | 8 MiB | |

The gateway reserves estimated tokens before it calls a provider, then corrects the count from the provider's reported usage.

A client address is a single IPv4 address, or an IPv6 `/64`.

## Control plane

| Limit | Default |
| --- | --- |
| Requests per minute, per signed-in user | 120 |
| Sign-ups per hour, per address | 10 |
| Sign-ups per hour, per email | 3 |
| Sign-ins per minute, per address | 10 |
| Sign-ins per hour, per email | 20 |
| Verification and reset emails per hour, per email | 3 |
| Verification and reset emails per hour, per address | 10 |
| Token submissions per minute, per address | 20 |
| Password changes per hour, per user | 10 |
| Request body | 64 KiB |

## Workspace counts

| Item | Maximum |
| --- | --- |
| Provider credentials | 50 |
| Active gateway keys | 50 |
| Routes | 100 |
| Targets per route | 10 |
| Route alias | 64 characters |
| Target model name | 200 characters |

## Caches and logs

| Item | Limit |
| --- | --- |
| Exact cache entry lifetime | `CACHE_TTL`, 1 hour by default |
| Exact cache entry size | 256 KiB |
| Semantic cache entries | 1,000 per workspace and embedding family, oldest removed first, 7 days unused |
| Prompt log body, each side | 32 KiB |
| Prompt log retention | 1 to 30 days, 7 by default |
| Raw usage events | `USAGE_RETENTION`, 30 days by default. Daily totals are kept. |
