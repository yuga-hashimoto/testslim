package bench

import (
	"fmt"
	"strings"

	"github.com/yuga-hashimoto/testslim/internal/slim"
)

type CaseResult struct {
	Name          string      `json:"name"`
	Framework     string      `json:"framework"`
	OriginalLines int         `json:"original_lines"`
	CompactLines  int         `json:"compact_lines"`
	OrigTokens    int         `json:"est_original_tokens"`
	CompTokens    int         `json:"est_compressed_tokens"`
	ReductionPct  float64     `json:"token_reduction_pct"`
	Status        string      `json:"status"`
}

func sampleGoLog() string {
	var b strings.Builder
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&b, "=== RUN   TestOrderService_%02d\n--- PASS: TestOrderService_%02d (0.00s)\n", i, i)
	}
	b.WriteString("=== RUN   TestRefundBoundary\n")
	b.WriteString("    refund_test.go:42: expected refund 0, got -1\n")
	b.WriteString("--- FAIL: TestRefundBoundary (0.01s)\nFAIL\tgithub.com/acme/billing\t0.142s\n")
	return b.String()
}

func sampleVitestLog() string {
	var b strings.Builder
	b.WriteString(" RUN  v2.1.4 /workspace/app\n\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, " ✓ src/services/module_%02d.test.ts (5 tests) 14ms\n", i)
	}
	b.WriteString(" ❯ src/billing/tax.test.ts (2 tests | 1 failed) 18ms\n")
	b.WriteString("   ✓ calculates 10% tax\n")
	b.WriteString("   × rounds JPY down to nearest integer\n")
	b.WriteString("     AssertionError: expected 101 to be 100\n")
	b.WriteString("      ❯ src/billing/tax.test.ts:27:22\n")
	b.WriteString(" Test Files  1 failed | 60 passed (61)\n")
	b.WriteString("      Tests  1 failed | 301 passed (302)\n")
	b.WriteString("   Duration  1.42s\n")
	return b.String()
}

func samplePytestLog() string {
	var b strings.Builder
	b.WriteString("============================= test session starts ==============================\n")
	b.WriteString("platform linux -- Python 3.12.4, pytest-8.3.2\ncollected 61 items\n\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "tests/test_api_%02d.py::test_endpoint_ok PASSED [ %2d%%]\n", i, (i+1)*100/61)
	}
	b.WriteString("tests/test_billing.py::test_discount_cap FAILED [100%]\n\n")
	b.WriteString("=================================== FAILURES ===================================\n")
	b.WriteString("______________________________ test_discount_cap _______________________________\n")
	b.WriteString("    def test_discount_cap():\n")
	b.WriteString(">       assert apply_discount(1000, 1.5) == 0\n")
	b.WriteString("E       assert -500 == 0\n")
	b.WriteString("tests/test_billing.py:19: AssertionError\n")
	b.WriteString("=========================== short test summary info ============================\n")
	b.WriteString("FAILED tests/test_billing.py::test_discount_cap - assert -500 == 0\n")
	b.WriteString("========================= 1 failed, 60 passed in 0.84s =========================\n")
	return b.String()
}

func sampleCargoLog() string {
	var b strings.Builder
	b.WriteString("running 61 tests\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "test billing::tests::case_%02d ... ok\n", i)
	}
	b.WriteString("test billing::tests::overflow_guard ... FAILED\n\nfailures:\n\n")
	b.WriteString("---- billing::tests::overflow_guard stdout ----\n")
	b.WriteString("thread 'billing::tests::overflow_guard' panicked at src/billing.rs:88:9:\n")
	b.WriteString("assertion `left == right` failed\n  left: 0\n right: 100\n\n")
	b.WriteString("failures:\n    billing::tests::overflow_guard\n\n")
	b.WriteString("test result: FAILED. 60 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.12s\n")
	return b.String()
}

func sampleJUnitXML() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><testsuite name="billing" tests="80" failures="1" time="1.23">`)
	for i := 0; i < 79; i++ {
		fmt.Fprintf(&b, "\n  <testcase classname=\"com.acme.OrderTest\" name=\"testCase%02d\" time=\"0.01\"/>", i)
	}
	b.WriteString("\n  <testcase classname=\"com.acme.RefundTest\" name=\"testZeroAmount\" time=\"0.02\"><failure message=\"expected 0 but was -1\">RefundTest.java:42</failure></testcase>\n</testsuite>\n")
	return b.String()
}

func RunAll() []CaseResult {
	cases := []struct {
		name string
		raw  string
	}{
		{"Go (80 pass, 1 fail)", sampleGoLog()},
		{"Vitest (60 files pass, 1 fail)", sampleVitestLog()},
		{"Pytest (60 pass, 1 fail)", samplePytestLog()},
		{"Cargo (60 pass, 1 fail)", sampleCargoLog()},
		{"JUnit XML (79 pass, 1 fail)", sampleJUnitXML()},
	}
	out := make([]CaseResult, 0, len(cases))
	for _, c := range cases {
		res := slim.Compress(c.raw, slim.FormatAuto, 12)
		out = append(out, CaseResult{
			Name:          c.name,
			Framework:     res.Framework,
			OriginalLines: res.Stats.OriginalLines,
			CompactLines:  res.Stats.CompressedLines,
			OrigTokens:    res.Stats.EstOrigTokens,
			CompTokens:    res.Stats.EstCompTokens,
			ReductionPct:  res.Stats.TokenReduction,
			Status:        res.Status,
		})
	}
	return out
}

func RenderMarkdown(results []CaseResult) string {
	var b strings.Builder
	b.WriteString("| Scenario | Framework | Lines (Before -> After) | Est. Tokens (Before -> After) | Reduction |\n")
	b.WriteString("| :--- | :--- | ---: | ---: | ---: |\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | `%s` | %d -> %d | ~%d -> ~%d | **%.1f%%** |\n",
			r.Name, r.Framework, r.OriginalLines, r.CompactLines, r.OrigTokens, r.CompTokens, r.ReductionPct)
	}
	return b.String()
}
