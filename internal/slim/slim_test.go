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

func TestCompressVitest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 45; i++ {
		fmt.Fprintf(&b, " ✓ src/utils/helper%d.test.ts (12 tests) 14ms\n", i)
	}
	b.WriteString(" ❯ src/cart/discount.test.ts (3 tests | 1 failed) 21ms\n")
	b.WriteString("⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯\n")
	b.WriteString(" FAIL  src/cart/discount.test.ts > DiscountEngine > caps percentage at 100%\n")
	b.WriteString("AssertionError: expected 120 to be 100\n")
	b.WriteString("- Expected\n")
	b.WriteString("+ Received\n")
	b.WriteString(" ❯ src/cart/discount.test.ts:44:21\n")
	b.WriteString("   at runTest (node_modules/@vitest/runner/dist/index.js:110:9)\n")
	b.WriteString("⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯\n")
	b.WriteString(" Test Files  1 failed | 45 passed (46)\n")
	b.WriteString("      Tests  1 failed | 542 passed (543)\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "vitest" {
		t.Fatalf("expected vitest, got %s", res.Framework)
	}
	if res.Status != "fail" || len(res.Failures) != 1 {
		t.Fatalf("unexpected vitest result: %+v", res)
	}
	if res.Failures[0].File != "src/cart/discount.test.ts" {
		t.Fatalf("expected file src/cart/discount.test.ts, got %s", res.Failures[0].File)
	}
	out := res.RenderText(false)
	if strings.Contains(out, "node_modules") {
		t.Fatalf("expected node_modules stripped")
	}
	if res.Stats.TokenReduction < 70.0 {
		t.Fatalf("expected >70%% reduction, got %.1f%%", res.Stats.TokenReduction)
	}
}

func TestCompressCargo(t *testing.T) {
	var b strings.Builder
	b.WriteString("running 61 tests\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "test parser::tests::case_%02d ... ok\n", i)
	}
	b.WriteString("test parser::tests::handles_empty_input ... FAILED\n\n")
	b.WriteString("failures:\n\n")
	b.WriteString("---- parser::tests::handles_empty_input stdout ----\n")
	b.WriteString("thread 'parser::tests::handles_empty_input' panicked at src/parser.rs:91:9:\n")
	b.WriteString("assertion `left == right` failed\n")
	b.WriteString("  left: 1\n")
	b.WriteString(" right: 0\n")
	b.WriteString("note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n\n")
	b.WriteString("failures:\n")
	b.WriteString("    parser::tests::handles_empty_input\n\n")
	b.WriteString("test result: FAILED. 60 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.12s\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "cargo" {
		t.Fatalf("expected cargo, got %s", res.Framework)
	}
	if res.Status != "fail" || len(res.Failures) != 1 {
		t.Fatalf("unexpected cargo result: %+v", res)
	}
	if res.Failures[0].Test != "parser::tests::handles_empty_input" {
		t.Fatalf("unexpected cargo test name: %s", res.Failures[0].Test)
	}
	if !strings.Contains(res.Failures[0].Message, "src/parser.rs:91:9") {
		t.Fatalf("expected panic location in message, got: %s", res.Failures[0].Message)
	}
	if res.Stats.TokenReduction < 75.0 {
		t.Fatalf("expected >75%% reduction, got %.1f%%", res.Stats.TokenReduction)
	}
}

func TestCompressJUnit(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<testsuites>` + "\n")
	b.WriteString(`  <testsuite name="api-suite" tests="41" failures="1" errors="0" skipped="1">` + "\n")
	for i := 0; i < 39; i++ {
		fmt.Fprintf(&b, `    <testcase classname="com.example.ApiTest" name="testOk%02d" time="0.01"/>`+"\n", i)
	}
	b.WriteString(`    <testcase classname="com.example.ApiTest" name="testTimeout" time="0.50">` + "\n")
	b.WriteString(`      <failure message="expected 200 but got 504" type="AssertionError">com.example.ApiTest.testTimeout(ApiTest.java:77)</failure>` + "\n")
	b.WriteString(`    </testcase>` + "\n")
	b.WriteString(`  </testsuite>` + "\n")
	b.WriteString(`</testsuites>` + "\n")

	res := Compress(b.String(), FormatAuto, 10)
	if res.Framework != "junit" {
		t.Fatalf("expected junit, got %s", res.Framework)
	}
	if res.Status != "fail" || len(res.Failures) != 1 {
		t.Fatalf("unexpected junit result: %+v", res)
	}
	if res.Failures[0].Test != "com.example.ApiTest::testTimeout" {
		t.Fatalf("unexpected junit test name: %s", res.Failures[0].Test)
	}
	if res.Failures[0].Message != "expected 200 but got 504" {
		t.Fatalf("unexpected junit message: %s", res.Failures[0].Message)
	}
	if !strings.Contains(res.Summary, "39 passed, 1 failed, 1 skipped") {
		t.Fatalf("unexpected junit summary: %s", res.Summary)
	}
}
