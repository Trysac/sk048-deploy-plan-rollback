package deployplanrollback_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Trysac/sk048-deploy-plan-rollback"
)

func copyFixtureToTemp(t *testing.T, fixtureRel string) string {
	t.Helper()
	src := filepath.Join("testdata", "fixtures", fixtureRel)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("failed to read fixture %s: %v", src, err)
	}
	tmpDir := t.TempDir()
	base := filepath.Base(fixtureRel)
	base = strings.TrimSuffix(base, ".txt")
	dst := filepath.Join(tmpDir, base)
	if err := os.WriteFile(dst, data, 0600); err != nil {
		t.Fatalf("failed to write temp fixture %s: %v", dst, err)
	}
	return dst
}

func TestRuleFixturesPositiveAndNegative(t *testing.T) {
	tests := []struct {
		name      string
		fixture   string
		wantValid bool
		wantRule  string
		wantExit  int
	}{
		{
			name:      "R01 positive: explicit rollback criteria",
			fixture:   "r01_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R01 negative: missing rollback section",
			fixture:   "r01_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR01,
			wantExit:  1,
		},
		{
			name:      "R02 positive: gates have metric and threshold",
			fixture:   "r02_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R02 negative: gate missing threshold",
			fixture:   "r02_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR02,
			wantExit:  1,
		},
		{
			name:      "R03 positive: canary jumps <= 50%",
			fixture:   "r03_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R03 negative: canary jump 10% to 80%",
			fixture:   "r03_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR03,
			wantExit:  1,
		},
		{
			name:      "R04 positive: all steps have bake time",
			fixture:   "r04_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R04 negative: step missing bake time",
			fixture:   "r04_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR04,
			wantExit:  1,
		},
		{
			name:      "R05 positive: drop column with expand-contract",
			fixture:   "r05_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R05 negative: drop column without expand-contract",
			fixture:   "r05_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR05,
			wantExit:  1,
		},
		{
			name:      "R06 positive: bluegreen with reverse_switchback",
			fixture:   "r06_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R06 negative: bluegreen without reverse_switchback",
			fixture:   "r06_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR06,
			wantExit:  1,
		},
		{
			name:      "R07 positive: owner and channel present",
			fixture:   "r07_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R07 negative: missing owner and channel",
			fixture:   "r07_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR07,
			wantExit:  1,
		},
		{
			name:      "R08 positive: strictly increasing traffic steps",
			fixture:   "r08_pass.yaml",
			wantValid: true,
			wantExit:  0,
		},
		{
			name:      "R08 negative: decreasing traffic steps",
			fixture:   "r08_fail.yaml",
			wantValid: false,
			wantRule:  deployplanrollback.RuleR08,
			wantExit:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fpath := copyFixtureToTemp(t, tt.fixture)

			var outJSON1, errBuf1 bytes.Buffer
			code1 := deployplanrollback.RunCLI([]string{"validate", fpath, "--format", "json"}, &outJSON1, &errBuf1)
			if code1 != tt.wantExit {
				t.Fatalf("RunCLI json exit = %d, want %d (stderr: %s, stdout: %s)", code1, tt.wantExit, errBuf1.String(), outJSON1.String())
			}

			// Verify byte-identical output across 2 runs
			var outJSON2, errBuf2 bytes.Buffer
			code2 := deployplanrollback.RunCLI([]string{"validate", "--format", "json", fpath}, &outJSON2, &errBuf2)
			if code2 != tt.wantExit {
				t.Fatalf("RunCLI second run exit = %d, want %d", code2, tt.wantExit)
			}
			if outJSON1.String() != outJSON2.String() {
				t.Fatalf("JSON output not deterministic across 2 runs:\nrun1: %s\nrun2: %s", outJSON1.String(), outJSON2.String())
			}

			// Also test --format md
			var outMD1, outMD2 bytes.Buffer
			codeMD1 := deployplanrollback.RunCLI([]string{"validate", fpath, "--format", "md"}, &outMD1, &errBuf1)
			codeMD2 := deployplanrollback.RunCLI([]string{"validate", fpath, "--format", "md"}, &outMD2, &errBuf2)
			if codeMD1 != tt.wantExit || codeMD2 != tt.wantExit {
				t.Fatalf("MD exit codes = %d, %d; want %d", codeMD1, codeMD2, tt.wantExit)
			}
			if outMD1.String() != outMD2.String() {
				t.Fatalf("MD output not deterministic across 2 runs")
			}

			if !tt.wantValid {
				if !strings.Contains(outJSON1.String(), tt.wantRule) {
					t.Fatalf("expected JSON output to contain rule %s, got:\n%s", tt.wantRule, outJSON1.String())
				}
				if !strings.Contains(outMD1.String(), tt.wantRule) {
					t.Fatalf("expected MD output to contain rule %s, got:\n%s", tt.wantRule, outMD1.String())
				}
			}
		})
	}
}

