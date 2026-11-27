## hoxly shifts delete

Delete a shift

### Synopsis

Delete a shift.

Deletes a shift; deleting a published one is notified on the next publish.

API: DELETE /shifts/{id}
Needs an API key with write access.
Scopes: schedule:manage
Plan feature: staff

```
hoxly shifts delete <id> [flags]
```

### Examples

```
  hoxly shifts delete 1c5e7a9b-3d2f-4a6c-8e1b-9f7d5c3a2e64 --updated-at 2026-11-27T09:14:03.512Z
```

### Options

```
  -h, --help                help for delete
      --updated-at string   (required)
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

* [hoxly shifts](hoxly_shifts.md)	 - The weekly staff schedule

