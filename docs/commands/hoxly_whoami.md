## hoxly whoami

Show which key and base URL commands use, and what the key can do

### Synopsis

Shows the config file, the key and base URL a command would use, and, from
GET /me, the business, the key's access (read or write), the plan and the
scopes. "hoxly me get" prints the whole answer as JSON.

```
hoxly whoami [flags]
```

### Options

```
  -h, --help   help for whoami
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

