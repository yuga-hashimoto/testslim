package hook

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRewriteGeminiBeforeTool(t *testing.T) {
	payload := []byte(`{"tool_name":"run_shell_command","tool_input":{"command":"go test -v ./..."}}`)
	out, rewritten, err := RewriteGeminiBeforeTool(payload, "/tmp/raw.log")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rewritten {
		t.Fatalf("expected rewrite=true, got false")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out)
	}
	if parsed["decision"] != "allow" {
		t.Fatalf("expected decision=allow, got %v", parsed["decision"])
	}
	hso := parsed["hookSpecificOutput"].(map[string]any)
	ti := hso["tool_input"].(map[string]any)
	cmd := ti["command"].(string)
	if !strings.HasPrefix(cmd, "testslim --save-raw /tmp/raw.log --save-raw-on-fail -- go test -v ./...") {
		t.Fatalf("unexpected rewritten command: %s", cmd)
	}
}

func TestRewriteGeminiBeforeToolPassThrough(t *testing.T) {
	payload := []byte(`{"tool_name":"run_shell_command","tool_input":{"command":"git status"}}`)
	out, rewritten, err := RewriteGeminiBeforeTool(payload, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rewritten {
		t.Fatalf("expected rewrite=false for non-test command")
	}
	if strings.TrimSpace(out) != "{}" {
		t.Fatalf("expected empty JSON object on passthrough, got %q", out)
	}
}

func TestGeminiSettingsSnippetValidJSON(t *testing.T) {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(GeminiSettingsSnippet()), &parsed); err != nil {
		t.Fatalf("GeminiSettingsSnippet is not valid JSON: %v", err)
	}
}