func TestBrokenYAMLAndUsageErrors(t *testing.T) {
	fpath := copyFixtureToTemp(t, "broken.yaml")
	var stdout, stderr bytes.Buffer
	code := deployplanrollback.RunCLI([]string{"validate", fpath}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("broken YAML exit code = %d, want 2", code)
	}

	// Missing args
	code = deployplanrollback.RunCLI(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("nil args exit code = %d, want 2", code)
	}

	// Unknown command
	code = deployplanrollback.RunCLI([]string{"unknown-cmd"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("unknown command exit code = %d, want 2", code)
	}

	// Invalid format flag
	code = deployplanrollback.RunCLI([]string{"validate", fpath, "--format", "xml"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("invalid format exit code = %d, want 2", code)
	}

	// Non-existent file
	code = deployplanrollback.RunCLI([]string{"validate", filepath.Join(t.TempDir(), "missing.yaml")}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("missing file exit code = %d, want 2", code)
	}

	// Help command
	stdout.Reset()
	code = deployplanrollback.RunCLI([]string{"--help"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "deployplan init") {
		t.Fatalf("help exit = %d, out = %s", code, stdout.String())
	}
}

func TestInitValidateAndRenderEndToEnd(t *testing.T) {
	strategies := []string{"canary", "bluegreen"}
	for _, strat := range strategies {
		t.Run(strat, func(t *testing.T) {
			tmpFile := filepath.Join(t.TempDir(), "deploy-plan.yaml")
			var stdout, stderr bytes.Buffer
			code := deployplanrollback.RunCLI([]string{"init", "--strategy", strat, "--service", "checkout-api", "--out", tmpFile}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("init failed with code %d: %s", code, stderr.String())
			}

			stdout.Reset()
			stderr.Reset()
			code = deployplanrollback.RunCLI([]string{"validate", tmpFile, "--format", "json"}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("generated %s plan failed validate (code %d): %s\n%s", strat, code, stderr.String(), stdout.String())
			}

			var renderOut1, renderOut2 bytes.Buffer
			code = deployplanrollback.RunCLI([]string{"render", tmpFile, "--format", "md"}, &renderOut1, &stderr)
			if code != 0 {
				t.Fatalf("render md failed with code %d: %s", code, stderr.String())
			}
			_ = deployplanrollback.RunCLI([]string{"render", tmpFile, "--format", "md"}, &renderOut2, &stderr)
			if renderOut1.String() != renderOut2.String() {
				t.Fatalf("render md output not deterministic")
			}
			if !strings.Contains(renderOut1.String(), "checkout-api") {
				t.Fatalf("rendered checklist missing service name: %s", renderOut1.String())
			}

			var renderJSON bytes.Buffer
			code = deployplanrollback.RunCLI([]string{"render", tmpFile, "--format", "json"}, &renderJSON, &stderr)
			if code != 0 || !strings.Contains(renderJSON.String(), "checkout-api") {
				t.Fatalf("render json failed with code %d: %s", code, stderr.String())
			}
		})
	}
}

func TestParseEdgeCasesAndErrors(t *testing.T) {
	// Oversized input
	big := bytes.Repeat([]byte("a"), deployplanrollback.MaxInputBytes+10)
	_, err := deployplanrollback.ParseYAML(big)
	if !errors.Is(err, deployplanrollback.ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}

	// Empty input
	_, err = deployplanrollback.ParseYAML([]byte("   \n  "))
	if !errors.Is(err, deployplanrollback.ErrInvalidYAML) {
		t.Fatalf("expected ErrInvalidYAML on empty input, got %v", err)
	}

	// Tab characters
	_, err = deployplanrollback.ParseYAML([]byte("service:\tcheckout\n"))
	if !errors.Is(err, deployplanrollback.ErrInvalidYAML) {
		t.Fatalf("expected ErrInvalidYAML on tab character, got %v", err)
	}

	// Flow YAML
	_, err = deployplanrollback.ParseYAML([]byte("{service: api}\n"))
	if !errors.Is(err, deployplanrollback.ErrInvalidYAML) {
		t.Fatalf("expected ErrInvalidYAML on flow YAML, got %v", err)
	}

	// Invalid traffic number
	_, err = deployplanrollback.ParseYAML([]byte("service: api\nsteps:\n  - traffic: fifty\n    bake: 5m\n"))
	if !errors.Is(err, deployplanrollback.ErrInvalidYAML) {
		t.Fatalf("expected ErrInvalidYAML on non-integer traffic, got %v", err)
	}

	// Invalid template args
	_, err = deployplanrollback.GenerateTemplate("canary", "")
	if !errors.Is(err, deployplanrollback.ErrInvalidArgs) {
		t.Fatalf("expected ErrInvalidArgs for empty service, got %v", err)
	}
	_, err = deployplanrollback.GenerateTemplate("recreate", "svc")
	if !errors.Is(err, deployplanrollback.ErrInvalidArgs) {
		t.Fatalf("expected ErrInvalidArgs for invalid strategy, got %v", err)
	}
	if err.Error() == "" {
		t.Fatalf("expected non-empty error string")
	}
}

func ExampleGenerateTemplate() {
	yamlText, _ := deployplanrollback.GenerateTemplate("canary", "payments-api")
	plan, _ := deployplanrollback.ParseYAML([]byte(yamlText))
	report := deployplanrollback.Validate(plan, "deploy-plan.yaml")
	fmt.Println(report.Service, report.Strategy, report.Valid, len(report.Findings))
	// Output:
	// payments-api canary true 0
}
