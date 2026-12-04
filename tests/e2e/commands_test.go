//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestLeafCommandsOutsideSmoke exercises implemented leaf commands that are not
// covered by run-pipeline.sh. Asserts exit 0 across configured AIE stands.
//
// Skipped (no safe happy-path without extra fixtures / version support):
//   - get scan report <custom-template> — needs a real template name on the server
//   - get scan sbom — source-project scans do not produce SBOM download artifacts
//   - get/update project settings — not on AIE 5.x
//   - get scan report json-v2 — AIE 6.1+ only
//   - get scan report xml — on AIE 6.1+ expect error (template removed)
func TestLeafCommandsOutsideSmoke(t *testing.T) {
	configPath, err := ConfigPath()
	if err != nil {
		t.Fatalf("config path: %v", err)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Skip("e2e: create tests/e2e/stands.local.yaml (task e2e-config)")
	}

	stands, err := LoadStands(configPath)
	if err != nil {
		t.Skipf("e2e: %v", err)
	}

	root, err := RepoRoot()
	require.NoError(t, err)

	aictlBin, err := ResolveAictlBin(root)
	require.NoError(t, err, "build aictl for e2e")
	t.Logf("using aictl binary: %s", aictlBin)

	fixturesDir := filepath.Join(root, "tests", "e2e", "fixtures")

	for _, standName := range OrderedStandNames(stands) {
		stand := stands[standName]

		t.Run("AIE_"+standName, func(t *testing.T) {
			t.Parallel()

			workDir := t.TempDir()
			xdgConfig := filepath.Join(workDir, "xdg-config")
			require.NoError(t, os.MkdirAll(xdgConfig, 0o755))
			env := []string{"XDG_CONFIG_HOME=" + xdgConfig}

			RequireStandServerVersion(t, aictlBin, stand, standName, env)

			aiprojVersion, err := stand.ResolveAiprojVersion(standName)
			require.NoError(t, err)

			projectName := fmt.Sprintf("aictl-e2e-leaf-%s-%s", standName, uuid.NewString())
			aiprojPath := filepath.Join(workDir, "aiproj.json")
			writePatchedAiproj(t, AiprojFixturePath(fixturesDir, aiprojVersion), aiprojPath, projectName)

			run := func(args ...string) string {
				return RunAictl(t, aictlBin, stand, env, args...)
			}

			projectID := run("create", "project", projectName, "--safe")
			assertUUID(t, projectID)
			t.Cleanup(func() {
				_, _ = runAictl(t, aictlBin, stand, env, "delete", "projects", projectID)
			})

			run("set", "project", "settings", "-p", projectID, "-f", aiprojPath)
			if isAIE64OrNewer(standName) {
				aiprojOut := filepath.Join(workDir, "aiproj-after-set.json")
				run("get", "project", "aiproj", "-p", projectID, "-o", aiprojOut)
				switch {
				case isAIE65(standName):
					AssertAiproj113Settings(t, aiprojOut)
				default:
					AssertAiproj112Settings(t, aiprojOut)
				}
			}
			branchID := run("create", "branch", "default", "-p", projectID, "--safe")
			assertUUID(t, branchID)
			run("update", "sources", filepath.Join(fixturesDir, "project"), "-p", projectID, "-b", branchID, "--update-languages")

			// stop: start a branch scan and stop it while still running.
			// Await the stopped scan before starting another — otherwise AIE may
			// still treat the branch as scheduled (SCAN_ALREADY_SCHEDULED flake).
			stopScanID := run("scan", "branch", branchID, "-p", projectID)
			assertUUID(t, stopScanID)
			run("scan", "stop", stopScanID)
			run("scan", "await", stopScanID, "-p", projectID)

			scanID := run("scan", "branch", branchID, "-p", projectID)
			assertUUID(t, scanID)
			run("scan", "await", scanID, "-p", projectID)

			reportsDir := filepath.Join(workDir, "reports")
			require.NoError(t, os.MkdirAll(reportsDir, 0o755))

			t.Run("ctx", func(t *testing.T) {
				RunAictlNoConn(t, aictlBin, env,
					"ctx", "set",
					"-u", stand.URL,
					"-t", stand.Token,
					"--tls-skip",
					"-p", projectID,
					"-b", branchID,
				)
				RunAictlNoConn(t, aictlBin, env, "ctx", "show")
				RunAictlNoConn(t, aictlBin, env, "ctx", "unset", "-p", "-b")
				RunAictlNoConn(t, aictlBin, env, "ctx", "clear", "-y")
			})

			commands := []struct {
				name string
				args []string
			}{
				{"get healthcheck", []string{"get", "healthcheck"}},
				{"get agents", []string{"get", "agents"}},
				{"get projects", []string{"get", "projects", regexpEscape(projectName)}},
				{"get project aiproj", []string{"get", "project", "aiproj", "-p", projectID}},
				{"get project policies", []string{"get", "project", "policies", "-p", projectID}},
				{"get project policy-check", []string{"get", "project", "policy-check", "-p", projectID}},
				{"get project exclusions", []string{"get", "project", "exclusions", "-p", projectID}},
				{"get branches", []string{"get", "branches", "-p", projectID}},
				{"get branch", []string{"get", "branch", branchID}},
				{"get scans", []string{"get", "scans", "-b", branchID}},
				{"get scan", []string{"get", "scan", scanID, "-p", projectID}},
				{"get scan aiproj", []string{"get", "scan", "aiproj", scanID, "-p", projectID}},
				{"get scan logs", []string{"get", "scan", "logs", scanID, "-p", projectID, "-o", filepath.Join(reportsDir, "logs.txt")}},
				{"get scan errors", []string{"get", "scan", "errors", scanID, "-p", projectID}},
				// get scan sbom omitted: fixture ScanModules is StaticCodeAnalysis only → "sbom not found"
				{"get scan stage", []string{"get", "scan", "stage", scanID, "-p", projectID}},
				{"get scan stage --fail-on-scan-failed", []string{"get", "scan", "stage", scanID, "-p", projectID, "--fail-on-scan-failed"}},
				{"get scan statistic", []string{"get", "scan", "statistic", scanID, "-p", projectID}},
				{"get scan statistic --with-triage", []string{"get", "scan", "statistic", scanID, "-p", projectID, "--with-triage"}},
				{"get scan statistic --json --with-triage", []string{"get", "scan", "statistic", scanID, "-p", projectID, "--json", "--with-triage"}},
				{"get queue", []string{"get", "queue"}},
				{"get queue -p", []string{"get", "queue", "-p", projectID}},
				{"get scanning", []string{"get", "scanning"}},
				{"get scanning -p", []string{"get", "scanning", "-p", projectID}},
				{"get report-templates", []string{"get", "report-templates", "--localization", "en"}},

				{"scan check-policies", []string{"scan", "check-policies", scanID, "-p", projectID}},
				{"scan await --fail-on-scan-failed", []string{"scan", "await", scanID, "-p", projectID, "--fail-on-scan-failed"}},
			}

			// priority / preferred-agents / languages settings exist only on AIE 6.0+
			if !isAIE5x(standName) {
				commands = append(commands,
					struct {
						name string
						args []string
					}{"get project settings", []string{"get", "project", "settings", "-p", projectID}},
					struct {
						name string
						args []string
					}{"update project settings", []string{"update", "project", "settings", "-p", projectID, "--priority", "Medium"}},
					struct {
						name string
						args []string
					}{"update project languages", []string{"update", "project", "languages", "-p", projectID}},
				)
			}

			// SCA feeds packages API exists only on AIE 6.3+
			if isAIE63OrNewer(standName) {
				commands = append(commands,
					struct {
						name string
						args []string
					}{"get sca-feeds", []string{"get", "sca-feeds"}},
					struct {
						name string
						args []string
					}{"get sca-feeds --status current", []string{"get", "sca-feeds", "--status", "current"}},
				)
			}

			reportTypes := []string{
				"autocheck", "gitlab", "json", "markdown",
				"nist", "oud4", "owasp", "owaspm", "pcidss", "plain", "sans", "sarif", "xml",
			}
			// json-v2 CLI: native on 6.1–6.4; on 6.5+ maps to Json report
			if isAIE61OrNewer(standName) {
				reportTypes = append(reportTypes, "json-v2")
			}
			// XML template removed on AIE 6.1+
			xmlExpectError := isAIE61OrNewer(standName)
			for _, rt := range reportTypes {
				out := filepath.Join(reportsDir, rt+".out")
				commands = append(commands, struct {
					name string
					args []string
				}{
					name: "get scan report " + rt,
					args: []string{"get", "scan", "report", rt, scanID, "-p", projectID, "-o", out, "--localization", "en"},
				})
			}

			uiFilterFlags := uiLikeReportFilterFlags(standName)
			for _, rt := range reportTypes {
				out := filepath.Join(reportsDir, "filtered-"+rt+".out")
				args := []string{"get", "scan", "report", "with-filters", rt, scanID, "-p", projectID, "-o", out, "--localization", "en"}
				args = append(args, uiFilterFlags...)
				commands = append(commands, struct {
					name string
					args []string
				}{
					name: "get scan report with-filters " + rt,
					args: args,
				})
			}

			t.Run("get scan statistic --with-triage counts", func(t *testing.T) {
				rawAll := RunAictl(t, aictlBin, stand, env,
					"get", "scan", "statistic", scanID, "-p", projectID, "--json")
				rawTriaged := RunAictl(t, aictlBin, stand, env,
					"get", "scan", "statistic", scanID, "-p", projectID, "--json", "--with-triage")

				var all, triaged struct {
					Total          int32  `json:"total"`
					High           int32  `json:"high"`
					FullScanReason string `json:"fullScanReason"`
					ImportKind     string `json:"importKind"`
				}
				require.NoError(t, json.Unmarshal([]byte(rawAll), &all))
				require.NoError(t, json.Unmarshal([]byte(rawTriaged), &triaged))
				require.GreaterOrEqual(t, all.Total, triaged.Total)
				require.GreaterOrEqual(t, all.High, triaged.High)
				// fullScanReason / importKind are optional (empty for non-imported scans).
			})

			if isAIE65(standName) {
				t.Run("get scans shows full scan reason and import kind columns", func(t *testing.T) {
					out := RunAictl(t, aictlBin, stand, env, "get", "scans", "-b", branchID)
					require.Contains(t, out, "FULL_SCAN_REASON")
					require.Contains(t, out, "IMPORT_KIND")
				})

				t.Run("get scan report with-filters --mode-taint", func(t *testing.T) {
					RunAictl(t, aictlBin, stand, env,
						"get", "scan", "report", "with-filters", "sarif", scanID, "-p", projectID,
						"-o", filepath.Join(reportsDir, "mode-taint.sarif"),
						"--localization", "en",
						"--mode-taint",
					)
				})
			}

			for _, c := range commands {
				c := c
				t.Run(c.name, func(t *testing.T) {
					if xmlExpectError && isXmlReportCommand(c.args) {
						_, err := runAictl(t, aictlBin, stand, env, c.args...)
						require.Error(t, err)
						return
					}
					RunAictl(t, aictlBin, stand, env, c.args...)
				})
			}

			t.Run("get scan report with-filters without filters", func(t *testing.T) {
				_, err := runAictl(t, aictlBin, stand, env,
					"get", "scan", "report", "with-filters", "sarif", scanID, "-p", projectID,
					"-o", filepath.Join(reportsDir, "no-filters.sarif"), "--localization", "en")
				require.Error(t, err)
			})

			if isAIE5x(standName) {
				t.Run("get scan report with-filters unsupported SecretDetection on 5.x", func(t *testing.T) {
					args := []string{
						"get", "scan", "report", "with-filters", "sarif", scanID, "-p", projectID,
						"-o", filepath.Join(reportsDir, "secret-detection-5x.sarif"),
						"--localization", "en",
						"--level-high",
						"--scan-module", "SecretDetection",
					}
					_, err := runAictl(t, aictlBin, stand, env, args...)
					require.Error(t, err)
				})
			}

			if standName == standOrder63 {
				t.Run("get scan report with-filters unsupported RaceConditionDetection on 6.3", func(t *testing.T) {
					args := []string{
						"get", "scan", "report", "with-filters", "sarif", scanID, "-p", projectID,
						"-o", filepath.Join(reportsDir, "race-6.3.sarif"),
						"--localization", "en",
						"--level-high",
						"--scan-module", "RaceConditionDetection",
					}
					_, err := runAictl(t, aictlBin, stand, env, args...)
					require.Error(t, err)
				})
				t.Run("get scan report with-filters unsupported Asint on 6.3", func(t *testing.T) {
					args := []string{
						"get", "scan", "report", "with-filters", "sarif", scanID, "-p", projectID,
						"-o", filepath.Join(reportsDir, "asint-6.3.sarif"),
						"--localization", "en",
						"--level-high",
						"--scan-module", "Asint",
					}
					_, err := runAictl(t, aictlBin, stand, env, args...)
					require.Error(t, err)
				})
			}

			t.Run("set project policy-check", func(t *testing.T) {
				before := strings.TrimSpace(RunAictl(t, aictlBin, stand, env,
					"get", "project", "policy-check", "-p", projectID))
				require.Contains(t, []string{"true", "false"}, before)

				want := "true"
				if before == "true" {
					want = "false"
				}

				RunAictl(t, aictlBin, stand, env,
					"set", "project", "policy-check", want, "-p", projectID)

				after := strings.TrimSpace(RunAictl(t, aictlBin, stand, env,
					"get", "project", "policy-check", "-p", projectID))
				require.Equal(t, want, after)

				// restore original so later policy checks stay predictable
				RunAictl(t, aictlBin, stand, env,
					"set", "project", "policy-check", before, "-p", projectID)
				restored := strings.TrimSpace(RunAictl(t, aictlBin, stand, env,
					"get", "project", "policy-check", "-p", projectID))
				require.Equal(t, before, restored)
			})

			t.Run("set project policies", func(t *testing.T) {
				// API: securityPolicies is a JSON *string* (not an array).
				policiesPath := filepath.Join(workDir, "policies.json")
				require.NoError(t, os.WriteFile(policiesPath, []byte(
					`{"checkSecurityPoliciesAccordance":false,"securityPolicies":"[]"}`,
				), 0o644))
				RunAictl(t, aictlBin, stand, env, "set", "project", "policies", "-p", projectID, "-f", policiesPath)

				check := strings.TrimSpace(RunAictl(t, aictlBin, stand, env,
					"get", "project", "policy-check", "-p", projectID))
				require.Equal(t, "false", check)

				// Array input must preserve current policy-check (set true, then array set).
				RunAictl(t, aictlBin, stand, env,
					"set", "project", "policy-check", "true", "-p", projectID)
				arrayPath := filepath.Join(workDir, "policies-array.json")
				require.NoError(t, os.WriteFile(arrayPath, []byte(`[]`), 0o644))
				RunAictl(t, aictlBin, stand, env, "set", "project", "policies", "-p", projectID, "-f", arrayPath)
				preserved := strings.TrimSpace(RunAictl(t, aictlBin, stand, env,
					"get", "project", "policy-check", "-p", projectID))
				require.Equal(t, "true", preserved)
			})

			t.Run("set project exclusions", func(t *testing.T) {
				exclusionsPath := filepath.Join(workDir, "exclusions.gitignore")
				require.NoError(t, os.WriteFile(exclusionsPath, []byte("*.log\nnode_modules/\n"), 0o644))
				RunAictl(t, aictlBin, stand, env, "set", "project", "exclusions", "-p", projectID, "-f", exclusionsPath)
				out := RunAictl(t, aictlBin, stand, env, "get", "project", "exclusions", "-p", projectID)
				require.Contains(t, out, "*.log")
			})

			t.Run("update sources --temp-dir", func(t *testing.T) {
				tempDir := filepath.Join(workDir, "zip-temp")
				require.NoError(t, os.MkdirAll(tempDir, 0o755))
				RunAictl(t, aictlBin, stand, env,
					"update", "sources", filepath.Join(fixturesDir, "project"),
					"-p", projectID, "-b", branchID, "--temp-dir", tempDir, "--update-languages")
			})

			t.Run("scan check-policies --fail-on-policies-rejected", func(t *testing.T) {
				state := RunAictl(t, aictlBin, stand, env, "scan", "check-policies", scanID, "-p", projectID)
				if strings.TrimSpace(state) == "Rejected" {
					t.Skip("PolicyState is Rejected; --fail-on-policies-rejected would exit 1")
				}
				RunAictl(t, aictlBin, stand, env,
					"scan", "check-policies", scanID, "-p", projectID, "--fail-on-policies-rejected")
			})

			// start project last: exit 0 only (stop/await may hit SCAN*_NOT_FOUND on some AIE).
			t.Run("scan project", func(t *testing.T) {
				projectScanID := RunAictl(t, aictlBin, stand, env, "scan", "project", projectID)
				assertUUID(t, projectScanID)
			})
		})
	}
}

