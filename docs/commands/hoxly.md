## hoxly

Work with the Hoxly API from your terminal

### Synopsis

hoxly calls every operation of the Hoxly API: orders, menus, tables,
reports and reviews of your venues.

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
* [hoxly completion](hoxly_completion.md)	 - Generate the autocompletion script for the specified shell
* [hoxly locations](hoxly_locations.md)	 - The business's venues and their settings
* [hoxly login](hoxly_login.md)	 - Save an API key in a profile
* [hoxly logout](hoxly_logout.md)	 - Remove a saved profile
* [hoxly me](hoxly_me.md)	 - The business and the key making the call
* [hoxly menus](hoxly_menus.md)	 - Digital menus: the editor view, the published menu, prices and stock
* [hoxly orders](hoxly_orders.md)	 - Orders from tables and staff
* [hoxly organization](hoxly_organization.md)	 - The organization, its legal entities and locations
* [hoxly reports](hoxly_reports.md)	 - Sales and kitchen reports
* [hoxly reviews](hoxly_reviews.md)	 - Private feedback left by customers
* [hoxly tables](hoxly_tables.md)	 - Tables and what is open on each one
* [hoxly version](hoxly_version.md)	 - Print the CLI and API versions
* [hoxly whoami](hoxly_whoami.md)	 - Show which key and base URL commands use, and what the key can do

