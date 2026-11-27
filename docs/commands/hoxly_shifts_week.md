## hoxly shifts week

Get the weekly schedule

### Synopsis

Get the weekly schedule.

Shifts of a week (pass the Monday), with each person's hours, labour cost, time off and warnings such as overlaps.

API: GET /shifts
Scopes: schedule:manage
Plan feature: staff

```
hoxly shifts week [flags]
```

### Examples

```
  hoxly shifts week --week 2026-11-30
```

### Options

```
  -h, --help                  help for week
      --ubicacion-id string   UUID.
      --week string           (required) Date, YYYY-MM-DD.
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

* [hoxly shifts](hoxly_shifts.md)	 - The weekly staff schedule

