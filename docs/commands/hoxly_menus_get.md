## hoxly menus get

Get a menu (editor view)

### Synopsis

Get a menu (editor view).

The full editable menu: sections, items, prices, modifiers, allergens and availability. Use menus.get_published for what diners see.

API: GET /menus/{id}
Scopes: menus:write
Plan feature: menus

```
hoxly menus get <id> [flags]
```

### Examples

```
  hoxly menus get 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59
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

* [hoxly menus](hoxly_menus.md)	 - Digital menus: the editor view, the published menu, prices and stock

