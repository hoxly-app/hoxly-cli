## hoxly orders get

Get an order

### Synopsis

Get an order.

One order with its lines, notes, status and timestamps.

API: GET /orders/{id}
Scopes: orders:read
Plan feature: ordering

```
hoxly orders get <id> [flags]
```

### Examples

```
  hoxly orders get 5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30
```

### Options

```
  -h, --help   help for get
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

