package cursorprovider

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAll34VersionedNativeBranchesUseCommonACPExecutionShape(t *testing.T) {
	// The public versioned inventory is a shared specification input, not the
	// independent tester's private data. The Agent itself emits normalized ACP.
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "blueprints", "evidence", "cursor", "native-output-inventory.json"))
	if err != nil {
		t.Fatal(err)
	}
	var inventory struct {
		Modules []struct {
			Module string   `json:"module"`
			Cases  []string `json:"native_tool_cases"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(data, &inventory); err != nil {
		t.Fatal(err)
	}
	cases := []string{}
	for _, module := range inventory.Modules {
		if module.Module == "./src/acp/tool-call-presentation.ts" {
			cases = module.Cases
		}
	}
	if len(cases) != 34 {
		t.Fatal("native inventory changed; adaptation needs a new version review")
	}
	m := testMapper(t)
	seen := map[string]bool{}
	for _, name := range cases {
		if seen[name] {
			t.Fatal("duplicate inventory branch")
		}
		seen[name] = true
		update, _ := json.Marshal(map[string]any{"sessionUpdate": "tool_call", "toolCallId": uuid(), "title": name, "status": "completed", "rawInput": []any{"synthetic"}, "rawOutput": map[string]any{"result": map[string]any{"case": "success", "value": map[string]any{}}}})
		cards, err := m.MapTool(update)
		if err != nil || len(cards) != 1 || cards[0].Type != "ToolExecutionCard" || cards[0].Body.(ToolBody).Status != "succeeded" {
			t.Fatalf("branch %s did not map through common execution path", name)
		}
	}
}
