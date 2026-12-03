## hoxly menus set-sold-out

Mark a menu item sold out or back in stock

### Synopsis

Mark a menu item sold out or back in stock.

Takes effect at once on the diners' menu and on the POS.

API: PATCH /menus/{id}/items/{itemId}
Needs an API key with write access.
Scopes: menus:availability
Plan feature: menus

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly menus set-sold-out <id> <item-id> [flags]
```

### Examples

```
  hoxly menus set-sold-out 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12 --sold-out
  hoxly menus set-sold-out 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12 --sold-out=false
```

### Options

```
  -d, --data string   JSON body, inline or @file (@- for stdin)
  -h, --help          help for set-sold-out
      --sold-out      (required)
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

