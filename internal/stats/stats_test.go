package stats

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yuga-hashimoto/testslim/internal/slim"
)

func TestRecordLoadSummarizeAndReset(t *testing.T) {
	p := filepath.Join(t.TempDir(), "stats.jsonl")

	res1 := slim.Result{
		Framework: "go",
		Status:    "fail",
		Stats: slim.Stats{
			OriginalLines:   160,
			CompressedLines: 6,
			EstOrigTokens:   1200,
			EstCompTokens:   40,
			TokenReduction:  96.7,
		},
	}
	res2 := slim.Result{
		Framework: "vitest",
		Status:    "pass",
		Stats: slim.Stats{
			OriginalLines:   90,
			CompressedLines: 2,
			EstOrigTokens:   800,
			EstCompTokens:   20,
			TokenReduction:  97.5,
		},
	}

	if err := Record(p, res1); err != nil {
		t.Fatalf("record 1: %v", err)
	}
	if err := Record(p, res2); err != nil {
		t.Fatalf("record 2: %v", err)
	}

	entries, err := Load(p)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	sum := Summarize(entries, time.Now().UTC())
	if sum.TotalRuns != 2 || sum.SavedTokens != 1940 || sum.TodayRuns != 2 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	txt := RenderText(sum)
	if !strings.Contains(txt, "Total saved:  ~1940 tokens") || !strings.Contains(txt, "vitest") {
		t.Fatalf("unexpected rendered text:\n%s", txt)
	}

	if err := Reset(p); err != nil {
		t.Fatalf("reset: %v", err)
	}
	after, err := Load(p)
	if err != nil || len(after) != 0 {
		t.Fatalf("expected empty after reset, got %d err=%v", len(after), err)
	}
}
