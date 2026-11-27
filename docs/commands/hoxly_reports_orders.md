## hoxly reports orders

Orders report

### Synopsis

Orders report.

Sales from orders over a date range: totals and the order log, with paging.

API: GET /reports/orders
Scopes: finance:read
Plan feature: order_analytics

Answers one page (--page, --page-size); --all follows every page.

```
hoxly reports orders [flags]
```

### Examples

```
  hoxly reports orders --from 2026-11-01 --to 2026-11-30 --source diner
  hoxly reports orders --from 2026-11-01 --to 2026-11-30 --status done --all
```

### Options

```
      --all                   follow every page and print all items as one JSON array
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for orders
      --page int              1 to 10000.
      --page-size int         5 to 100.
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

