## aictl get scans

Get AI scans

### Synopsis

List scans for the current branch matching an optional regex filter. Branch id comes from context or -b.

```
aictl get scans [<regex>] [flags]
```

### Examples

```
  aictl get scans -b <branch-id>
  aictl get scans 2024 -b <branch-id>
  aictl get scans --latest -b <branch-id>
```

### Options

```
  -b, --branch-id string      Branch id (overrides context)
  -h, --help[=true|false]     help for scans
      --latest[=true|false]   Return only the latest scan result
  -q, --quiet[=true|false]    Print only ids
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

* [aictl get](aictl_get.md)	 - Get resources
* [aictl get scans sbom-project](aictl_get_scans_sbom-project.md)	 - Get scans for an SBOM project

