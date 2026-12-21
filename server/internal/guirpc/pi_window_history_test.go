package guirpc

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func newWindowFile(t *testing.T, rows []map[string]any) (*os.File, int64, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "captured.jsonl")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	leaf := ""
	for _, row := range rows {
		encoded, _ := json.Marshal(row)
		if _, err = file.Write(append(encoded, '\n')); err != nil {
			t.Fatal(err)
		}
		leaf, _ = row["id"].(string)
	}
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file, info.Size(), leaf
}
func historyRow(id, parent, role string, content any) map[string]any {
	return map[string]any{"type": "message", "id": id, "parentId": parent, "message": map[string]any{"role": role, "content": content, "timestamp": 1}}
}
func openHistory(t *testing.T, rows []map[string]any) (*piWindowHistory, *windowCacheBudget) {
	t.Helper()
	file, size, leaf := newWindowFile(t, rows)
	budget := &windowCacheBudget{}
	h, err := newPiWindowHistory(file, size, leaf, nil, "view", "epoch", 17, budget)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.close)
	return h, budget
}
func getPage(t *testing.T, h *piWindowHistory, op, cursor string) protocol.ConversationHistoryPage {
	t.Helper()
	page, err := h.page(context.Background(), protocol.ConversationHistoryRequest{ViewID: h.view, RequestID: "r", Op: op, Cursor: cursor})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(page)
	limit := protocol.ConversationPageBytes
	count := protocol.ConversationPageItems
	if op == "initial" {
		limit = protocol.ConversationInitialBytes
		count = protocol.ConversationInitialItems
	}
	if len(raw) > limit || len(page.Items) > count {
		t.Fatalf("wire=%d count=%d", len(raw), len(page.Items))
	}
	return page
}
func TestPiWindowLatestRenderBlocksAndStableBidirectionalBoundaries(t *testing.T) {
	var rows []map[string]any
	parent := ""
	for i := 0; i < 500; i++ {
		id := stringIndex(i)
		rows = append(rows, historyRow(id, parent, "user", "same-ms same text"))
		parent = id
	}
	var blocks []map[string]any
	for i := 0; i < 300; i++ {
		blocks = append(blocks, map[string]any{"type": "text", "text": "block-" + stringIndex(i)})
	}
	rows = append(rows, historyRow("assistant", parent, "assistant", blocks))
	h, budget := openHistory(t, rows)
	initial := getPage(t, h, "initial", h.initial)
	if len(initial.Items) != 40 || initial.Items[0].Summary != "block-260" || initial.Items[39].Summary != "block-299" {
		t.Fatalf("initial %+v", initial.Items)
	}
	before := getPage(t, h, "before", initial.BeforeCursor)
	if len(before.Items) != 80 || before.Items[0].Summary != "block-180" || before.Items[79].Summary != "block-259" {
		t.Fatalf("before %+v", before.Items)
	}
	after := getPage(t, h, "after", before.AfterCursor)
	a, _ := json.Marshal(initial.Items)
	b, _ := json.Marshal(after.Items)
	if string(a) != string(b) {
		t.Fatal("after did not restore exact observed page")
	}
	// Append after the captured physical boundary: fixed prefix never incorporates this live suffix.
	raw, _ := json.Marshal(historyRow("late", "assistant", "user", "MUST_NOT_ENTER_FIXED_PREFIX"))
	if _, err := h.file.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
	again := getPage(t, h, "initial", h.initial)
	c, _ := json.Marshal(again.Items)
	if string(a) != string(c) {
		t.Fatal("late append changed immutable prefix")
	}
	seen := map[string]bool{}
	page := initial
	for {
		for _, item := range page.Items {
			if seen[item.ID] {
				t.Fatal("duplicate rendered item")
			}
			seen[item.ID] = true
			if item.Revision != 17 {
				t.Fatal("history advanced revision")
			}
		}
		if !page.HasMoreBefore {
			break
		}
		page = getPage(t, h, "before", page.BeforeCursor)
	}
	if len(seen) != 800 {
		t.Fatalf("items=%d want800", len(seen))
	}
	h.close()
	if budget.used != 0 {
		t.Fatalf("cache retained=%d", budget.used)
	}
}
func TestPiWindowToolCardsPairAcrossPageCutsWithoutDuplicateResults(t *testing.T) {
	var content []map[string]any
	for i := 0; i < 300; i++ {
		content = append(content, map[string]any{"type": "toolCall", "id": "call-" + stringIndex(i), "name": "read", "arguments": map[string]any{"index": i}})
	}
	rows := []map[string]any{historyRow("user", "", "user", "start"), historyRow("assistant", "user", "assistant", content)}
	parent := "assistant"
	for i := 0; i < 300; i++ {
		id := "result-" + stringIndex(i)
		row := historyRow(id, parent, "toolResult", []map[string]any{{"type": "text", "text": "output-" + stringIndex(i)}})
		row["message"].(map[string]any)["toolCallId"] = "call-" + stringIndex(i)
		row["message"].(map[string]any)["toolName"] = "read"
		rows = append(rows, row)
		parent = id
	}
	h, _ := openHistory(t, rows)
	page := getPage(t, h, "initial", h.initial)
	if len(page.Items) != 40 || page.Items[39].Summary != "output-299" {
		t.Fatalf("tool page items=%d last=%+v", len(page.Items), page.Items[len(page.Items)-1])
	}
	item := page.Items[39]
	body, err := h.body(context.Background(), protocol.ConversationHistoryRequest{ViewID: h.view, RequestID: "body", Cursor: h.initial, BodyRef: item.BodyRef})
	if err != nil {
		t.Fatal(err)
	}
	var tool struct {
		Arguments struct {
			Index int `json:"index"`
		} `json:"arguments"`
		Output string `json:"output"`
	}
	if json.Unmarshal([]byte(body.Body), &tool) != nil || tool.Arguments.Index != 299 || tool.Output != "output-299" {
		t.Fatalf("body=%s", body.Body)
	}
	count := 0
	for {
		for _, item := range page.Items {
			count++
			if item.Kind == "tool" && item.ToolPhase != "succeeded" {
				t.Fatalf("historical completed tool is %s", item.ToolPhase)
			}
		}
		if !page.HasMoreBefore {
			break
		}
		page = getPage(t, h, "before", page.BeforeCursor)
	}
	if count != 301 {
		t.Fatalf("duplicate/missing calls: %d", count)
	}
}
func TestPiWindowBodiesAreBoundedUtf8ChunksAndCannotCrossViews(t *testing.T) {
	text := strings.Repeat("汉😀\u0000\n", 30000) + "REAL_LATEST_SENTINEL"
	h, _ := openHistory(t, []map[string]any{historyRow("latest", "", "user", text)})
	page := getPage(t, h, "initial", h.initial)
	if len(page.Items) != 1 || page.Items[0].BodyState != "deferred" {
		t.Fatal("large body not deferred")
	}
	item := page.Items[0]
	cursor := h.initial
	var joined strings.Builder
	for {
		body, err := h.body(context.Background(), protocol.ConversationHistoryRequest{ViewID: h.view, RequestID: "body", Cursor: cursor, BodyRef: item.BodyRef})
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(body)
		if len(encoded) > 32768 || !utf8.ValidString(body.Body) {
			t.Fatal("invalid body wire limit/UTF8")
		}
		joined.WriteString(body.Body)
		if body.BodyComplete {
			break
		}
		if body.BodyCursor == cursor {
			t.Fatal("body made no progress")
		}
		cursor = body.BodyCursor
	}
	if joined.String() != text {
		t.Fatal("body was clipped/duplicated")
	}
	other, _ := openHistory(t, []map[string]any{historyRow("other", "", "user", text)})
	_, err := other.body(context.Background(), protocol.ConversationHistoryRequest{ViewID: other.view, RequestID: "cross", Cursor: other.initial, BodyRef: item.BodyRef})
	if err != HistoryError("stale_view") {
		t.Fatalf("cross view body accepted: %v", err)
	}
}
func TestPiWindowOnlyCapturedActiveParentBranchIsRendered(t *testing.T) {
	rows := []map[string]any{historyRow("u", "", "user", "kept"), historyRow("dead", "u", "assistant", []map[string]any{{"type": "text", "text": "ABANDONED"}}),
		{"type": "compaction", "id": "c", "parentId": "u"}, historyRow("active", "c", "assistant", []map[string]any{{"type": "text", "text": "latest"}})}
	h, _ := openHistory(t, rows)
	page := getPage(t, h, "initial", h.initial)
	if len(page.Items) != 2 || page.Items[0].Summary != "kept" || page.Items[1].Summary != "latest" || page.HasMoreBefore {
		t.Fatalf("%+v", page)
	}
}
