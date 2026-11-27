## hoxly reports orders-export

Export the orders report as CSV

### Synopsis

Export the orders report as CSV.

The orders report over a date range as CSV text.

API: GET /reports/orders/export
Scopes: finance:read
Plan feature: order_analytics

```
hoxly reports orders-export [flags]
```

### Examples

```
  hoxly reports orders-export --from 2026-11-01 --to 2026-11-30 > orders-november.csv
```

### Options

```
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for orders-export
      --q string              
      --source string         One of: diner, staff, device.
      --status string         
      --to string             (required) Date, YYYY-MM-DD.
      --ubicacion-id string   UUID.
      --zone string           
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

