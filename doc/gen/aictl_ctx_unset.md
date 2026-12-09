## aictl ctx unset

Unset context parameters

### Synopsis

Clear selected fields from the local aictl context. At least one flag is required.

```
aictl ctx unset [flags]
```

### Examples

```
  aictl ctx unset -p -b
  aictl ctx unset -u -t
  aictl ctx unset --cacert
```

### Options

```
  -b, --branch-id[=true|false]    Unset branch id
      --cacert[=true|false]       Unset CA certificate path
  -h, --help[=true|false]         help for unset
  -p, --project-id[=true|false]   Unset project id
      --tls-skip[=true|false]     Unset TLS skip setting
  -t, --token[=true|false]        Unset access token
  -u, --uri[=true|false]          Unset URI
```

### SEE ALSO

* [aictl ctx](aictl_ctx.md)	 - Manage local aictl context

