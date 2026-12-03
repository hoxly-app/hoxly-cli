## hoxly menus

Digital menus: the editor view, the published menu, prices and stock

### Synopsis

Digital menus: the editor view, the published menu, prices and stock.

```
hoxly menus [flags]
```

### Options

```
  -h, --help   help for menus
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

* [hoxly](hoxly.md)	 - Work with the Hoxly API from your terminal
* [hoxly menus get](hoxly_menus_get.md)	 - Get a menu (editor view)
* [hoxly menus get-published](hoxly_menus_get-published.md)	 - Get the published menu
* [hoxly menus list](hoxly_menus_list.md)	 - List menus
* [hoxly menus set-sold-out](hoxly_menus_set-sold-out.md)	 - Mark a menu item sold out or back in stock
* [hoxly menus update-prices](hoxly_menus_update-prices.md)	 - Change menu prices in bulk

