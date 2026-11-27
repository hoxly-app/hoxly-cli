## hoxly time-entries export

Export clock-in records as CSV

### Synopsis

Export clock-in records as CSV.

The legal daily working-time record over a date range as CSV text.

API: GET /time-entries/export
Scopes: timeclock:manage
Plan feature: staff

```
hoxly time-entries export [flags]
```

### Examples

```
  hoxly time-entries export --from 2026-11-01 --to 2026-11-30 > time-record-november.csv
```

### Options

```
      --from string          (required) Date, YYYY-MM-DD.
  -h, --help                 help for export
      --location-id string   UUID.
      --member-id string     UUID.
      --to string            (required) Date, YYYY-MM-DD.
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

* [hoxly time-entries](hoxly_time-entries.md)	 - Time clock records: clock in, out and breaks

