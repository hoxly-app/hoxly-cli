## hoxly organization get

Get the organization

### Synopsis

Get the organization.

Business name and legal entities (tax ids and invoicing data).

API: GET /organization
Scopes: settings:write

```
hoxly organization get [flags]
```

### Examples

```
  hoxly organization get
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

* [hoxly organization](hoxly_organization.md)	 - The organization, its legal entities and locations

