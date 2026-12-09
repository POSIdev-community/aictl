## aictl set project policies

Set project security policies

### Synopsis

Replace project security policies. Project id comes from context or -p.

Accepts the API SecurityPoliciesModel object, or a policies JSON array
(as in aisa --policy-settings-file); arrays are wrapped automatically.
When checkSecurityPoliciesAccordance is omitted, the current server value is preserved.
Comments in the policies file are preserved inside securityPolicies.

```
aictl set project policies [json|-] [flags]
```

### Examples

```
  aictl set project policies -f policies.json -p <project-id>
  aictl set project policies -
```

### Options

```
  -f, --file string         Path to policies JSON file, or - for stdin
  -h, --help[=true|false]   help for policies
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

