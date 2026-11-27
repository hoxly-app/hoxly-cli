## hoxly invoices export

Export invoices as CSV

### Synopsis

Export invoices as CSV.

Invoices in a date range as CSV text, for the accountant.

API: GET /invoices/export
Scopes: finance:read
Plan feature: invoices

```
hoxly invoices export [flags]
```

### Examples

```
  hoxly invoices export --from 2026-10-01 --to 2026-12-31 > invoices-q4.csv
```

### Options

```
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for export
      --kind string           One of: simplified, company, corrective.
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

