## hoxly time-off list

List time off requests

### Synopsis

List time off requests.

Time off requests in a date range with their status.

API: GET /time-off
Scopes: schedule:manage
Plan feature: staff

```
hoxly time-off list [flags]
```

### Examples

```
  hoxly time-off list --from 2026-12-01 --to 2026-12-31
```

### Options

```
      --from string   (required) Date, YYYY-MM-DD.
  -h, --help          help for list
      --to string     (required) Date, YYYY-MM-DD.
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

* [hoxly time-off](hoxly_time-off.md)	 - Staff time off requests

