## hoxly

Work with the Hoxly API from your terminal

### Synopsis

hoxly calls every operation of the Hoxly API: orders, menus, tables,
invoices, cash, reports, shifts, time off and the time clock of your venues.

Authenticate once with "hoxly login", or set HOXLY_API_KEY. Create keys in
Dashboard › Settings › API; keys are read-only unless created with write access.

### Options

```
      --api-key string     API key; overrides HOXLY_API_KEY and the profile
      --base-url string    API base URL; overrides HOXLY_BASE_URL and the profile (default https://api.hoxly.app/v1)
      --compact            print JSON on one line
      --dry-run            print the request instead of sending it
  -h, --help               help for hoxly
      --max-retries int    retries after a 429 and, for requests safe to repeat, a network error, 408 or 5xx (default 2)
  -p, --profile string     profile saved by "hoxly login" (default "default", or HOXLY_PROFILE)
      --timeout duration   time limit for each attempt (default 30s)
```

### SEE ALSO

* [hoxly api](hoxly_api.md)	 - Send any request to the API
* [hoxly cash](hoxly_cash.md)	 - POS cash drawer sessions and the end-of-day Z report
* [hoxly completion](hoxly_completion.md)	 - Generate the autocompletion script for the specified shell
* [hoxly invoices](hoxly_invoices.md)	 - Invoices issued from tables and the POS, and their CSV export
* [hoxly locations](hoxly_locations.md)	 - The business's venues
* [hoxly login](hoxly_login.md)	 - Save an API key in a profile
* [hoxly logout](hoxly_logout.md)	 - Remove a saved profile
* [hoxly me](hoxly_me.md)	 - The business, plan, role and scopes of the API key
* [hoxly menus](hoxly_menus.md)	 - Menus, their published version, prices and items sold out
* [hoxly orders](hoxly_orders.md)	 - Orders sent to the kitchen, from diners, staff and devices
* [hoxly organization](hoxly_organization.md)	 - The business and its legal entities
* [hoxly reports](hoxly_reports.md)	 - Sales and kitchen reports over a date range
* [hoxly reviews](hoxly_reviews.md)	 - Private feedback diners left
* [hoxly shifts](hoxly_shifts.md)	 - The weekly staff schedule
* [hoxly tables](hoxly_tables.md)	 - Tables, their open session (bill) and its orders
* [hoxly time-entries](hoxly_time-entries.md)	 - Time clock records: clock in, out and breaks
* [hoxly time-off](hoxly_time-off.md)	 - Staff time off requests
* [hoxly version](hoxly_version.md)	 - Print the CLI and API versions
* [hoxly whoami](hoxly_whoami.md)	 - Show which key and base URL commands use, and what the key can do

