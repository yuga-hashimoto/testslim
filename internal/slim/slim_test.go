package slim

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompressGo(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&b, "=== RUN   TestOk_%02d\n--- PASS: TestOk_%02d (0.00s)\n", i, i)
	}
	b.WriteString("=== RUN   TestRefundBoundary\n")
	b.WriteString("    refund_test.go:42: expected 0, got -1\n")
	b.WriteString("--- FAIL: TestRefundBoundary (0.01s)\n")
	b.WriteString("FAIL\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "go" {
		t.Fatalf("expected go framework, got %s", res.Framework)
	}
	if res.Status != "fail" {
		t.Fatalf("expected fail status, got %s", res.Status)
	}
	if len(res.Failures) != 1 || res.Failures[0].Test != "TestRefundBoundary" {
		t.Fatalf("unexpected failures: %+v", res.Failures)
	}
	if res.Stats.TokenReduction < 80.0 {
		t.Fatalf("expected >80%% token reduction, got %.1f%%", res.Stats.TokenReduction)
	}
}

func TestCompressJest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "PASS src/components/Widget%d.test.tsx (1.23s)\n", i)
	}
	b.WriteString("FAIL src/billing/tax.test.ts\n")
	b.WriteString("  ● TaxCalculator › rounds JPY down\n")
	b.WriteString("    expect(received).toBe(expected)\n")
	b.WriteString("    Expected: 110\n")
	b.WriteString("    Received: 110.5\n")
	b.WriteString("      at Object.<anonymous> (src/billing/tax.test.ts:18:22)\n")
	b.WriteString("      at processTicksAndRejections (node_modules/jest-circus/build/run.js:12:5)\n")
	b.WriteString("Test Suites: 1 failed, 40 passed, 41 total\n")
	b.WriteString("Tests:       1 failed, 210 passed, 211 total\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "jest" {
		t.Fatalf("expected jest, got %s", res.Framework)
	}
	if len(res.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(res.Failures))
	}
	out := res.RenderText(false)
	if strings.Contains(out, "node_modules") {
		t.Fatalf("expected node_modules frame to be stripped")
	}
}

func TestCompressPytest(t *testing.T) {
	var b strings.Builder
	b.WriteString("============================= test session starts ==============================\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "tests/test_api.py::test_endpoint_%02d PASSED [ %2d%%]\n", i, i)
	}
	b.WriteString("=================================== FAILURES ===================================\n")
	b.WriteString("___________________________ test_rate_limit_429 ____________________________\n")
	b.WriteString(">       assert resp.status_code == 429\n")
	b.WriteString("E       AssertionError: assert 200 == 429\n")
	b.WriteString("tests/test_api.py:88: AssertionError\n")
	b.WriteString("=========================== short test summary info ============================\n")
	b.WriteString("FAILED tests/test_api.py::test_rate_limit_429 - AssertionError: assert 200 == 429\n")
	b.WriteString("========================= 1 failed, 60 passed in 2.31s =========================\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "pytest" {
		t.Fatalf("expected pytest, got %s", res.Framework)
	}
	if len(res.Failures) != 1 || res.Failures[0].Test != "test_rate_limit_429" {
		t.Fatalf("unexpected pytest failures: %+v", res.Failures)
	}
}

func TestCompressGradle(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&b, "> Task :module%d:compileKotlin UP-TO-DATE\n", i)
	}
	b.WriteString("com.example.CartTest > appliesCoupon FAILED\n")
	b.WriteString("    java.lang.AssertionError: expected:<500> but was:<600>\n")
	b.WriteString("* What went wrong:\n")
	b.WriteString("Execution failed for task ':app:testDebugUnitTest'.\n")
	b.WriteString("* Try:\n")
	b.WriteString("> Run with --stacktrace option to get the stack trace.\n")
	b.WriteString("BUILD FAILED in 14s\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "gradle" || res.Status != "fail" {
		t.Fatalf("unexpected gradle result: %+v", res)
	}
	if len(res.Failures) == 0 {
		t.Fatalf("expected gradle failures")
	}
}
