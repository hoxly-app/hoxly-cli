## hoxly shifts create

Create a shift

### Synopsis

Create a shift.

Adds a draft shift (optionally repeated for several weeks). Staff are not notified until shifts.publish.

API: POST /shifts
Needs an API key with write access.
Scopes: schedule:manage
Plan feature: staff

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly shifts create [flags]
```

### Examples

```
  hoxly shifts create --member-id e4a6c8d2-1f3b-4d5e-9a7c-6b8d0f2e4a13 \
    --job-id d3b5f7a9-1c2e-4f4a-8d6b-7e9c1a3b5d82 --date 2026-12-01 \
    --start 18:00 --end 23:30 --break-minutes 30 --repeat-weeks 3
  hoxly shifts create --member-id null --job-id d3b5f7a9-1c2e-4f4a-8d6b-7e9c1a3b5d82 \
    --date 2026-12-05 --start 12:00 --end 16:00 --note "Open shift"
```

### Options

```
      --break-minutes int     0 to 240. Default 0.
  -d, --data string           JSON body, inline or @file (@- for stdin)
      --date string           (required) Date, YYYY-MM-DD.
      --end string            (required) Time, HH:MM.
  -h, --help                  help for create
      --job-id string         (required) UUID. null sends null.
      --member-id string      (required) UUID. null sends null.
      --note string           
      --repeat-weeks int      0 to 12. Default 0.
      --start string          (required) Time, HH:MM.
      --ubicacion-id string   UUID. null sends null.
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

