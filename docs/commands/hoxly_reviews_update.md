## hoxly reviews update

Mark feedback as reviewed

### Synopsis

Mark feedback as reviewed.

Marks one piece of feedback as reviewed or pending again.

API: PATCH /reviews/{id}
Needs an API key with write access.
Scopes: settings:write

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly reviews update <id> [flags]
```

### Examples

```
  hoxly reviews update 7f1b3d5e-2a4c-4e6f-8b9d-1c3e5a7f9b28 --reviewed
```

### Options

```
  -d, --data string   JSON body, inline or @file (@- for stdin)
  -h, --help          help for update
      --reviewed      (required)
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

* [hoxly reviews](hoxly_reviews.md)	 - Private feedback left by customers

