package hook

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRewriteClaudePreToolUse(t *testing.T) {
	cases := []struct {
		name        string
		command     string
		wantRewrite bool
	}{
		{"go test", "go test -v ./...", true},
		{"pytest", "pytest -vv tests/", true},
		{"uv pytest", "uv run pytest -q", true},
		{"cargo test", "cargo test --all", true},
		{"vitest", "npx vitest run", true},
		{"playwright", "npx playwright test", true},
		{"gradle test", "./gradlew testDebugUnitTest", true},
		{"already wrapped", "testslim -- go test ./...", false},
		{"chained command", "go test ./... && git status", false},
		{"piped command", "pytest | head -n 20", false},
		{"non-test command", "git status", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]interface{}{
				"tool_name": "Bash",
				"tool_input": map[string]interface{}{
					"command": tc.command,
					"timeout": 60000,
				},
			}
			b, _ := json.Marshal(payload)
			out, rewritten, err := RewriteClaudePreToolUse(b, "/tmp/last.log")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rewritten != tc.wantRewrite {
				t.Fatalf("command %q: got rewritten=%v, want %v (out=%s)", tc.command, rewritten, tc.wantRewrite, out)
			}
			if tc.wantRewrite {
				var parsed map[string]interface{}
				if err := json.Unmarshal([]byte(out), &parsed); err != nil {
					t.Fatalf("invalid json output: %v", err)
				}
				hso := parsed["hookSpecificOutput"].(map[string]interface{})
				if hso["hookEventName"] != "PreToolUse" || hso["permissionDecision"] != "allow" {
					t.Fatalf("unexpected hookSpecificOutput: %+v", hso)
				}
				ui := hso["updatedInput"].(map[string]interface{})
				if !strings.HasPrefix(ui["command"].(string), "testslim --save-raw /tmp/last.log --save-raw-on-fail -- ") {
					t.Fatalf("unexpected rewritten command: %v", ui["command"])
				}
				if ui["timeout"].(float64) != 60000 {
					t.Fatalf("expected timeout field preserved, got %v", ui["timeout"])
				}
			}
		})
	}
}
