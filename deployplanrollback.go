package deployplanrollback

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// MaxInputBytes is the maximum allowed size for an input deployment plan file.
const MaxInputBytes = 1024 * 1024

// ErrorCode identifies a machine-readable error class.
type ErrorCode string

const (
	// ErrCodeInvalidInput indicates missing or invalid parameters.
	ErrCodeInvalidInput ErrorCode = "INVALID_INPUT"
	// ErrCodeInputTooLarge indicates the plan exceeds MaxInputBytes.
	ErrCodeInputTooLarge ErrorCode = "INPUT_TOO_LARGE"
	// ErrCodeParseYAML indicates malformed YAML syntax or structure.
	ErrCodeParseYAML ErrorCode = "PARSE_YAML_ERROR"
	// ErrCodeIO indicates a filesystem read or write error.
	ErrCodeIO ErrorCode = "IO_ERROR"
)

// PlanError is the typed error returned by all library operations.
type PlanError struct {
	Code    ErrorCode
	Message string
	Line    int
}

func (e *PlanError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s (line %d): %s", e.Code, e.Line, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Sentinel errors for errors.Is checks.
var (
	ErrInputTooLarge = &PlanError{Code: ErrCodeInputTooLarge, Message: "input exceeds maximum allowed size"}
	ErrInvalidYAML   = &PlanError{Code: ErrCodeParseYAML, Message: "invalid YAML syntax"}
	ErrInvalidArgs   = &PlanError{Code: ErrCodeInvalidInput, Message: "invalid arguments"}
)

// Is checks if target matches the PlanError code.
func (e *PlanError) Is(target error) bool {
	t, ok := target.(*PlanError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Rule constants for SK048.
const (
	RuleR01 = "SK048-R01"
	RuleR02 = "SK048-R02"
	RuleR03 = "SK048-R03"
	RuleR04 = "SK048-R04"
	RuleR05 = "SK048-R05"
	RuleR06 = "SK048-R06"
	RuleR07 = "SK048-R07"
	RuleR08 = "SK048-R08"
)

// Step represents a progressive traffic step.
type Step struct {
	Name    string `json:"name,omitempty"`
	Traffic int    `json:"traffic"`
	Bake    string `json:"bake"`
	Line    int    `json:"-"`
	HasTraf bool   `json:"-"`
}

// Gate represents a metric verification gate.
type Gate struct {
	Name      string `json:"name,omitempty"`
	Metric    string `json:"metric"`
	Threshold string `json:"threshold"`
	Window    string `json:"window,omitempty"`
	Line      int    `json:"-"`
}

// Rollback represents explicit rollback criteria and actions.
type Rollback struct {
	Condition         string `json:"condition"`
	Threshold         string `json:"threshold"`
	Command           string `json:"command"`
	Owner             string `json:"owner,omitempty"`
	ReverseSwitchback string `json:"reverse_switchback,omitempty"`
	Line              int    `json:"-"`
	Present           bool   `json:"-"`
}

// Migration represents a database migration step.
type Migration struct {
	ID             string `json:"id"`
	Description    string `json:"description,omitempty"`
	Statement      string `json:"statement,omitempty"`
	Pattern        string `json:"pattern,omitempty"`
	BackwardCompat string `json:"backward_compatible,omitempty"`
	Line           int    `json:"-"`
}

// Plan represents a parsed deployment plan.
type Plan struct {
	Service     string      `json:"service"`
	Strategy    string      `json:"strategy"`
	Owner       string      `json:"owner"`
	Channel     string      `json:"channel"`
	Steps       []Step      `json:"steps"`
	Gates       []Gate      `json:"gates"`
	Rollback    Rollback    `json:"rollback"`
	Migrations  []Migration `json:"migrations,omitempty"`
	ServiceLine int         `json:"-"`
	StratLine   int         `json:"-"`
}

// Finding represents a single validation issue.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

// ValidationReport holds the result of validating a deployment plan.
type ValidationReport struct {
	File     string    `json:"file"`
	Service  string    `json:"service"`
	Strategy string    `json:"strategy"`
	Valid    bool      `json:"valid"`
	Findings []Finding `json:"findings"`
}

// GenerateTemplate produces a valid YAML deployment plan for the given strategy and service.
func GenerateTemplate(strategy, service string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(strategy))
	svc := strings.TrimSpace(service)
	if svc == "" {
		return "", &PlanError{Code: ErrCodeInvalidInput, Message: "service name is required"}
	}
	if s != "canary" && s != "bluegreen" && s != "blue-green" {
		return "", &PlanError{Code: ErrCodeInvalidInput, Message: "strategy must be canary or bluegreen"}
	}
	if s == "blue-green" {
		s = "bluegreen"
	}

	var buf strings.Builder
	buf.WriteString(fmt.Sprintf("service: %s\n", svc))
	buf.WriteString(fmt.Sprintf("strategy: %s\n", s))
	buf.WriteString("owner: release-engineering\n")
	buf.WriteString("channel: \"#release-ops\"\n")
	buf.WriteString("steps:\n")
	if s == "canary" {
		buf.WriteString("  - name: canary-5\n    traffic: 5\n    bake: 10m\n")
		buf.WriteString("  - name: canary-25\n    traffic: 25\n    bake: 15m\n")
		buf.WriteString("  - name: canary-50\n    traffic: 50\n    bake: 15m\n")
		buf.WriteString("  - name: canary-100\n    traffic: 100\n    bake: 30m\n")
	} else {
		buf.WriteString("  - name: green-smoke-verify\n    traffic: 0\n    bake: 10m\n")
		buf.WriteString("  - name: green-canary-40\n    traffic: 40\n    bake: 15m\n")
		buf.WriteString("  - name: green-canary-80\n    traffic: 80\n    bake: 15m\n")
		buf.WriteString("  - name: green-cutover\n    traffic: 100\n    bake: 30m\n")
	}
	buf.WriteString("gates:\n")
	buf.WriteString("  - name: error-rate-slo\n    metric: http_requests_5xx_ratio\n    threshold: \"< 0.01\"\n    window: 5m\n")
	buf.WriteString("  - name: latency-p99\n    metric: http_request_duration_p99_ms\n    threshold: \"< 250\"\n    window: 5m\n")
	buf.WriteString("rollback:\n")
	buf.WriteString("  condition: \"http_requests_5xx_ratio >= 0.01 or http_request_duration_p99_ms >= 250 for 5m\"\n")
	buf.WriteString("  threshold: \"5xx >= 1% or p99 >= 250ms\"\n")
	if s == "bluegreen" {
		buf.WriteString(fmt.Sprintf("  command: \"kubectl patch svc %s -p '{\\\"spec\\\":{\\\"selector\\\":{\\\"slot\\\":\\\"blue\\\"}}}'\"\n", svc))
		buf.WriteString("  owner: release-engineering\n")
		buf.WriteString("  reverse_switchback: \"Keep blue environment scaled and warm for 60m; route selector back to slot=blue immediately on trigger\"\n")
	} else {
		buf.WriteString(fmt.Sprintf("  command: \"kubectl rollout undo deployment/%s\"\n", svc))
		buf.WriteString("  owner: release-engineering\n")
	}
	buf.WriteString("migrations:\n")
	buf.WriteString("  - id: 001_expand_schema\n    description: \"Add nullable column in expand phase\"\n    statement: \"ALTER TABLE orders ADD COLUMN status_v2 VARCHAR(32) NULL\"\n    pattern: expand-contract\n    backward_compatible: \"true\"\n")
	return buf.String(), nil
}

// ParseYAML parses a deployment plan from raw YAML bytes.
func ParseYAML(data []byte) (*Plan, error) {
	if len(data) > MaxInputBytes {
		return nil, ErrInputTooLarge
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, &PlanError{Code: ErrCodeParseYAML, Message: "empty YAML document", Line: 1}
	}

	lines := strings.Split(string(data), "\n")
	plan := &Plan{
		ServiceLine: 1,
		StratLine:   1,
	}

	section := ""
	inListItem := false
	recognizedTopKey := false

	for idx, rawLine := range lines {
		lineNum := idx + 1
		line := strings.TrimRight(rawLine, "\r")
		if strings.Contains(line, "\t") {
			return nil, &PlanError{Code: ErrCodeParseYAML, Message: "tabs are not allowed in YAML indentation", Line: lineNum}
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" {
			continue
		}
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return nil, &PlanError{Code: ErrCodeParseYAML, Message: "flow-style YAML is not supported; use block YAML", Line: lineNum}
		}

		indent := len(line) - len(strings.TrimLeft(line, " "))
		clean := stripComment(trimmed)
		if clean == "" {
			continue
		}

		if indent == 0 {
			inListItem = false
			k, v, ok := splitKeyVal(clean)
			if !ok {
				return nil, &PlanError{Code: ErrCodeParseYAML, Message: fmt.Sprintf("expected key: value at top level, got %s", truncate(clean, 60)), Line: lineNum}
			}
			switch k {
			case "service":
				plan.Service = unquote(v)
				plan.ServiceLine = lineNum
				section = ""
				recognizedTopKey = true
			case "strategy":
				plan.Strategy = strings.ToLower(unquote(v))
				plan.StratLine = lineNum
				section = ""
				recognizedTopKey = true
			case "owner":
				plan.Owner = unquote(v)
				section = ""
				recognizedTopKey = true
			case "channel":
				plan.Channel = unquote(v)
				section = ""
				recognizedTopKey = true
			case "steps":
				section = "steps"
				recognizedTopKey = true
				if v == "[]" {
					section = ""
				} else if v != "" {
					return nil, &PlanError{Code: ErrCodeParseYAML, Message: "steps must be a block sequence", Line: lineNum}
				}
			case "gates":
				section = "gates"
				recognizedTopKey = true
				if v == "[]" {
					section = ""
				} else if v != "" {
					return nil, &PlanError{Code: ErrCodeParseYAML, Message: "gates must be a block sequence", Line: lineNum}
				}
			case "rollback":
				section = "rollback"
				plan.Rollback.Present = true
				plan.Rollback.Line = lineNum
				recognizedTopKey = true
				if v == "{}" || v == "null" || v == "~" {
					section = ""
				} else if v != "" {
					return nil, &PlanError{Code: ErrCodeParseYAML, Message: "rollback must be a mapping", Line: lineNum}
				}
			case "migrations":
				section = "migrations"
				recognizedTopKey = true
				if v == "[]" {
					section = ""
				} else if v != "" {
					return nil, &PlanError{Code: ErrCodeParseYAML, Message: "migrations must be a block sequence", Line: lineNum}
				}
			default:
				section = "other"
			}
			continue
		}

		if section == "" {
			return nil, &PlanError{Code: ErrCodeParseYAML, Message: "unexpected indentation outside block section", Line: lineNum}
		}
		if section == "other" {
			continue
		}

		if section == "rollback" {
			if strings.HasPrefix(clean, "-") {
				return nil, &PlanError{Code: ErrCodeParseYAML, Message: "rollback section must be key-value pairs, not a list", Line: lineNum}
			}
			k, v, ok := splitKeyVal(clean)
			if !ok {
				return nil, &PlanError{Code: ErrCodeParseYAML, Message: "invalid key-value in rollback section", Line: lineNum}
			}
			applyRollbackField(&plan.Rollback, k, unquote(v))
			continue
		}

		// List sections: steps, gates, migrations
		if strings.HasPrefix(clean, "-") {
			inListItem = true
			rest := strings.TrimSpace(strings.TrimPrefix(clean, "-"))
			switch section {
			case "steps":
				plan.Steps = append(plan.Steps, Step{Line: lineNum})
				if rest != "" {
					k, v, ok := splitKeyVal(rest)
					if !ok {
						return nil, &PlanError{Code: ErrCodeParseYAML, Message: "invalid step field", Line: lineNum}
					}
					if err := applyStepField(&plan.Steps[len(plan.Steps)-1], k, unquote(v), lineNum); err != nil {
						return nil, err
					}
				}
			case "gates":
				plan.Gates = append(plan.Gates, Gate{Line: lineNum})
				if rest != "" {
					k, v, ok := splitKeyVal(rest)
					if !ok {
						return nil, &PlanError{Code: ErrCodeParseYAML, Message: "invalid gate field", Line: lineNum}
					}
					applyGateField(&plan.Gates[len(plan.Gates)-1], k, unquote(v))
				}
			case "migrations":
				plan.Migrations = append(plan.Migrations, Migration{Line: lineNum})
				if rest != "" {
					k, v, ok := splitKeyVal(rest)
					if !ok {
						return nil, &PlanError{Code: ErrCodeParseYAML, Message: "invalid migration field", Line: lineNum}
					}
					applyMigrationField(&plan.Migrations[len(plan.Migrations)-1], k, unquote(v))
				}
			}
			continue
		}

		if !inListItem {
			return nil, &PlanError{Code: ErrCodeParseYAML, Message: fmt.Sprintf("expected list item '-' in %s section", section), Line: lineNum}
		}

		k, v, ok := splitKeyVal(clean)
		if !ok {
			return nil, &PlanError{Code: ErrCodeParseYAML, Message: fmt.Sprintf("invalid mapping inside %s item", section), Line: lineNum}
		}
		switch section {
		case "steps":
			if err := applyStepField(&plan.Steps[len(plan.Steps)-1], k, unquote(v), lineNum); err != nil {
				return nil, err
			}
		case "gates":
			applyGateField(&plan.Gates[len(plan.Gates)-1], k, unquote(v))
		case "migrations":
			applyMigrationField(&plan.Migrations[len(plan.Migrations)-1], k, unquote(v))
		}
	}

	if !recognizedTopKey {
		return nil, &PlanError{Code: ErrCodeParseYAML, Message: "document does not contain any deployment plan keys", Line: 1}
	}

	return plan, nil
}

func applyRollbackField(r *Rollback, k, v string) {
	switch k {
	case "condition":
		r.Condition = v
	case "threshold":
		r.Threshold = v
	case "command":
		r.Command = v
	case "owner":
		r.Owner = v
	case "reverse_switchback", "switchback":
		r.ReverseSwitchback = v
	}
}

func applyStepField(s *Step, k, v string, lineNum int) error {
	switch k {
	case "name":
		s.Name = v
	case "traffic", "weight":
		cities := strings.TrimSuffix(strings.TrimSpace(v), "%")
		n, err := strconv.Atoi(cities)
		if err != nil {
			return &PlanError{Code: ErrCodeParseYAML, Message: fmt.Sprintf("invalid integer traffic percentage %q", truncate(v, 30)), Line: lineNum}
		}
		s.Traffic = n
		s.HasTraf = true
	case "bake", "bake_time", "observation_time":
		s.Bake = v
	}
	return nil
}

func applyGateField(g *Gate, k, v string) {
	switch k {
	case "name":
		g.Name = v
	case "metric":
		g.Metric = v
	case "threshold":
		g.Threshold = v
	case "window":
		g.Window = v
	}
}

func applyMigrationField(m *Migration, k, v string) {
	switch k {
	case "id", "name":
		m.ID = v
	case "description":
		m.Description = v
	case "statement", "sql", "action":
		m.Statement = v
	case "pattern":
		m.Pattern = strings.ToLower(v)
	case "backward_compatible":
		m.BackwardCompat = strings.ToLower(v)
	}
}

// Validate checks a parsed Plan against rules SK048-R01 through SK048-R08.
func Validate(plan *Plan, filename string) ValidationReport {
	if filename == "" {
		filename = "deploy-plan.yaml"
	}
	var findings []Finding
	strategy := strings.ToLower(strings.TrimSpace(plan.Strategy))
	if strategy == "blue-green" {
		strategy = "bluegreen"
	}

	// SK048-R01: Missing or incomplete rollback criteria.
	if !plan.Rollback.Present || strings.TrimSpace(plan.Rollback.Condition) == "" || strings.TrimSpace(plan.Rollback.Threshold) == "" || strings.TrimSpace(plan.Rollback.Command) == "" {
		line := plan.Rollback.Line
		if line == 0 {
			line = 1
		}
		findings = append(findings, Finding{
			Rule:     RuleR01,
			Severity: "error",
			File:     filename,
			Line:     line,
			Message:  "deployment plan is missing explicit rollback criteria (requires condition, threshold, and command)",
		})
	}

	// SK048-R02: Gate missing metric or threshold (or no gates defined).
	if len(plan.Gates) == 0 {
		findings = append(findings, Finding{
			Rule:     RuleR02,
			Severity: "error",
			File:     filename,
			Line:     1,
			Message:  "deployment plan has no metric gates defined",
		})
	} else {
		for idx, g := range plan.Gates {
			if strings.TrimSpace(g.Metric) == "" || strings.TrimSpace(g.Threshold) == "" {
				line := g.Line
				if line == 0 {
					line = 1
				}
				findings = append(findings, Finding{
					Rule:     RuleR02,
					Severity: "error",
					File:     filename,
					Line:     line,
					Message:  fmt.Sprintf("gate #%d is missing a metric name or approval threshold", idx+1),
				})
			}
		}
	}

	// SK048-R03: Canary traffic jump greater than 50%.
	if strategy == "canary" && len(plan.Steps) > 0 {
		prev := 0
		for idx, s := range plan.Steps {
			jump := s.Traffic - prev
			if jump > 50 {
				line := s.Line
				if line == 0 {
					line = 1
				}
				findings = append(findings, Finding{
					Rule:     RuleR03,
					Severity: "error",
					File:     filename,
					Line:     line,
					Message:  fmt.Sprintf("canary step #%d increases traffic from %d%% to %d%% (+%d%%), exceeding the 50%% maximum jump", idx+1, prev, s.Traffic, jump),
				})
			}
			prev = s.Traffic
		}
	}

	// SK048-R04: Missing observation / bake time in steps.
	if len(plan.Steps) == 0 {
		findings = append(findings, Finding{
			Rule:     RuleR04,
			Severity: "error",
			File:     filename,
			Line:     1,
			Message:  "deployment plan has no steps with bake/observation time defined",
		})
	} else {
		for idx, s := range plan.Steps {
			if !isPositiveDuration(s.Bake) {
				line := s.Line
				if line == 0 {
					line = 1
				}
				findings = append(findings, Finding{
					Rule:     RuleR04,
					Severity: "error",
					File:     filename,
					Line:     line,
					Message:  fmt.Sprintf("step #%d (%d%% traffic) is missing a positive bake/observation duration", idx+1, s.Traffic),
				})
			}
		}
	}

	// SK048-R05: Backward-incompatible database migration without expand/contract pattern.
	for idx, m := range plan.Migrations {
		if isDestructiveMigration(m) && !hasExpandContract(m) {
			line := m.Line
			if line == 0 {
				line = 1
			}
			id := m.ID
			if id == "" {
				id = fmt.Sprintf("#%d", idx+1)
			}
			findings = append(findings, Finding{
				Rule:     RuleR05,
				Severity: "error",
				File:     filename,
				Line:     line,
				Message:  fmt.Sprintf("migration %s performs a backward-incompatible schema change without an expand/contract pattern", id),
			})
		}
	}

	// SK048-R06: Blue/green deployment without a reverse switchback plan.
	if strategy == "bluegreen" {
		if strings.TrimSpace(plan.Rollback.ReverseSwitchback) == "" {
			line := plan.Rollback.Line
			if line == 0 {
				line = plan.StratLine
			}
			findings = append(findings, Finding{
				Rule:     RuleR06,
				Severity: "error",
				File:     filename,
				Line:     line,
				Message:  "blue/green plan is missing rollback.reverse_switchback instructions to keep the previous slot warm and switch traffic back",
			})
		}
	}

	// SK048-R07: Missing owner or communication channel.
	owner := strings.TrimSpace(plan.Owner)
	if owner == "" {
		owner = strings.TrimSpace(plan.Rollback.Owner)
	}
	if owner == "" || strings.TrimSpace(plan.Channel) == "" {
		findings = append(findings, Finding{
			Rule:     RuleR07,
			Severity: "error",
			File:     filename,
			Line:     plan.ServiceLine,
			Message:  "deployment plan is missing an explicit responsible owner or communication channel",
		})
	}

	// SK048-R08: Non-monotonic traffic steps.
	if len(plan.Steps) > 1 {
		for i := 1; i < len(plan.Steps); i++ {
			prev := plan.Steps[i-1].Traffic
			curr := plan.Steps[i].Traffic
			if curr <= prev {
				line := plan.Steps[i].Line
				if line == 0 {
					line = 1
				}
				findings = append(findings, Finding{
					Rule:     RuleR08,
					Severity: "error",
					File:     filename,
					Line:     line,
					Message:  fmt.Sprintf("traffic steps are not strictly increasing: step #%d (%d%%) followed by step #%d (%d%%)", i, prev, i+1, curr),
				})
			}
		}
	}

	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Rule != findings[j].Rule {
			return findings[i].Rule < findings[j].Rule
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Message < findings[j].Message
	})

	if findings == nil {
		findings = []Finding{}
	}

	return ValidationReport{
		File:     filename,
		Service:  plan.Service,
		Strategy: strategy,
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

// FormatValidationJSON formats a ValidationReport as deterministic indented JSON.
func FormatValidationJSON(report ValidationReport) (string, error) {
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

// FormatValidationMarkdown formats a ValidationReport as deterministic Markdown.
func FormatValidationMarkdown(report ValidationReport) string {
	var buf strings.Builder
	status := "VALID"
	if !report.Valid {
		status = "INVALID"
	}
	buf.WriteString(fmt.Sprintf("# Deployment Plan Validation: %s\n\n", status))
	buf.WriteString(fmt.Sprintf("- **File**: `%s`\n", report.File))
	buf.WriteString(fmt.Sprintf("- **Service**: `%s`\n", report.Service))
	buf.WriteString(fmt.Sprintf("- **Strategy**: `%s`\n", report.Strategy))
	buf.WriteString(fmt.Sprintf("- **Findings**: %d\n\n", len(report.Findings)))
	if len(report.Findings) == 0 {
		buf.WriteString("No findings detected. All SK048 checks passed.\n")
		return buf.String()
	}
	buf.WriteString("| Rule | Severity | Line | Message |\n")
	buf.WriteString("|---|---|---|---|\n")
	for _, f := range report.Findings {
		buf.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s |\n", f.Rule, f.Severity, f.Line, f.Message))
	}
	return buf.String()
}

// RenderChecklist renders a deployment plan into a readable Markdown release checklist.
func RenderChecklist(plan *Plan) string {
	var buf strings.Builder
	svc := plan.Service
	if svc == "" {
		svc = "unknown-service"
	}
	strat := plan.Strategy
	if strat == "" {
		strat = "unspecified"
	}
	owner := plan.Owner
	if owner == "" {
		owner = plan.Rollback.Owner
	}
	if owner == "" {
		owner = "unassigned"
	}
	channel := plan.Channel
	if channel == "" {
		channel = "unassigned"
	}

	buf.WriteString(fmt.Sprintf("# Deployment Runbook & Rollback Checklist: `%s`\n\n", svc))
	buf.WriteString(fmt.Sprintf("- **Strategy**: `%s`\n", strat))
	buf.WriteString(fmt.Sprintf("- **Owner**: `%s`\n", owner))
	buf.WriteString(fmt.Sprintf("- **Channel**: `%s`\n\n", channel))

	buf.WriteString("## 1. Pre-flight & Database Migrations\n\n")
	buf.WriteString("- [ ] Announce release start in `" + channel + "`\n")
	if len(plan.Migrations) == 0 {
		buf.WriteString("- [ ] Confirm no schema migrations are required for this release\n\n")
	} else {
		for _, m := range plan.Migrations {
			pat := m.Pattern
			if pat == "" {
				pat = "standard"
			}
			buf.WriteString(fmt.Sprintf("- [ ] Execute migration `%s` (pattern: `%s`): %s\n", m.ID, pat, m.Statement))
		}
		buf.WriteString("\n")
	}

	buf.WriteString("## 2. Metric Gates (Must Pass at Every Step)\n\n")
	for _, g := range plan.Gates {
		win := g.Window
		if win == "" {
			win = "5m"
		}
		buf.WriteString(fmt.Sprintf("- [ ] **%s**: `%s` `%s` (window: `%s`)\n", nonEmpty(g.Name, g.Metric), g.Metric, g.Threshold, win))
	}
	buf.WriteString("\n")

	buf.WriteString("## 3. Progressive Traffic Steps\n\n")
	for idx, s := range plan.Steps {
		name := nonEmpty(s.Name, fmt.Sprintf("step-%d", idx+1))
		buf.WriteString(fmt.Sprintf("- [ ] **Step %d (`%s`)**: Shift traffic to **%d%%** and bake for **%s** while verifying all metric gates\n", idx+1, name, s.Traffic, s.Bake))
	}
	buf.WriteString("\n")

	buf.WriteString("## 4. Explicit Rollback Criteria & Procedure\n\n")
	buf.WriteString(fmt.Sprintf("- **Trigger Condition**: `%s`\n", plan.Rollback.Condition))
	buf.WriteString(fmt.Sprintf("- **Abort Threshold**: `%s`\n", plan.Rollback.Threshold))
	buf.WriteString(fmt.Sprintf("- **Rollback Command**: `%s`\n", plan.Rollback.Command))
	if plan.Rollback.ReverseSwitchback != "" {
		buf.WriteString(fmt.Sprintf("- **Reverse Switchback**: %s\n", plan.Rollback.ReverseSwitchback))
	}
	return buf.String()
}

// RunCLI executes the command-line interface and returns exit code 0, 1, or 2.
func RunCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	sub := args[0]
	switch sub {
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "render":
		return runRender(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n", truncate(sub, 40))
		printUsage(stderr)
		return 2
	}
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	strategy := fs.String("strategy", "canary", "deployment strategy (canary|bluegreen)")
	service := fs.String("service", "", "service name")
	outPath := fs.String("out", "", "optional output file path")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	tpl, err := GenerateTemplate(*strategy, *service)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(tpl), 0600); err != nil {
			fmt.Fprintf(stderr, "error: failed to write %s: %v\n", *outPath, err)
			return 2
		}
		fmt.Fprintf(stdout, "Wrote deployment plan template to %s\n", *outPath)
		return 0
	}
	fmt.Fprint(stdout, tpl)
	return 0
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "json", "output format (json|md)")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *format != "json" && *format != "md" {
		fmt.Fprintf(stderr, "error: --format must be json or md\n")
		return 2
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintf(stderr, "error: validate requires exactly one <plan.yaml> path\n")
		return 2
	}
	path := rest[0]
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: cannot read plan file: %v\n", err)
		return 2
	}
	plan, err := ParseYAML(data)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	report := Validate(plan, path)
	if *format == "md" {
		fmt.Fprint(stdout, FormatValidationMarkdown(report))
	} else {
		out, err := FormatValidationJSON(report)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		fmt.Fprint(stdout, out)
	}
	if !report.Valid {
		return 1
	}
	return 0
}

