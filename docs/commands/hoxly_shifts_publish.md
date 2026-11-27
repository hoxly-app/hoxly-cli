## hoxly shifts publish

Publish a week's schedule

### Synopsis

Publish a week's schedule.

Publishes the drafts of a week and emails the people whose shifts changed.

API: POST /shifts/publish
Needs an API key with write access.
Scopes: schedule:manage
Plan feature: staff

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly shifts publish [flags]
```

### Examples

```
  hoxly shifts publish --week 2026-11-30
```

### Options

```
  -d, --data string           JSON body, inline or @file (@- for stdin)
  -h, --help                  help for publish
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