func writePatchedAiproj(t *testing.T, src, dst, projectName string) {
	t.Helper()

	data, err := os.ReadFile(src)
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, json.Unmarshal(data, &doc))
	doc["ProjectName"] = projectName

	out, err := json.Marshal(doc)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dst, out, 0o644))
}

// uiLikeReportFilterFlags returns UI-default-like filter flags for report with-filters e2e.
// SecretDetection / MaliciousCodeDetection are included only on AIE ≥ 6.0.
func uiLikeReportFilterFlags(standName string) []string {
	flags := []string{
		"--level-high", "--level-medium",
		"--status-undefined", "--status-confirmed", "--status-confirmed-auto",
		"--mode-entry-point", "--mode-root-function", "--mode-public-methods", "--mode-others",
		"--found-this-scan", "--found-prev-scan",
		"--conditional", "--non-conditional",
		"--non-suppressed",
		"--suspected", "--second-level",
		"--scan-module", "StaticCodeAnalysis",
		"--scan-module", "PatternMatching",
		"--scan-module", "Components",
		"--scan-module", "SoftwareCompositionAnalysis",
		"--scan-module", "Configuration",
		"--scan-module", "BlackBox",
	}
	if !isAIE5x(standName) {
		flags = append(flags,
			"--scan-module", "MaliciousCodeDetection",
			"--scan-module", "SecretDetection",
		)
	}
	// RaceConditionDetection / Asint exist on AIE ≥ 6.4 (aiproj 1.12+)
	if isAIE64OrNewer(standName) {
		flags = append(flags,
			"--scan-module", "RaceConditionDetection",
			"--scan-module", "Asint",
		)
	}
	// mode-taint filter exists on AIE ≥ 6.5
	if isAIE65(standName) {
		flags = append(flags, "--mode-taint")
	}
	return flags
}

// isXmlReportCommand reports whether args are get scan report [with-filters] xml …
func isXmlReportCommand(args []string) bool {
	if len(args) < 4 {
		return false
	}
	if args[0] != "get" || args[1] != "scan" || args[2] != "report" {
		return false
	}
	if args[3] == "xml" {
		return true
	}
	return len(args) >= 5 && args[3] == "with-filters" && args[4] == "xml"
}

func regexpEscape(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`.`, `\.`,
		`+`, `\+`,
		`*`, `\*`,
		`?`, `\?`,
		`(`, `\(`,
		`)`, `\)`,
		`[`, `\[`,
		`]`, `\]`,
		`{`, `\{`,
		`}`, `\}`,
		`|`, `\|`,
		`^`, `\^`,
		`$`, `\$`,
	)

	return replacer.Replace(s)
}
