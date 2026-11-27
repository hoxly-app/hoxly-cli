## hoxly orders

Orders sent to the kitchen, from diners, staff and devices

### Synopsis

Orders sent to the kitchen, from diners, staff and devices.

```
hoxly orders [flags]
```

### Options

```
  -h, --help   help for orders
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
* [hoxly orders create](hoxly_orders_create.md)	 - Create a staff order for a table
* [hoxly orders get](hoxly_orders_get.md)	 - Get an order
* [hoxly orders list](hoxly_orders_list.md)	 - List orders
* [hoxly orders update-status](hoxly_orders_update-status.md)	 - Change an order's status

