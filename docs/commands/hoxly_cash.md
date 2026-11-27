## hoxly cash

POS cash drawer sessions and the end-of-day Z report

### Synopsis

POS cash drawer sessions and the end-of-day Z report.

```
hoxly cash [flags]
```

### Options

```
  -h, --help   help for cash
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
* [hoxly cash get-drawer](hoxly_cash_get-drawer.md)	 - Get a cash drawer session
* [hoxly cash list-drawers](hoxly_cash_list-drawers.md)	 - List cash drawer sessions
* [hoxly cash z-report](hoxly_cash_z-report.md)	 - Z report for a day

