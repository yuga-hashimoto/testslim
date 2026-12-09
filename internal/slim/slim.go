package slim

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type Format string

const (
	FormatAuto       Format = "auto"
	FormatJest       Format = "jest"
	FormatPytest     Format = "pytest"
	FormatGo         Format = "go"
	FormatGradle     Format = "gradle"
	FormatPlaywright Format = "playwright"
	FormatGeneric    Format = "generic"
)

type Failure struct {
	Test    string   `json:"test"`
	File    string   `json:"file,omitempty"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
}

type Stats struct {
	OriginalLines   int     `json:"original_lines"`
	CompressedLines int     `json:"compressed_lines"`
	OriginalBytes   int     `json:"original_bytes"`
	CompressedBytes int     `json:"compressed_bytes"`
	EstOrigTokens   int     `json:"est_original_tokens"`
	EstCompTokens   int     `json:"est_compressed_tokens"`
	TokenReduction  float64 `json:"token_reduction_pct"`
}

type Result struct {
	Framework string    `json:"framework"`
	Status    string    `json:"status"`
	Summary   string    `json:"summary"`
	Failures  []Failure `json:"failures"`
	Stats     Stats     `json:"stats"`
}

var (
	ansiRe       = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)
	nodeModFrame = regexp.MustCompile(`^\s*at\s+.*node_modules/`)
	gradleNoise  = regexp.MustCompile(`^>\s*Task\s+:.*(UP-TO-DATE|NO-SOURCE|FROM-CACHE)?$`)
)

func StripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func DetectFormat(raw string) Format {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(raw, "=== RUN ") || strings.Contains(raw, "--- FAIL:") || strings.Contains(raw, "--- PASS:"):
		return FormatGo
	case strings.Contains(raw, "============================= test session starts") || strings.Contains(raw, "short test summary info"):
		return FormatPytest
	case strings.Contains(raw, "Running ") && strings.Contains(lower, "using ") && strings.Contains(lower, "worker"):
		return FormatPlaywright
	case strings.Contains(raw, "PASS ") && (strings.Contains(raw, "Test Suites:") || strings.Contains(raw, "FAIL ")):
		return FormatJest
	case strings.Contains(raw, "> Task :") || strings.Contains(raw, "BUILD FAILED") || strings.Contains(raw, "BUILD SUCCESSFUL"):
		return FormatGradle
	default:
		return FormatGeneric
	}
}

func Compress(raw string, fmtChoice Format, maxDetails int) Result {
	if maxDetails <= 0 {
		maxDetails = 12
	}
	clean := StripANSI(strings.ReplaceAll(raw, "\r\n", "\n"))
	clean = strings.ReplaceAll(clean, "\r", "\n")

	detected := fmtChoice
	if detected == "" || detected == FormatAuto {
		detected = DetectFormat(clean)
	}

	var res Result
	switch detected {
	case FormatGo:
		res = parseGo(clean, maxDetails)
	case FormatPytest:
		res = parsePytest(clean, maxDetails)
	case FormatJest:
		res = parseJest(clean, maxDetails)
	case FormatPlaywright:
		res = parsePlaywright(clean, maxDetails)
	case FormatGradle:
		res = parseGradle(clean, maxDetails)
	default:
		res = parseGeneric(clean, maxDetails)
	}
	res.Framework = string(detected)

	rendered := res.RenderText(false)
	origLines := countLines(clean)
	compLines := countLines(rendered)
	origBytes := len(raw)
	compBytes := len(rendered)
	origTok := maxInt(1, origBytes/4)
	compTok := maxInt(1, compBytes/4)
	red := 0.0
	if origTok > 0 {
		red = (1.0 - float64(compTok)/float64(origTok)) * 100.0
		if red < 0 {
			red = 0
		}
	}
	res.Stats = Stats{
		OriginalLines:   origLines,
		CompressedLines: compLines,
		OriginalBytes:   origBytes,
		CompressedBytes: compBytes,
		EstOrigTokens:   origTok,
		EstCompTokens:   compTok,
		TokenReduction:  red,
	}
	return res
}

func (r Result) RenderText(includeStats bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s", r.Framework, strings.ToUpper(r.Status))
	if r.Summary != "" {
		fmt.Fprintf(&b, " | %s", r.Summary)
	}
	b.WriteString("\n")

	for i, f := range r.Failures {
		fmt.Fprintf(&b, "\n%d) %s", i+1, f.Test)
		if f.File != "" {
			fmt.Fprintf(&b, " (%s)", f.File)
		}
		b.WriteString("\n")
		if f.Message != "" {
			fmt.Fprintf(&b, "   %s\n", f.Message)
		}
		for _, d := range f.Details {
			fmt.Fprintf(&b, "   %s\n", d)
		}
	}
	if includeStats {
		fmt.Fprintf(&b, "\n-- testslim: %d -> %d lines | ~%d -> ~%d tokens (%.1f%% saved)\n",
			r.Stats.OriginalLines, r.Stats.CompressedLines,
			r.Stats.EstOrigTokens, r.Stats.EstCompTokens, r.Stats.TokenReduction)
	}
	return b.String()
}

func (r Result) RenderJSON() (string, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func parseGo(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var failures []Failure
	var passed, failed int
	var cur *Failure

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "--- PASS:") {
			passed++
			cur = nil
			continue
		}
		if strings.HasPrefix(trim, "--- FAIL:") {
			failed++
			parts := strings.Fields(trim)
			name := trim
			if len(parts) >= 3 {
				name = parts[2]
			}
			failures = append(failures, Failure{Test: name})
			cur = &failures[len(failures)-1]
			continue
		}
		if strings.HasPrefix(trim, "=== RUN") || strings.HasPrefix(trim, "=== PAUSE") || strings.HasPrefix(trim, "=== CONT") || strings.HasPrefix(trim, "ok ") || trim == "PASS" {
			cur = nil
			continue
		}
		if cur != nil && trim != "" && !strings.HasPrefix(trim, "FAIL\t") && trim != "FAIL" {
			if cur.Message == "" {
				cur.Message = trim
			} else if len(cur.Details) < maxDetails {
				cur.Details = append(cur.Details, trim)
			}
		}
	}
	if len(failures) > 0 {
		enrichGoFailures(lines, failures, maxDetails)
	}
	status := "pass"
	if failed > 0 || strings.Contains(clean, "\nFAIL\n") || strings.Contains(clean, "\nFAIL\t") {
		status = "fail"
	}
	return Result{
		Status:   status,
		Summary:  fmt.Sprintf("%d passed, %d failed", passed, failed),
		Failures: failures,
	}
}

func enrichGoFailures(lines []string, failures []Failure, maxDetails int) {
	byName := map[string]int{}
	for i, f := range failures {
		byName[f.Test] = i
	}
	active := -1
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "=== RUN") {
			fields := strings.Fields(trim)
			if len(fields) >= 3 {
				if idx, ok := byName[fields[2]]; ok {
					active = idx
				} else {
					active = -1
				}
			}
			continue
		}
		if strings.HasPrefix(trim, "--- FAIL:") || strings.HasPrefix(trim, "--- PASS:") {
			active = -1
			continue
		}
		if active >= 0 && trim != "" && strings.Contains(trim, ".go:") {
			f := &failures[active]
			if f.Message == "" {
				f.Message = trim
			} else if len(f.Details) < maxDetails {
				f.Details = append(f.Details, trim)
			}
		}
	}
}

func parsePytest(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var failures []Failure
	var summary string
	var cur *Failure
	inFailures := false

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.Contains(trim, "=== FAILURES ===") {
			inFailures = true
			continue
		}
		if strings.Contains(trim, "short test summary info") {
			inFailures = false
			cur = nil
			continue
		}
		if strings.HasPrefix(trim, "===") && (strings.Contains(trim, "passed") || strings.Contains(trim, "failed")) && strings.HasSuffix(trim, "===") {
			summary = strings.Trim(trim, "= ")
		}
		if inFailures {
			if strings.HasPrefix(trim, "___") && strings.HasSuffix(trim, "___") {
				name := strings.Trim(trim, "_ ")
				failures = append(failures, Failure{Test: name})
				cur = &failures[len(failures)-1]
				continue
			}
			if cur != nil {
				if strings.HasPrefix(trim, "E ") || strings.HasPrefix(trim, "> ") || strings.Contains(trim, ".py:") {
					if strings.HasPrefix(trim, "E ") && cur.Message == "" {
						cur.Message = strings.TrimSpace(strings.TrimPrefix(trim, "E "))
					} else if len(cur.Details) < maxDetails {
						cur.Details = append(cur.Details, trim)
					}
				}
			}
		} else if strings.HasPrefix(trim, "FAILED ") && len(failures) == 0 {
			rest := strings.TrimPrefix(trim, "FAILED ")
			parts := strings.SplitN(rest, " - ", 2)
			f := Failure{Test: strings.TrimSpace(parts[0])}
			if len(parts) == 2 {
				f.Message = strings.TrimSpace(parts[1])
			}
			failures = append(failures, f)
		}
	}
	status := "pass"
	if len(failures) > 0 || strings.Contains(summary, "failed") || strings.Contains(summary, "error") {
		status = "fail"
	}
	return Result{Status: status, Summary: summary, Failures: failures}
}

func parseJest(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var failures []Failure
	var summaryParts []string
	var cur *Failure
	curFile := ""

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "PASS ") {
			cur = nil
			continue
		}
		if strings.HasPrefix(trim, "FAIL ") {
			curFile = strings.TrimSpace(strings.TrimPrefix(trim, "FAIL "))
			cur = nil
			continue
		}
		if strings.HasPrefix(trim, "● ") {
			name := strings.TrimSpace(strings.TrimPrefix(trim, "● "))
			failures = append(failures, Failure{Test: name, File: curFile})
			cur = &failures[len(failures)-1]
			continue
		}
		if strings.HasPrefix(trim, "Test Suites:") || strings.HasPrefix(trim, "Tests:") {
			summaryParts = append(summaryParts, trim)
			cur = nil
			continue
		}
		if cur != nil && trim != "" && !nodeModFrame.MatchString(line) {
			if strings.HasPrefix(trim, "expect(") || strings.HasPrefix(trim, "Expected") || strings.HasPrefix(trim, "Received") || strings.HasPrefix(trim, "Error:") || strings.HasPrefix(trim, "at ") {
				if cur.Message == "" {
					cur.Message = trim
				} else if len(cur.Details) < maxDetails {
					cur.Details = append(cur.Details, trim)
				}
			}
		}
	}
	status := "pass"
	if len(failures) > 0 || strings.Contains(clean, "\nFAIL ") {
		status = "fail"
	}
	return Result{Status: status, Summary: strings.Join(summaryParts, " | "), Failures: failures}
}

func parsePlaywright(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var failures []Failure
	var summary string
	var cur *Failure
	failHeader := regexp.MustCompile(`^\d+\)\s+\[.*?\]\s+›\s+(.+)$`)

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if m := failHeader.FindStringSubmatch(trim); m != nil {
			failures = append(failures, Failure{Test: m[1]})
			cur = &failures[len(failures)-1]
			continue
		}
		if strings.Contains(trim, "failed") && strings.Contains(trim, "passed") && !strings.HasPrefix(trim, "Error") {
			summary = trim
			cur = nil
			continue
		}
		if cur != nil && trim != "" && !nodeModFrame.MatchString(line) {
			if strings.HasPrefix(trim, "Error:") || strings.HasPrefix(trim, "Expected") || strings.HasPrefix(trim, "Received") || strings.HasPrefix(trim, "Locator:") || strings.HasPrefix(trim, "Call log:") || strings.HasPrefix(trim, "at ") {
				if cur.Message == "" {
					cur.Message = trim
				} else if len(cur.Details) < maxDetails {
					cur.Details = append(cur.Details, trim)
				}
			}
		}
	}
	status := "pass"
	if len(failures) > 0 || strings.Contains(summary, "failed") {
		status = "fail"
	}
	return Result{Status: status, Summary: summary, Failures: failures}
}

func parseGradle(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var failures []Failure
	var summary string
	var cur *Failure
	inWhatWrong := false

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if gradleNoise.MatchString(trim) {
			continue
		}
		if strings.HasPrefix(trim, "BUILD SUCCESSFUL") || strings.HasPrefix(trim, "BUILD FAILED") {
			summary = trim
			continue
		}
		if strings.HasPrefix(trim, "* What went wrong:") {
			inWhatWrong = true
			failures = append(failures, Failure{Test: "Gradle Build Failure"})
			cur = &failures[len(failures)-1]
			continue
		}
		if strings.HasPrefix(trim, "* Try:") {
			inWhatWrong = false
			cur = nil
			continue
		}
		if strings.Contains(trim, " FAILED") && strings.Contains(trim, " > ") {
			failures = append(failures, Failure{Test: strings.TrimSuffix(trim, " FAILED")})
			cur = &failures[len(failures)-1]
			continue
		}
		if cur != nil && trim != "" && (inWhatWrong || strings.Contains(trim, "Exception") || strings.Contains(trim, "Error") || strings.HasPrefix(trim, "at ")) {
			if cur.Message == "" {
				cur.Message = trim
			} else if len(cur.Details) < maxDetails {
				cur.Details = append(cur.Details, trim)
			}
		}
	}
	status := "pass"
	if len(failures) > 0 || strings.Contains(summary, "FAILED") {
		status = "fail"
	}
	return Result{Status: status, Summary: summary, Failures: failures}
}

func parseGeneric(clean string, maxDetails int) Result {
	lines := strings.Split(clean, "\n")
	var errs []string
	errRe := regexp.MustCompile(`(?i)\b(fail(ed|ure)?|error|exception|panic|assert(ion)?)\b`)
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim != "" && errRe.MatchString(trim) {
			errs = append(errs, trim)
			if len(errs) >= maxDetails*2 {
				break
			}
		}
	}
	var failures []Failure
	status := "pass"
	if len(errs) > 0 {
		status = "fail"
		failures = append(failures, Failure{
			Test:    "Detected Errors",
			Message: errs[0],
			Details: errs[1:],
		})
	}
	return Result{
		Status:   status,
		Summary:  fmt.Sprintf("%d error lines extracted from %d total lines", len(errs), len(lines)),
		Failures: failures,
	}
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimRight(s, "\n"), "\n") + 1
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
