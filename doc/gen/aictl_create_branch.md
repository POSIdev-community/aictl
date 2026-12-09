## aictl create branch

Create a branch

### Synopsis

Create a branch under a project. The name may be passed as an argument or via stdin. Optionally pack and upload sources from --scan-target with gitignore-style include/exclude filters. Project id comes from context or -p.

```
aictl create branch <branch-name> [flags]
```

### Examples

```
  aictl create branch main -p <project-id>
  aictl create branch main -p <project-id> -s ./src -i '*.go' -e '*_test.go' --exclude-from .aictlignore
  aictl create branch main --safe
  echo main | aictl create branch - -p <project-id>
```

### Options

```
  -e, --exclude stringArray        Exclude path (gitignore pattern); repeatable
      --exclude-from stringArray   File with gitignore-style exclude patterns
  -h, --help[=true|false]          help for branch
  -i, --include stringArray        Include path (gitignore pattern); repeatable
      --include-from stringArray   File with gitignore-style include patterns
  -p, --project-id string          Project id (overrides context)
  -s, --scan-target string         Path to sources to pack and upload
      --temp-dir string            Directory for temporary zip when packing sources
```

### Options inherited from parent commands

```
      --cacert string           Path to PEM file with CA certificate(s) to trust (appended to system roots)
  -V, --debug[=true|false]      Debug output (includes error chains)
  -l, --log-path string         Log file path
      --safe[=true|false]       If the resource already exists, return its id without error
      --tls-skip[=true|false]   Skip TLS certificate verification
  -t, --token string            AI server access token (overrides context)
  -u, --uri string              AI server URI (overrides context)
  -v, --verbose[=true|false]    Verbose output (operational details)
```

### SEE ALSO

* [aictl create](aictl_create.md)	 - Create resources

