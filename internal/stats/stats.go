package stats

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuga-hashimoto/testslim/internal/slim"
)

type Entry struct {
	Timestamp     time.Time `json:"timestamp"`
	Framework     string    `json:"framework"`
	Status        string    `json:"status"`
	OrigLines     int       `json:"orig_lines"`
	CompLines     int       `json:"comp_lines"`
	OrigTokens    int       `json:"orig_tokens"`
	CompTokens    int       `json:"comp_tokens"`
	SavedTokens   int       `json:"saved_tokens"`
	ReductionPct  float64   `json:"reduction_pct"`
}

type FrameworkSummary struct {
	Framework    string  `json:"framework"`
	Runs         int     `json:"runs"`
	OrigTokens   int     `json:"orig_tokens"`
	CompTokens   int     `json:"comp_tokens"`
	SavedTokens  int     `json:"saved_tokens"`
	ReductionPct float64 `json:"reduction_pct"`
}

type Summary struct {
	TotalRuns       int                `json:"total_runs"`
	TodayRuns       int                `json:"today_runs"`
	OrigTokens      int                `json:"orig_tokens"`
	CompTokens      int                `json:"comp_tokens"`
	SavedTokens     int                `json:"saved_tokens"`
	TodaySaved      int                `json:"today_saved_tokens"`
	AvgReductionPct float64            `json:"avg_reduction_pct"`
	ByFramework     []FrameworkSummary `json:"by_framework"`
}

func DefaultPath() string {
	if custom := os.Getenv("TESTSLIM_STATS_FILE"); custom != "" {
		return custom
	}
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "testslim", "stats.jsonl")
}

func Record(path string, res slim.Result) error {
	if os.Getenv("TESTSLIM_NO_STATS") == "1" {
		return nil
	}
	if res.Stats.EstOrigTokens == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	saved := res.Stats.EstOrigTokens - res.Stats.EstCompTokens
	if saved < 0 {
		saved = 0
	}
	e := Entry{
		Timestamp:    time.Now().UTC(),
		Framework:    res.Framework,
		Status:       res.Status,
		OrigLines:    res.Stats.OriginalLines,
		CompLines:    res.Stats.CompressedLines,
		OrigTokens:   res.Stats.EstOrigTokens,
		CompTokens:   res.Stats.EstCompTokens,
		SavedTokens:  saved,
		ReductionPct: res.Stats.TokenReduction,
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

func Load(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var entries []Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err == nil {
			entries = append(entries, e)
		}
	}
	return entries, sc.Err()
}

func Reset(path string) error {
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func Summarize(entries []Entry, now time.Time) Summary {
	todayY, todayM, todayD := now.UTC().Date()
	s := Summary{}
	byFw := map[string]*FrameworkSummary{}

	for _, e := range entries {
		s.TotalRuns++
		s.OrigTokens += e.OrigTokens
		s.CompTokens += e.CompTokens
		s.SavedTokens += e.SavedTokens

		ey, em, ed := e.Timestamp.UTC().Date()
		if ey == todayY && em == todayM && ed == todayD {
			s.TodayRuns++
			s.TodaySaved += e.SavedTokens
		}

		fw := e.Framework
		if fw == "" {
			fw = "generic"
		}
		fs, ok := byFw[fw]
		if !ok {
			fs = &FrameworkSummary{Framework: fw}
			byFw[fw] = fs
		}
		fs.Runs++
		fs.OrigTokens += e.OrigTokens
		fs.CompTokens += e.CompTokens
		fs.SavedTokens += e.SavedTokens
	}

	if s.OrigTokens > 0 {
		s.AvgReductionPct = float64(s.SavedTokens) / float64(s.OrigTokens) * 100
	}

	for _, fs := range byFw {
		if fs.OrigTokens > 0 {
			fs.ReductionPct = float64(fs.SavedTokens) / float64(fs.OrigTokens) * 100
		}
		s.ByFramework = append(s.ByFramework, *fs)
	}
	sort.Slice(s.ByFramework, func(i, j int) bool {
		if s.ByFramework[i].SavedTokens != s.ByFramework[j].SavedTokens {
			return s.ByFramework[i].SavedTokens > s.ByFramework[j].SavedTokens
		}
		return s.ByFramework[i].Framework < s.ByFramework[j].Framework
	})
	return s
}

func RenderText(s Summary) string {
	if s.TotalRuns == 0 {
		return "testslim stats: no runs recorded yet.\nRun `testslim -- <test-cmd>` to start tracking token savings.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "testslim token savings (%d runs)\n", s.TotalRuns)
	fmt.Fprintf(&b, "  Total saved:  ~%d tokens (%d -> %d, %.1f%% reduction)\n",
		s.SavedTokens, s.OrigTokens, s.CompTokens, s.AvgReductionPct)
	fmt.Fprintf(&b, "  Today:        ~%d tokens across %d run(s)\n", s.TodaySaved, s.TodayRuns)
	if len(s.ByFramework) > 0 {
		b.WriteString("\nBy framework:\n")
		for _, fw := range s.ByFramework {
			fmt.Fprintf(&b, "  %-10s %3d run(s) | ~%d -> ~%d tokens (%.1f%% saved)\n",
				fw.Framework, fw.Runs, fw.OrigTokens, fw.CompTokens, fw.ReductionPct)
		}
	}
	return b.String()
}
