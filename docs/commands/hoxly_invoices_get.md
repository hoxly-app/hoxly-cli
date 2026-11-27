## hoxly invoices get

Get an invoice

### Synopsis

Get an invoice.

One invoice with its lines, taxes and recipient.

API: GET /invoices/{id}
Scopes: finance:read
Plan feature: invoices

```
hoxly invoices get <id> [flags]
```

### Examples

```
  hoxly invoices get 8e3a1f5c-9b2d-4c7e-a1f6-3d5b7c9e1a24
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

* [hoxly invoices](hoxly_invoices.md)	 - Invoices issued from tables and the POS, and their CSV export

