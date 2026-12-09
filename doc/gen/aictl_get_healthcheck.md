## aictl get healthcheck

Get server healthcheck

### Synopsis

Check Application Inspector server health and connectivity.

```
aictl get healthcheck [flags]
```

### Examples

```
  aictl get healthcheck
```

### Options

```
  -h, --help[=true|false]   help for healthcheck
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

