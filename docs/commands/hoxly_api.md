## hoxly api

Send any request to the API

### Synopsis

Sends a request to any path of the API, relative to the base URL, with
your key, retries and, for operations that require one, an Idempotency-Key.

-f key=value adds a string; -F key=value adds a typed value (true, false,
null, numbers and JSON stay as they are, @file reads a file). For GET and
DELETE they become query parameters; otherwise they go in the JSON body,
where "lines.qty" or "lines[qty]" nests and "options[]" appends.

--all follows the pages of a GET that takes page and pageSize.

```
hoxly api <method> <path> [flags]
```

### Examples

```
  hoxly api GET /orders -f status=pending -F limit=20
  hoxly api GET /invoices -f from=2026-11-01 -f to=2026-11-30 --all
  hoxly api PATCH /orders/5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30 -f status=ready
  hoxly api POST /orders --data @order.json
```

### Options

```
      --all                       follow every page (page, pageSize) and print all items as one JSON array
  -d, --data string               JSON body, inline or @file (@- for stdin)
  -f, --field stringArray         add a string field, key=value
  -h, --help                      help for api
      --idempotency-key string    Idempotency-Key header
  -F, --typed-field stringArray   add a typed field, key=value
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

