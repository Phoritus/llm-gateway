# Log prompts and answers

Prompt logging stores the body of each `/v1` request and the answer sent back, so you can debug what your app sent. It is off by default.

## Know what is stored

For each request, the gateway stores:

- The request body as your app sent it.
- The answer your app received: the full answer, the part that streamed before a failure, or the error body.

Before storing either one, the gateway:

1. Cuts it to 32 KiB. `request_truncated` and `response_truncated` say when it did.
2. Replaces secrets with a redaction marker. These include bearer tokens, keys with known prefixes (`sk-`, `gwk_`, `AIza`, `AKIA`, `ghp_`, `glpat-`, `xoxb-`, and others), JWTs, PEM private keys, credentials in URLs, and the value of any field whose name holds a word such as `token`, `secret`, `password`, or `private_key`.

Redaction catches common secret formats. It cannot catch every secret, so do not turn logging on for traffic that holds data you must not store.

The gateway writes a log after it has sent the response, so logging never slows a request.

## Turn logging on

Read the settings with `GET /api/workspace/settings`, then send them back with:

```json
{"prompt_logging_enabled": true, "prompt_log_retention_days": 7}
```

`prompt_log_retention_days` is 1 to 30. `0` or a missing value means 7.

## Read logs

```sh
curl -s -b cookies.txt 'https://gateway.example.com/api/logs?route=chat&limit=20'
```

The newest logs come first. To read the next page, pass the response's `next_cursor` as `cursor`. When `next_cursor` is `null`, there are no more logs.

You can filter by `route`, and by time with `from` (inclusive) and `to` (exclusive), both in RFC 3339 format such as `2026-12-01T00:00:00Z`.

## Turn logging off

Send `"prompt_logging_enabled": false`. Turning logging off deletes nothing. Stored logs stay until their retention ends.

## Delete every log now

```sh
curl -s -b cookies.txt -X DELETE https://gateway.example.com/api/logs -H "X-CSRF-Token: $CSRF"
```

The response is `204`. A request that ended in the last few seconds can still be logged after the delete. To be sure, turn logging off first, wait a few seconds, then delete.
