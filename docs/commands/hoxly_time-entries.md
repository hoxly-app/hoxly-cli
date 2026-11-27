## hoxly time-entries

Time clock records: clock in, out and breaks

### Synopsis

Time clock records: clock in, out and breaks.

```
hoxly time-entries [flags]
```

### Options

```
  -h, --help   help for time-entries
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
* [hoxly time-entries export](hoxly_time-entries_export.md)	 - Export clock-in records as CSV
* [hoxly time-entries list](hoxly_time-entries_list.md)	 - List clock-in records

