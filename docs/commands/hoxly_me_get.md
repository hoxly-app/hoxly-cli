## hoxly me get

Get the business and the key

### Synopsis

Get the business and the key.

Who the API key belongs to: business, plan, role, scopes and the locations it can reach. Call this first to learn the location ids.

API: GET /me

```
hoxly me get [flags]
```

### Examples

```
  hoxly me get
```

### Options

```
  -h, --help   help for get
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

* [hoxly me](hoxly_me.md)	 - The business, plan, role and scopes of the API key

