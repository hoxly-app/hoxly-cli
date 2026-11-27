## hoxly cash get-drawer

Get a cash drawer session

### Synopsis

Get a cash drawer session.

One drawer session with its movements (cash sales, paid in, paid out) and the close count.

API: GET /cash/drawers/{id}
Plan feature: devices

```
hoxly cash get-drawer <id> [flags]
```

### Examples

```
  hoxly cash get-drawer 2a7c9e1f-4b6d-4e8a-9c3f-5d1b7e2a8c46
```

### Options

```
  -h, --help   help for get-drawer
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

* [hoxly cash](hoxly_cash.md)	 - POS cash drawer sessions and the end-of-day Z report

