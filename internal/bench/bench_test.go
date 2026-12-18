package bench

import (
	"strings"
	"testing"
)

func TestRunAllBenchmarks(t *testing.T) {
	results := RunAll()
	if len(results) != 5 {
		t.Fatalf("expected 5 benchmark cases, got %d", len(results))
	}
	for _, r := range results {
		if r.Status != "fail" {
			t.Errorf("%s: expected fail status, got %s", r.Name, r.Status)
		}
		if r.ReductionPct < 80.0 {
			t.Errorf("%s: expected >=80%% reduction, got %.1f%%", r.Name, r.ReductionPct)
		}
	}
	md := RenderMarkdown(results)
	if !strings.Contains(md, "| Scenario |") || !strings.Contains(md, "`junit`") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}
}
