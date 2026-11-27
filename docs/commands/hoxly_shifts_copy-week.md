## hoxly shifts copy-week

Copy a week's schedule

### Synopsis

Copy a week's schedule.

Copies every shift of one week into another as drafts.

API: POST /shifts/copy-week
Needs an API key with write access.
Scopes: schedule:manage
Plan feature: staff

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly shifts copy-week [flags]
```

### Examples

```
  hoxly shifts copy-week --from 2026-11-23 --to 2026-11-30
```

### Options

```
  -d, --data string           JSON body, inline or @file (@- for stdin)
      --from string           (required) Date, YYYY-MM-DD.
  -h, --help                  help for copy-week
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

* [hoxly shifts](hoxly_shifts.md)	 - The weekly staff schedule