func runRender(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "md", "output format (md|json)")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *format != "md" && *format != "json" {
		fmt.Fprintf(stderr, "error: --format must be md or json\n")
		return 2
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintf(stderr, "error: render requires exactly one <plan.yaml> path\n")
		return 2
	}
	path := rest[0]
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: cannot read plan file: %v\n", err)
		return 2
	}
	plan, err := ParseYAML(data)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *format == "json" {
		b, err := json.MarshalIndent(plan, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	fmt.Fprint(stdout, RenderChecklist(plan))
	return 0
}

func reorderFlags(args []string) []string {
	var flags []string
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  deployplan init --strategy canary|bluegreen --service <name> [--out deploy-plan.yaml]")
	fmt.Fprintln(w, "  deployplan validate <plan.yaml> [--format json|md]")
	fmt.Fprintln(w, "  deployplan render <plan.yaml> [--format md|json]")
}

func splitKeyVal(s string) (string, string, bool) {
	idx := strings.IndexByte(s, ':')
	if idx <= 0 {
		return "", "", false
	}
	k := strings.TrimSpace(s[:idx])
	if strings.ContainsAny(k, " \t\"'") {
		return "", "", false
	}
	v := strings.TrimSpace(s[idx+1:])
	return k, v, true
}

func stripComment(s string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' && !inDouble {
			inSingle = !inSingle
		} else if c == '"' && !inSingle {
			inDouble = !inDouble
		} else if c == '#' && !inSingle && !inDouble {
			if i == 0 || s[i-1] == ' ' {
				return strings.TrimSpace(s[:i])
			}
		}
	}
	return strings.TrimSpace(s)
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			inner := s[1 : len(s)-1]
			inner = strings.ReplaceAll(inner, `\"`, `"`)
			return inner
		}
	}
	return s
}

