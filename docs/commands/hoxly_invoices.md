## hoxly invoices

Invoices issued from tables and the POS, and their CSV export

### Synopsis

Invoices issued from tables and the POS, and their CSV export.

```
hoxly invoices [flags]
```

### Options

```
  -h, --help   help for invoices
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

* [hoxly](hoxly.md)	 - Work with the Hoxly API from your terminal
* [hoxly invoices export](hoxly_invoices_export.md)	 - Export invoices as CSV
* [hoxly invoices get](hoxly_invoices_get.md)	 - Get an invoice
* [hoxly invoices list](hoxly_invoices_list.md)	 - List invoices

