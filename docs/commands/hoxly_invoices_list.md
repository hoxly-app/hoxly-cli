## hoxly invoices list

List invoices

### Synopsis

List invoices.

Invoices issued from tables and the POS, newest first, with paging (page, pageSize).

API: GET /invoices
Scopes: finance:read
Plan feature: invoices

Answers one page (--page, --page-size); --all follows every page.

```
hoxly invoices list [flags]
```

### Examples

```
  hoxly invoices list --from 2026-11-01 --to 2026-11-30 --kind company
  hoxly invoices list --from 2026-11-01 --to 2026-11-30 --all | jq 'map(.total) | add'
```

### Options

```
      --all                   follow every page and print all items as one JSON array
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for list
      --kind string           One of: simplified, company, corrective.
      --page int              1 to 10000.
      --page-size int         5 to 100.
      --q string              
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

* [hoxly invoices](hoxly_invoices.md)	 - Invoices issued from tables and the POS, and their CSV export

