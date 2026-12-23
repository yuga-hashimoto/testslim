package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type geminiHookOutput struct {
	Decision           string                `json:"decision"`
	HookSpecificOutput *geminiSpecificOutput `json:"hookSpecificOutput,omitempty"`
}

type geminiSpecificOutput struct {
	ToolInput map[string]interface{} `json:"tool_input"`
}

// RewriteGeminiBeforeTool parses a Gemini CLI BeforeTool JSON payload and returns
// the rewritten hook JSON when tool_input.command matches a supported test command.
// On pass-through, returns ("{}\n", false, nil) so Gemini CLI always receives valid JSON.
func RewriteGeminiBeforeTool(payload []byte, saveRawPath string) (string, bool, error) {
	if len(strings.TrimSpace(string(payload))) == 0 {
		return "{}\n", false, nil
	}
	var in claudeHookInput
	if err := json.Unmarshal(payload, &in); err != nil {
		return "{}\n", false, err
	}
	if in.ToolInput == nil {
		return "{}\n", false, nil
	}
	rawCmd, ok := in.ToolInput["command"].(string)
	if !ok || !ShouldRewrite(rawCmd) {
		return "{}\n", false, nil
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

	out := geminiHookOutput{
		Decision: "allow",
		HookSpecificOutput: &geminiSpecificOutput{
			ToolInput: updated,
		},
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "{}\n", false, err
	}
	return string(b) + "\n", true, nil
}

// GeminiSettingsSnippet returns a ready-to-paste .gemini/settings.json hooks block.
func GeminiSettingsSnippet() string {
	return `{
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
`
}
