# Connect a custom endpoint

A `custom` credential points the gateway at any server that speaks OpenAI's Chat Completions API, such as vLLM, a self-hosted Ollama behind HTTPS, or a provider the gateway does not list.

## Meet the URL rules

The gateway refuses a `base_url` that:

- Does not use `https`.
- Contains a user name, a password, a query string, or a fragment.
- Points at `localhost` or a private, loopback, link-local, or other non-public address.

The gateway checks the address again on every call, after DNS resolves it, so a name that later resolves to a private address is refused. It never follows a redirect.

These rules mean a server on your own machine or private network cannot be reached. Put it behind a public HTTPS address first.

## Add the credential

```sh
curl -s -b cookies.txt -X POST https://gateway.example.com/api/credentials \
	-H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
	-d '{"provider":"custom","name":"My vLLM","secret":"my-server-api-key-0123456789","base_url":"https://llm.example.net/v1"}'
```

`base_url` is the part before `/chat/completions`. The secret must be 20 to 512 printable characters with no spaces. If your server takes no key, set it to require one, or use a long random string the server ignores.

Only `custom` credentials take a `base_url`. Every other provider's address is fixed.

## Use it in a route

Add a target with the credential's `id` and the model name your server expects. Test the credential first with `POST /api/credentials/{id}/test`.

## Know the differences

- A custom endpoint has no list price, so its cost basis is `unpriced` and it costs 0 against budgets.
- The circuit breaker for a custom endpoint is per credential. One broken server does not affect anyone else's.
- One streamed event can be at most 4 MiB and one answer at most 8 MiB.
