## hoxly reports kitchen

Kitchen performance report

### Synopsis

Kitchen performance report.

Preparation and serving times by station and dish over a date range.

API: GET /reports/kitchen
Scopes: orders:read
Plan feature: kitchen

```
hoxly reports kitchen [flags]
```

### Examples

```
  hoxly reports kitchen --from 2026-11-01 --to 2026-11-30
```

### Options

```
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for kitchen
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

* [hoxly reports](hoxly_reports.md)	 - Sales and kitchen reports over a date range

