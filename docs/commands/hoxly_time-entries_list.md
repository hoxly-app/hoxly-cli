## hoxly time-entries list

List clock-in records

### Synopsis

List clock-in records.

Time clock records (in, out, breaks) per person over a date range, with worked and overtime hours.

API: GET /time-entries
Scopes: timeclock:manage
Plan feature: staff

```
hoxly time-entries list [flags]
```

### Examples

```
  hoxly time-entries list --from 2026-11-24 --to 2026-11-30 --member-id e4a6c8d2-1f3b-4d5e-9a7c-6b8d0f2e4a13
```

### Options

```
      --from string          (required) Date, YYYY-MM-DD.
  -h, --help                 help for list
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

