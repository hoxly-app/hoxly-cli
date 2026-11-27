## hoxly tables list-orders

List a table's orders

### Synopsis

List a table's orders.

Orders of the table's current session (its open bill).

API: GET /tables/{id}/orders
Scopes: tables:read, orders:read
Plan feature: tables

```
hoxly tables list-orders <id> [flags]
```

### Examples

```
  hoxly tables list-orders 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45
```

### Options

```
  -h, --help   help for list-orders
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

* [hoxly tables](hoxly_tables.md)	 - Tables, their open session (bill) and its orders