func isPositiveDuration(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "0" || s == "0s" || s == "0m" || s == "0h" || s == "none" {
		return false
	}
	units := []string{"ms", "s", "m", "h"}
	for _, u := range units {
		if strings.HasSuffix(s, u) {
			numPart := strings.TrimSpace(strings.TrimSuffix(s, u))
			n, err := strconv.Atoi(numPart)
			return err == nil && n > 0
		}
	}
	return false
}

func isDestructiveMigration(m Migration) bool {
	if m.BackwardCompat == "false" || m.BackwardCompat == "no" {
		return true
	}
	combined := strings.ToUpper(m.Statement + " " + m.Description)
	destructiveTokens := []string{
		"DROP COLUMN",
		"DROP TABLE",
		"RENAME COLUMN",
		"RENAME TABLE",
		"ALTER COLUMN",
		"MODIFY COLUMN",
		"TRUNCATE",
		"NOT NULL",
	}
	for _, tok := range destructiveTokens {
		if strings.Contains(combined, tok) {
			return true
		}
	}
	return false
}

func hasExpandContract(m Migration) bool {
	p := strings.ToLower(strings.TrimSpace(m.Pattern))
	return p == "expand-contract" || p == "expand_contract" || p == "expand/contract" || p == "expand" || p == "contract"
}

func nonEmpty(a, fallback string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return fallback
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
