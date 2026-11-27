## hoxly orders list

List orders

### Synopsis

List orders.

Orders of the venue. Without filters: orders in progress plus the last 24 hours. With updatedSince (ISO date-time): every order changed since then, for syncing.

API: GET /orders
Scopes: orders:read
Plan feature: ordering

```
hoxly orders list [flags]
```

### Examples

```
  hoxly orders list
  hoxly orders list --updated-since 2026-11-27T08:00:00Z --ubicacion-id 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21
```

### Options

```
  -h, --help                   help for list
      --limit int              1 to 500.
      --status string          
      --table-id string        UUID.
      --ubicacion-id string    UUID.
      --updated-since string   Date and time, ISO 8601.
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

