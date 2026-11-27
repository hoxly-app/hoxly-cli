## hoxly reports

Sales and kitchen reports over a date range

### Synopsis

Sales and kitchen reports over a date range.

```
hoxly reports [flags]
```

### Options

```
  -h, --help   help for reports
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
* [hoxly reports kitchen](hoxly_reports_kitchen.md)	 - Kitchen performance report
* [hoxly reports orders](hoxly_reports_orders.md)	 - Orders report
* [hoxly reports orders-export](hoxly_reports_orders-export.md)	 - Export the orders report as CSV

