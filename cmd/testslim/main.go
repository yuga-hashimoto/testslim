package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/yuga-hashimoto/testslim/internal/bench"
	"github.com/yuga-hashimoto/testslim/internal/hook"
	"github.com/yuga-hashimoto/testslim/internal/slim"
	"github.com/yuga-hashimoto/testslim/internal/stats"
)

var version = "0.4.0"

func main() {
	if len(os.Args) >= 3 && os.Args[1] == "hook" && os.Args[2] == "claude" {
		runClaudeHook(os.Args[3:])
		return
	}
	if len(os.Args) >= 3 && os.Args[1] == "hook" && os.Args[2] == "gemini" {
		runGeminiHook(os.Args[3:])
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "stats" {
		runStats(os.Args[2:])
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "bench" {
		runBench(os.Args[2:])
		return
	}

	formatFlag := flag.String("format", "auto", "Input format: auto|jest|vitest|pytest|go|cargo|gradle|playwright|junit|generic")
	jsonFlag := flag.Bool("json", false, "Output structured JSON for AI agents")
	statsFlag := flag.Bool("stats", true, "Show line and token savings footer in text output")
	maxDetails := flag.Int("max-details", 12, "Max detail lines per failure")
	saveRaw := flag.String("save-raw", "", "Optional file path to save the full uncompressed raw output")
	saveRawOnFail := flag.Bool("save-raw-on-fail", false, "Only write --save-raw when tests fail")
	verFlag := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *verFlag {
		fmt.Printf("testslim %s\n", version)
		return
	}

	var raw []byte
	exitCode := 0

	if flag.NArg() > 0 {
		args := flag.Args()
		cmd := exec.Command(args[0], args[1:]...)
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		err := cmd.Run()
		raw = buf.Bytes()
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				fmt.Fprintf(os.Stderr, "testslim: failed to run %s: %v\n", args[0], err)
				os.Exit(1)
			}
		}
	} else {
		var err error
		raw, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "testslim: read stdin: %v\n", err)
			os.Exit(1)
		}
	}

	res := slim.Compress(string(raw), slim.Format(*formatFlag), *maxDetails)
	_ = stats.Record(stats.DefaultPath(), res)
	if *saveRaw != "" && (!*saveRawOnFail || exitCode != 0 || res.Status == "fail") {
		if err := os.WriteFile(*saveRaw, raw, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "testslim: save-raw error: %v\n", err)
		}
	}
	if *jsonFlag {
		out, err := res.RenderJSON()
		if err != nil {
			fmt.Fprintf(os.Stderr, "testslim: json error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(out)
	} else {
		fmt.Print(res.RenderText(*statsFlag))
	}

	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func runClaudeHook(args []string) {
	fs := flag.NewFlagSet("hook claude", flag.ExitOnError)
	printConfig := fs.Bool("print-config", false, "Print ready-to-paste .claude/settings.json snippet")
	saveRaw := fs.String("save-raw", "", "File path for --save-raw on failure (default: OS temp dir)")
	_ = fs.Parse(args)

	if *printConfig {
		fmt.Print(hook.SettingsSnippet())
		return
	}
	payload, err := io.ReadAll(os.Stdin)
	if err != nil {
		return
	}
	out, rewritten, err := hook.RewriteClaudePreToolUse(payload, *saveRaw)
	if err != nil || !rewritten {
		return
	}
	fmt.Print(out)
}

func runGeminiHook(args []string) {
	fs := flag.NewFlagSet("hook gemini", flag.ExitOnError)
	printCfg := fs.Bool("print-config", false, "Print ready-to-paste .gemini/settings.json snippet")
	saveRaw := fs.String("save-raw", "", "Override raw failure log path")
	_ = fs.Parse(args)

	if *printCfg {
		fmt.Print(hook.GeminiSettingsSnippet())
		return
	}
	payload, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("{}")
		return
	}
	out, _, err := hook.RewriteGeminiBeforeTool(payload, *saveRaw)
	if err != nil {
		fmt.Println("{}")
		return
	}
	fmt.Print(out)
}

func runStats(args []string) {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "Output JSON summary")
	reset := fs.Bool("reset", false, "Clear local savings history")
	_ = fs.Parse(args)

	p := stats.DefaultPath()
	if *reset {
		if err := stats.Reset(p); err != nil {
			fmt.Fprintf(os.Stderr, "testslim stats: reset failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("testslim stats: history cleared.")
		return
	}
	entries, err := stats.Load(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testslim stats: load failed: %v\n", err)
		os.Exit(1)
	}
	sum := stats.Summarize(entries, time.Now().UTC())
	if *asJSON {
		b, _ := json.MarshalIndent(sum, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Print(stats.RenderText(sum))
}

func runBench(args []string) {
	fs := flag.NewFlagSet("bench", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "Output JSON benchmark results")
	_ = fs.Parse(args)

	results := bench.RunAll()
	if *asJSON {
		b, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Print(bench.RenderMarkdown(results))
}
