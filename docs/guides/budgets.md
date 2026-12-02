# Set a monthly budget

A budget caps what a workspace, or one gateway key, spends in a calendar month. Months run in UTC and reset at 00:00 UTC on the first day.

## Choose what happens when a budget is spent

Each budget has an action:

| `budget_action` | When the budget is spent |
| --- | --- |
| `block` | Default. The route narrows to its free-tier targets. With no free target left, the request gets `429` with code `budget_exceeded`. |
| `warn` | Requests continue. The owner still gets the email. |

A budget of `0` with `block` means "free tiers only".

The workspace owner gets one email when spend reaches 80% of a budget, and one at 100%, each month.

## Set a workspace budget

Read the settings, change the budget fields, and send the whole document back:

```sh
curl -s -b cookies.txt -X PUT https://gateway.example.com/api/workspace/settings \
	-H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
	-d '{"cache_enabled":true,"semantic_cache_enabled":false,"prompt_logging_enabled":false,"prompt_log_retention_days":7,"monthly_budget_usd":20,"budget_action":"block"}'
```

To remove the budget, send `"monthly_budget_usd": null`.

## Set a budget on one gateway key

Give a budget when you create the key:

```json
{"name": "ci-bot", "monthly_budget_usd": 5, "budget_action": "block"}
```

To change it later, send `PUT /api/gateway-keys/{id}/budget` with the same two fields.

A request must fit both budgets. If either blocking budget is spent, the request is limited to free tiers.

## Know how cost is counted

The gateway prices each answer from its token counts and a table of list prices, in US dollars per million tokens.

| Cost basis | Meaning | Counts against the budget |
| --- | --- | --- |
| `listed` | Priced from the price table | Yes |
| `free` | The model is in the free-quota catalogue | No |
| `unpriced` | No price is known, such as a custom endpoint or a new model | No, it costs 0. It is not free either: a spent blocking budget does not allow it. |
| `cached` | Answered from the cache | No |

A request that a budget covers gets two headers: `X-Budget-Remaining-USD` and `X-Budget-Cost-Basis`.

The gateway does not reserve money before a call. When several requests run at once, spend can go past the budget by what those requests cost.

## Read current spend

- `GET /api/usage` returns a `budget` object with `spent_this_month_usd`, `period`, and `resets_at`.
- `GET /api/gateway-keys` returns `spent_this_month_usd` for each key.

`spent_this_month_usd` is `null` when the spend cannot be read.
