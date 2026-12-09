## aictl scan start project

Start project scan (deprecated)

### Synopsis

Deprecated: use 'aictl scan project'. Start a scan on an entire project. Project id comes from the argument or context.

```
aictl scan start project <project-id> [flags]
```

### Examples

```
  aictl scan start project <project-id>
  aictl scan start project --scan-label release --full-scan
```

### Options

```
  -h, --help[=true|false]   help for project
```

### Options inherited from parent commands

```
      --cacert string            Path to PEM file with CA certificate(s) to trust (appended to system roots)
  -V, --debug[=true|false]       Debug output (includes error chains)
      --full-scan[=true|false]   Run a full scan instead of incremental
  -l, --log-path string          Log file path
      --scan-label string        Label for the scan (max 40 chars)
      --tls-skip[=true|false]    Skip TLS certificate verification
  -t, --token string             AI server access token (overrides context)
  -u, --uri string               AI server URI (overrides context)
  -v, --verbose[=true|false]     Verbose output (operational details)
```

### SEE ALSO

* [aictl scan start](aictl_scan_start.md)	 - Start scan (deprecated)

