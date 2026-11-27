## hoxly orders update-status

Change an order's status

### Synopsis

Change an order's status.

Moves an order through pending, preparing, ready and done, or cancels it (cancelling an order that is no longer pending needs void permission, which API keys do not have: do it on the POS). Pass expectedStatus to fail instead of overwriting a change made by someone else.

API: PATCH /orders/{id}
Needs an API key with write access.
Scopes: orders:status
Plan feature: ordering

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly orders update-status <id> [flags]
```

### Examples

```
  hoxly orders update-status 5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30 --status ready --expected-status preparing
```

### Options

```
  -d, --data string              JSON body, inline or @file (@- for stdin)
      --expected-status string   One of: pending, preparing, ready, done, cancelled.
  -h, --help                     help for update-status
      --status string            (required) One of: pending, preparing, ready, done, cancelled.
```

### Options inherited from parent commands

```
      --api-key string     API key; overrides HOXLY_API_KEY and the profile
      --base-url string    API base URL; overrides HOXLY_BASE_URL and the profile (default https://api.hoxly.app/v1)
      --compact            print JSON on one line
      --dry-run            print the request instead of sending it
      --max-retries int    retries after a 429 and, for requests safe to repeat, a network error, 408 or 5xx (default 2)
  -p, --profile string     profile saved by "hoxly login" (default "default", or HOXLY_PROFILE)
      --timeout duration   time limit for each attempt (default 30s)
```

### SEE ALSO

* [hoxly orders](hoxly_orders.md)	 - Orders sent to the kitchen, from diners, staff and devices

