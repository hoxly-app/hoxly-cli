## hoxly time-off decide

Approve or reject time off

### Synopsis

Approve or reject time off.

Approves or rejects a pending time off request; the person is emailed.

API: POST /time-off/{id}/decision
Needs an API key with write access.
Scopes: schedule:manage
Plan feature: staff

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly time-off decide <id> [flags]
```

### Examples

```
  hoxly time-off decide 0b2d4f6a-8c1e-4a3b-9d5f-7e9a1c3b5d64 --approve
  hoxly time-off decide 0b2d4f6a-8c1e-4a3b-9d5f-7e9a1c3b5d64 --approve=false --note "Short-staffed that weekend"
```

### Options

```
      --approve       (required)
  -d, --data string   JSON body, inline or @file (@- for stdin)
  -h, --help          help for decide
      --note string   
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

