## aictl scan sarif

Import SARIF report as a scan

### Synopsis

Upload a SARIF 2.1.0 report of an external analyzer into a project (AIE 6.5+).
Each upload becomes a separate scan; the import runs asynchronously, so pipe the printed scan id to 'aictl scan await'.
Project id comes from context or -p. Without -b the server picks or creates the target branch.

```
aictl scan sarif <path> [flags]
```

### Examples

```
  aictl scan sarif ./report.sarif -p <project-id>
  aictl scan sarif ./report.sarif -p <project-id> -b <branch-id>
  aictl scan sarif ./report.sarif | aictl scan await
```

### Options

```
  -b, --branch-id string    Target branch id (default: chosen by the server)
  -h, --help[=true|false]   help for sarif
  -p, --project-id string   Project id (overrides context)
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

* [aictl scan](aictl_scan.md)	 - Manage scans

