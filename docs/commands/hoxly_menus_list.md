## hoxly menus list

List menus

### Synopsis

List menus.

Menus of the business with their location and whether they are published.

API: GET /menus
Scopes: menus:read
Plan feature: menus

```
hoxly menus list [flags]
```

### Examples

```
  hoxly menus list
```

### Options

```
  -h, --help   help for list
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

* [hoxly menus](hoxly_menus.md)	 - Digital menus: the editor view, the published menu, prices and stock

