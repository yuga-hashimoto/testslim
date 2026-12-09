package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/yuga-hashimoto/testslim/internal/slim"
)

const version = "0.1.0"

func main() {
	formatFlag := flag.String("format", "auto", "Input format: auto|jest|pytest|go|gradle|playwright|generic")
	jsonFlag := flag.Bool("json", false, "Output structured JSON for AI agents")
	statsFlag := flag.Bool("stats", true, "Show line and token savings footer in text output")
	maxDetails := flag.Int("max-details", 12, "Max detail lines per failure")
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
