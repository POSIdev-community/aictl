## aictl set project settings

Set project settings

### Synopsis

Fully replace project settings from aiproj/JSON (-f, argument, or stdin). Writes settings, blackbox, and analysis rules; omitted aiproj fields overwrite server values with zero-values. Priority and preferred agents (AIE ≥ 6.0) are preserved from the current project (not in aiproj). Project id comes from context or -p. For a priority/agents patch only, use update project settings.

```
aictl set project settings [flags]
```

### Examples

```
  aictl set project settings -f aiproj.json -p <project-id>
```

### Options

```
  -f, --file string         Path to aiproj.json file
  -h, --help[=true|false]   help for settings
```

### Options inherited from parent commands

```
      --cacert string           Path to PEM file with CA certificate(s) to trust (appended to system roots)
  -V, --debug[=true|false]      Debug output (includes error chains)
  -l, --log-path string         Log file path
  -p, --project-id string       Project id (overrides context)
      --tls-skip[=true|false]   Skip TLS certificate verification
  -t, --token string            AI server access token (overrides context)
  -u, --uri string              AI server URI (overrides context)
  -v, --verbose[=true|false]    Verbose output (operational details)
```

### SEE ALSO

* [aictl set project](aictl_set_project.md)	 - Set project configuration

