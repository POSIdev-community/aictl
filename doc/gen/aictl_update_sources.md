## aictl update sources

Update sources

### Synopsis

Upload or update sources for a project/branch with optional gitignore-style include/exclude filters. Optionally recalculate project languages (--update-languages). Project and branch ids come from context or -p/-b. Refuses upload with SCAN_ALREADY_SCHEDULED when the target branch already has a queued or active scan.

```
aictl update sources <path> [flags]
```

### Examples

```
  aictl update sources ./src -p <project-id> -b <branch-id>
  aictl update sources ./src --update-languages
  aictl update sources ./src -i '*.go' -e '*_test.go' --exclude-from .aictlignore
```

### Options

```
  -b, --branch-id string                Branch id (overrides context)
  -e, --exclude stringArray             Exclude path (gitignore pattern); repeatable
      --exclude-from stringArray        File with gitignore-style exclude patterns
  -h, --help[=true|false]               help for sources
  -i, --include stringArray             Include path (gitignore pattern); repeatable
      --include-from stringArray        File with gitignore-style include patterns
  -p, --project-id string               Project id (overrides context)
      --temp-dir string                 Directory for temporary zip when packing sources
      --update-languages[=true|false]   Recalculate project languages after upload
```

### Options inherited from parent commands

```
      --cacert string           Path to PEM file with CA certificate(s) to trust (appended to system roots)
  -V, --debug[=true|false]      Debug output (includes error chains)
  -l, --log-path string         Log file path
      --tls-skip[=true|false]   Skip TLS certificate verification
  -t, --token string            AI server access token (overrides context)
  -u, --uri string              AI server URI (overrides context)
  -v, --verbose[=true|false]    Verbose output (operational details)
```

### SEE ALSO

* [aictl update](aictl_update.md)	 - Update resources

