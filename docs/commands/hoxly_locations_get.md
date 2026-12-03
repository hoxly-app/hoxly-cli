## hoxly locations get

Get a location

### Synopsis

Get a location.

One venue with its address, opening hours and kitchen settings.

API: GET /locations/{id}

```
hoxly locations get <id> [flags]
```

### Examples

```
  hoxly locations get 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21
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

* [hoxly locations](hoxly_locations.md)	 - The business's venues and their settings

