## aictl get scan report autocheck

Get scan report in AutoCheck format

### Synopsis

Download the scan report in AutoCheck format for the given scan id. Project id comes from context or parent -p. Output path via -o; use -f to overwrite.

```
aictl get scan report autocheck <scan-id> [flags]
```

### Examples

```
  aictl get scan report autocheck <scan-id> -o ./out.xml
  aictl get scan report autocheck <scan-id> -o ./out.xml -f
```

### Options

```
  -h, --help[=true|false]   help for autocheck
```

### Options inherited from parent commands

```
      --cacert string                   Path to PEM file with CA certificate(s) to trust (appended to system roots)
  -V, --debug[=true|false]              Debug output (includes error chains)
  -f, --force[=true|false]              Overwrite existing output file
      --include-comments[=true|false]   Include comments in the report
      --include-dfd[=true|false]        Include data flow diagrams in the report
      --include-glossary[=true|false]   Include glossary in the report
      --localization string             Report localization language: 'en' or 'ru' (default "en")
  -l, --log-path string                 Log file path
  -o, --output string                   Output file path
  -p, --project-id string               Project id (overrides context)
      --tls-skip[=true|false]           Skip TLS certificate verification
  -t, --token string                    AI server access token (overrides context)
  -u, --uri string                      AI server URI (overrides context)
  -v, --verbose[=true|false]            Verbose output (operational details)
```

### SEE ALSO

* [aictl get scan report](aictl_get_scan_report.md)	 - Get scan report

