## hoxly orders create

Create a staff order for a table

### Synopsis

Create a staff order for a table.

Sends an order to the kitchen for a table, as a waiter would. Lines reference menu item ids from menus.get_published. Each call needs a unique idempotency key; retries with the same key do not duplicate the order.

API: POST /orders
Needs an API key with write access.
Scopes: orders:create
Plan feature: ordering

Flags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields.

```
hoxly orders create [flags]
```

### Examples

```
  hoxly orders create --table-id 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45 \
    --menu-id 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 \
    --lines '[{"itemId": "c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12", "qty": 2}]' \
    --notes "No onion" --idempotency-key table-12-round-3
  hoxly orders create --data @order.json --idempotency-key table-12-round-4
```

### Options

```
  -d, --data string              JSON body, inline or @file (@- for stdin)
  -h, --help                     help for create
      --idempotency-key string   Idempotency-Key header, 8 to 200 characters (default: a new UUID, reused on retries)
      --lang string              
      --lines string             (required) JSON, inline or @file; a plain word, such as an id, is sent as a string.
      --menu-id string           (required) UUID.
      --notes string             
      --table-id string          (required) UUID.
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

* [hoxly orders](hoxly_orders.md)	 - Orders sent to the kitchen, from diners, staff and devices

