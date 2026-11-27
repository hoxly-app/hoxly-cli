## hoxly login

Save an API key in a profile

### Synopsis

Saves an API key, after checking it with GET /me, in the profile named by
--profile ("default" if not given). Paste the key at the prompt, or pipe it
in: echo "$KEY" | hoxly login. --base-url is saved with the profile.

Create keys in Dashboard › Settings › API. A key is read-only (GET requests)
unless it was created with write access.

```
hoxly login [flags]
```

### Examples

```
  hoxly login
  hoxly login --profile pre --base-url https://api.pre.hoxly.app/v1
```

### Options

```
  -h, --help   help for login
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

