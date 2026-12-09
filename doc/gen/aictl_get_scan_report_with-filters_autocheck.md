## aictl get scan report with-filters autocheck

Get scan report in Autocheck format

### Synopsis

Download the scan report in Autocheck format for the given scan id. Project id comes from context or parent -p. Output path via -o; use -f to overwrite.

```
aictl get scan report with-filters autocheck <scan-id> [flags]
```

### Examples

```
  aictl get scan report with-filters autocheck <scan-id> -o ./out.autocheck --level-high
  aictl get scan report with-filters autocheck <scan-id> -o ./out.autocheck -f --level-high
```

### Options

```
  -h, --help[=true|false]   help for autocheck
```

### Options inherited from parent commands

```
      --cacert string                        Path to PEM file with CA certificate(s) to trust (appended to system roots)
      --conditional[=true|false]             Include conditional issues
  -V, --debug[=true|false]                   Debug output (includes error chains)
  -f, --force[=true|false]                   Overwrite existing output file
      --found-prev-scan[=true|false]         Include issues found in a previous scan
      --found-this-scan[=true|false]         Include issues found in this scan
      --include-comments[=true|false]        Include comments in the report
      --include-dfd[=true|false]             Include data flow diagrams in the report
      --include-glossary[=true|false]        Include glossary in the report
      --language stringArray                 Language filter (repeatable): CAndCPlusPlus, CSharp, Dart, Go, Java, JavaScript, Kotlin, ObjectiveC, OneC, Perl, Php, Python, Ruby, Scala, Solidity, Sql, Swift
      --level-high[=true|false]              Include high severity issues
      --level-low[=true|false]               Include low severity issues
      --level-medium[=true|false]            Include medium severity issues
      --level-potential[=true|false]         Include potential severity issues
      --localization string                  Report localization language: 'en' or 'ru' (default "en")
  -l, --log-path string                      Log file path
      --mode-entry-point[=true|false]        Include entry-point scan mode issues
      --mode-others[=true|false]             Include other scan mode issues
      --mode-public-methods[=true|false]     Include public-methods scan mode issues
      --mode-root-function[=true|false]      Include root-function scan mode issues
      --mode-taint[=true|false]              Include taint scan mode issues (AIE ≥ 6.5)
      --non-conditional[=true|false]         Include non-conditional issues
      --non-suppressed[=true|false]          Include non-suppressed issues
      --only-favorite[=true|false]           Include only favorite issues
  -o, --output string                        Output file path
  -p, --project-id string                    Project id (overrides context)
      --scan-module stringArray              Scan module filter (repeatable): StaticCodeAnalysis, PatternMatching, Components, SoftwareCompositionAnalysis, Configuration, MaliciousCodeDetection, SecretDetection, BlackBox, RaceConditionDetection, Asint
      --second-level[=true|false]            Include second-level issues
      --status-confirmed[=true|false]        Include confirmed issues
      --status-confirmed-auto[=true|false]   Include auto-confirmed issues
      --status-rejected[=true|false]         Include rejected issues
      --status-undefined[=true|false]        Include issues with undefined confirmation status
      --suppressed[=true|false]              Include suppressed issues
      --suspected[=true|false]               Include suspected issues
      --tls-skip[=true|false]                Skip TLS certificate verification
  -t, --token string                         AI server access token (overrides context)
      --type stringArray                     Vulnerability type filter (repeatable)
  -u, --uri string                           AI server URI (overrides context)
  -v, --verbose[=true|false]                 Verbose output (operational details)
```

### SEE ALSO

* [aictl get scan report with-filters](aictl_get_scan_report_with-filters.md)	 - Get scan report with vulnerability filters

