## hoxly cash list-drawers

List cash drawer sessions

### Synopsis

List cash drawer sessions.

POS cash drawer openings and closings in a date range, with counted vs expected cash.

API: GET /cash/drawers
Scopes: finance:read
Plan feature: devices

```
hoxly cash list-drawers [flags]
```

### Examples

```
  hoxly cash list-drawers --from 2026-11-01 --to 2026-11-30 --ubicacion-id 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21
```

### Options

```
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for list-drawers
      --to string             (required) Date, YYYY-MM-DD.
      --ubicacion-id string   UUID.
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

* [hoxly cash](hoxly_cash.md)	 - POS cash drawer sessions and the end-of-day Z report

