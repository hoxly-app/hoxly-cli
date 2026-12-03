## hoxly menus update-prices

Change menu prices in bulk

### Synopsis

Change menu prices in bulk.

Raise or lower prices of several items (by amount or percentage). The change is published at once; diners see the new prices.

API: POST /menus/{id}/prices
Needs an API key with write access.
Scopes: menus:write
Plan feature: menus

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly menus update-prices <id> [flags]
```

### Examples

```
  hoxly menus update-prices 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 \
    --mode percent --direction increase --value 3 --rounding half \
    --section-id 4b8e1c2d-7a6f-4d3e-9c5b-2f1a0e9d8c76
```

### Options

```
  -d, --data string         JSON body, inline or @file (@- for stdin)
      --direction string    (required) One of: increase, decrease.
  -h, --help                help for update-prices
      --mode string         (required) One of: percent, fixed.
      --rounding string     (required) One of: none, integer, half, charm_90, charm_95, charm_99.
      --section-id string   UUID. null sends null.
      --value float         (required) 0 to 100000.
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

