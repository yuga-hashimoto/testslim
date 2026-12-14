package hook

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"os"
	"strings"
)

type claudeHookInput struct {
	ToolName  string                 `json:"tool_name"`
	ToolInput map[string]interface{} `json:"tool_input"`
}

type claudeHookOutput struct {
	HookSpecificOutput claudeSpecificOutput `json:"hookSpecificOutput"`
}

type claudeSpecificOutput struct {
	HookEventName      string                 `json:"hookEventName"`
	PermissionDecision string                 `json:"permissionDecision"`
	UpdatedInput       map[string]interface{} `json:"updatedInput"`
}

var testCommandPrefixes = []string{
	"go test",
	"pytest",
	"python -m pytest",
	"python3 -m pytest",
	"uv run pytest",
	"cargo test",
	"npx vitest",
	"vitest",
	"npx jest",
	"jest",
	"npx playwright test",
	"npm test",
	"pnpm test",
	"bun test",
	"./gradlew ",
}

// ShouldRewrite reports whether a shell command is a single supported test command
// that can be safely wrapped with testslim.
func ShouldRewrite(cmd string) bool {
	trimmed := strings.TrimSpace(cmd)
	if trimmed == "" {
		return false
	}
	if strings.Contains(trimmed, "testslim") {
		return false
	}
	for _, forbidden := range []string{"&&", "||", ";", "|", ">", "<", "\n"} {
		if strings.Contains(trimmed, forbidden) {
			return false
		}
	}
	for _, prefix := range testCommandPrefixes {
		if trimmed == strings.TrimSpace(prefix) || strings.HasPrefix(trimmed, prefix+" ") || (strings.HasSuffix(prefix, " ") && strings.HasPrefix(trimmed, prefix) && strings.Contains(trimmed, "test")) {
			return true
		}
	}
	return false
}

// RewriteClaudePreToolUse parses a Claude Code PreToolUse JSON payload and returns
// the rewritten hook JSON when tool_input.command matches a supported test command.
// Returns ("", false, nil) when the command should pass through unchanged.
func RewriteClaudePreToolUse(payload []byte, saveRawPath string) (string, bool, error) {
	if len(strings.TrimSpace(string(payload))) == 0 {
		return "", false, nil
	}
	var in claudeHookInput
	if err := json.Unmarshal(payload, &in); err != nil {
		return "", false, err
	}
	if in.ToolInput == nil {
		return "", false, nil
	}
	rawCmd, ok := in.ToolInput["command"].(string)
	if !ok || !ShouldRewrite(rawCmd) {
		return "", false, nil
	}

	if saveRawPath == "" {
		saveRawPath = filepath.Join(os.TempDir(), "testslim-last.log")
	}
	wrapped := fmt.Sprintf("testslim --save-raw %s --save-raw-on-fail -- %s", saveRawPath, strings.TrimSpace(rawCmd))

	updated := make(map[string]interface{}, len(in.ToolInput))
	for k, v := range in.ToolInput {
		updated[k] = v
	}
	updated["command"] = wrapped

	out := claudeHookOutput{
		HookSpecificOutput: claudeSpecificOutput{
			HookEventName:      "PreToolUse",
			PermissionDecision: "allow",
			UpdatedInput:       updated,
		},
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", false, err
	}
	return string(b) + "\n", true, nil
}

// SettingsSnippet returns a ready-to-paste .claude/settings.json hooks block.
func SettingsSnippet() string {
	return `{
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
`
}
