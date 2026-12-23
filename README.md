# testslim

[![CI](https://github.com/yuga-hashimoto/testslim/actions/workflows/ci.yml/badge.svg)](https://github.com/yuga-hashimoto/testslim/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Compress verbose test & build logs by 80–95% for AI coding agents.**

Single zero-dependency Go binary that strips passing noise, ANSI escapes, progress output, and `node_modules` stack frames—keeping only the exact failing assertions, user-code stack traces, and summary so **Claude Code**, **Codex**, **Cursor**, and **Gemini CLI** don't burn context windows on test logs.

[日本語版 README](README.ja.md)

## Quickstart

### Prebuilt Binaries (macOS / Linux / Windows)

Download the latest binary archive from [GitHub Releases](https://github.com/yuga-hashimoto/testslim/releases/latest) (includes `darwin`, `linux`, and `windows` for `amd64` and `arm64` plus `checksums.txt`).

```bash
# Install via Homebrew (macOS / Linux)
brew install yuga-hashimoto/tap/testslim

# Or install via Go
go install github.com/yuga-hashimoto/testslim/cmd/testslim@latest

# Wrap any test command (preserves exit code)
testslim -- go test -v ./...
testslim -- pytest -vv
testslim -- npm test
testslim -- ./gradlew testDebugUnitTest

# Or pipe stdin
npx playwright test 2>&1 | testslim

# Structured JSON output for agent tools / MCP
npm test 2>&1 | testslim --json
```

## Supported Frameworks (Auto-Detected)

- **Go (`go test -v`)**
- **Jest**
- **Vitest**
- **Pytest**
- **Playwright**
- **Cargo (`cargo test`)**
- **Gradle**
- **JUnit XML** (CI reports from Maven, Gradle, pytest `--junitxml`, Jest, PHPUnit, etc.)
- **Generic fallback** (extracts error/failure/panic/exception lines)

## Reproducible Benchmarks (`testslim bench`)

Measured locally with `testslim bench` (each scenario includes passing suite noise + 1 real failing assertion):

| Scenario | Framework | Lines (Before -> After) | Est. Tokens (Before -> After) | Reduction |
| :--- | :--- | ---: | ---: | ---: |
| Go (80 pass, 1 fail) | `go` | 164 -> 4 | ~1397 -> ~25 | **98.2%** |
| Vitest (60 files pass, 1 fail) | `vitest` | 70 -> 1 | ~848 -> ~22 | **97.4%** |
| Pytest (60 pass, 1 fail) | `pytest` | 75 -> 6 | ~978 -> ~45 | **95.4%** |
| Cargo (60 pass, 1 fail) | `cargo` | 75 -> 7 | ~639 -> ~71 | **88.9%** |
| JUnit XML (79 pass, 1 fail) | `junit` | 82 -> 5 | ~1549 -> ~33 | **97.9%** |

## Track Your Local Savings (`testslim stats`)

Every run is tallied locally in your user cache directory (disable anytime with `TESTSLIM_NO_STATS=1`):

```bash
testslim stats          # Total + today + per-framework token savings
testslim stats --json   # JSON output for dashboards / scripts
testslim stats --reset  # Clear local history
testslim bench          # Reproduce the benchmark table above locally
```

## Example Output

Before (164 lines, ~1,300 tokens of verbose `go test -v` output):

```text
=== RUN   TestOk_00
--- PASS: TestOk_00 (0.00s)
... (80 passing tests) ...
=== RUN   TestRefundBoundary
    refund_test.go:42: expected 0, got -1
--- FAIL: TestRefundBoundary (0.01s)
FAIL
```

After (`testslim -- go test -v ./...`):

```text
[go] FAIL | 80 passed, 1 failed

1) TestRefundBoundary
   refund_test.go:42: expected 0, got -1

-- testslim: 164 -> 4 lines | ~1290 -> ~24 tokens (98.1% saved)
```

## Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--format` | `auto` | Force parser: `auto`, `jest`, `vitest`, `pytest`, `go`, `cargo`, `gradle`, `playwright`, `junit`, `generic` |
| `--json` | `false` | Emit structured JSON (`framework`, `status`, `summary`, `failures`, `stats`) |
| `--stats` | `true` | Append line & estimated token savings footer |
| `--max-details` | `12` | Maximum stack/detail lines retained per failure |
| `--save-raw` | `""` | Write the full uncompressed raw output to a file path for deep inspection |
| `--save-raw-on-fail` | `false` | Only write `--save-raw` when tests fail |

## Auto-Compress in Claude Code & Gemini CLI (Built-in Hooks)

No `jq` or shell scripts required. Both hooks automatically wrap `go test`, `pytest`, `vitest`, `jest`, `cargo test`, `playwright`, and `./gradlew test` while saving full raw failure logs to `/tmp/testslim-last.log`:

- **Claude Code** (`.claude/settings.json` via `testslim hook claude --print-config`):

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "testslim hook claude"
          }
        ]
      }
    ]
  }
}
```

- **Gemini CLI** (`.gemini/settings.json` via `testslim hook gemini --print-config`):

```json
{
  "hooks": {
    "BeforeTool": [
      {
        "matcher": "run_shell_command",
        "hooks": [
          {
            "name": "testslim",
            "type": "command",
            "command": "testslim hook gemini"
          }
        ]
      }
    ]
  }
}
```

Or invoke directly from the terminal:

```bash
testslim --save-raw /tmp/last-test.log --save-raw-on-fail -- cargo test
testslim --save-raw /tmp/last-test.log --save-raw-on-fail -- npx vitest run
cat reports/junit.xml | testslim --format junit
```

## Related QA & AI-Agent OSS

- [qa-skills](https://github.com/yuga-hashimoto/qa-skills) — 16 QA & test-engineering Agent Skills (with Claude Code Plugin Marketplace support)
- [mobcli](https://github.com/yuga-hashimoto/mobcli) — Token-efficient Go CLI for Android ADB & iOS Simulator automation
- [testlint-ai](https://github.com/yuga-hashimoto/testlint-ai) — Zero-dependency linter & GitHub Action catching AI-generated test theater

## License

MIT
