package guirpc

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func unsealedHistory(t *testing.T, nativeCount int) (*piWindowHistory, *windowCacheBudget) {
	t.Helper()
	rows := []map[string]any{}
	parent := ""
	for i := 0; i < nativeCount; i++ {
		id := fmt.Sprintf("native-%03d", i)
		rows = append(rows, historyRow(id, parent, "user", id))
		parent = id
	}
	file, size, leaf := newWindowFile(t, rows)
	budget := &windowCacheBudget{}
	h, err := makePiWindowHistory(file, size, leaf, nil, "view", "epoch", 0, budget, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.close)
	return h, budget
}
func capturedHead(count int) []protocol.ConversationHistoryItem {
	items := make([]protocol.ConversationHistoryItem, count)
	for i := range items {
		items[i] = protocol.ConversationHistoryItem{ID: fmt.Sprintf("live-%03d", i), OrderKey: fmt.Sprintf("z:%08x", i), Kind: "assistant", Summary: fmt.Sprintf("live-%03d", i), BodyState: "complete"}
	}
	return items
}
func TestPiWindowSnapshotOneCursorDoesNotSkipPrefixDisplacedByCapturedSuffix(t *testing.T) {
	h, budget := unsealedHistory(t, 120)
	if _, err := h.page(context.Background(), protocol.ConversationHistoryRequest{ViewID: h.view, Cursor: h.initial, Op: "initial"}); err != HistoryError("stale_view") {
		t.Fatal("unsealed H was exposed", err)
	}
	head := capturedHead(30)
	if err := h.sealWindow(17, head, nil); err != nil {
		t.Fatal(err)
	}
	head[29].Summary = "MUTATED_AFTER_H"
	first := getPage(t, h, "initial", h.initial)
	if len(first.Items) != 40 || first.Items[0].Summary != "native-110" || first.Items[39].Summary != "live-029" {
		t.Fatalf("initial suffix/prefix seam wrong: %+v", first.Items)
	}
	page := first
	seen := map[string]bool{}
	count := 0
	for {
		for _, item := range page.Items {
			if seen[item.ID] || item.Revision != 17 {
				t.Fatalf("duplicate/generation drift: %+v", item)
			}
			seen[item.ID] = true
			count++
		}
		if !page.HasMoreBefore {
			break
		}
		older := getPage(t, h, "before", page.BeforeCursor)
		if page.SnapshotSeq != 17 || older.SnapshotSeq != 17 {
			t.Fatal("history adopted a live/F watermark")
		}
		if page.AfterCursor == "" {
			restored := getPage(t, h, "after", older.AfterCursor)
			a, _ := json.Marshal(page.Items)
			b, _ := json.Marshal(restored.Items)
			if string(a) != string(b) {
				t.Fatal("after did not restore exact H seam")
			}
		}
		page = older
	}
	if count != 150 {
		t.Fatalf("displaced native prefix items lost: got=%d want150", count)
	}
	if err := h.sealWindow(18, nil, nil); err != HistoryError("stale_view") {
		t.Fatal("sealed history was relabelled")
	}
	h.close()
	if budget.used != 0 {
		t.Fatal("H snapshot cache leaked", budget.used)
	}
}
func TestPiWindowSnapshotSuffixSpansManyPagesBeforeNativeParents(t *testing.T) {
	h, _ := unsealedHistory(t, 4)
	if err := h.sealWindow(2, capturedHead(180), nil); err != nil {
		t.Fatal(err)
	}
	page := getPage(t, h, "initial", h.initial)
	if page.Items[0].Summary != "live-140" || page.Items[39].Summary != "live-179" {
		t.Fatal("newest render item not preserved")
	}
	count := len(page.Items)
	ids := map[string]bool{}
	for _, item := range page.Items {
		ids[item.ID] = true
	}
	for page.HasMoreBefore {
		page = getPage(t, h, "before", page.BeforeCursor)
		for _, item := range page.Items {
			if ids[item.ID] {
				t.Fatal("duplicated suffix cursor item")
			}
			ids[item.ID] = true
			count++
		}
	}
	if count != 184 {
		t.Fatalf("suffix/native page seam lost items %d", count)
	}
}
func TestPiWindowSnapshotNativeToolOverlayIsSameCardAndImmutableAtH(t *testing.T) {
	file, size, leaf := newWindowFile(t, []map[string]any{toolRow("native-call", "", "actual-call")})
	budget := &windowCacheBudget{}
	h, err := makePiWindowHistory(file, size, leaf, nil, "view", "source", 0, budget, false)
	if err != nil {
		t.Fatal(err)
	}
	defer h.close()
	bindings, err := h.bindActiveTools(context.Background(), []piLiveCell{toolActive("active-owner", "actual-call", true)})
	if err != nil {
		t.Fatal(err)
	}
	defer bindings.close()
	binding := bindings.byOwner["active-owner"]
	overlay := binding.item
	overlay.Summary = "completed, waiting for native persistence"
	overlay.ToolPhase = "succeeded"
	overrides := map[string]protocol.ConversationHistoryItem{overlay.ID: overlay}
	if err := h.sealWindow(9, nil, overrides); err != nil {
		t.Fatal(err)
	}
	overrides[overlay.ID] = protocol.ConversationHistoryItem{Summary: "MUTATED_AFTER_H"}
	page := getPage(t, h, "initial", h.initial)
	if len(page.Items) != 1 || page.Items[0].ID != binding.item.ID || page.Items[0].ToolID != binding.item.ID || page.Items[0].ToolPhase != "succeeded" || page.Items[0].Revision != 9 || page.Items[0].Summary != overlay.Summary {
		t.Fatalf("tool overlay duplicated/lost native ownership: %+v", page.Items)
	}
}
func TestPiWindowSnapshotEmptyNativeBranchStillPagesCapturedSuffix(t *testing.T) {
	h, _ := unsealedHistory(t, 0)
	if err := h.sealWindow(0, capturedHead(3), nil); err != nil {
		t.Fatal(err)
	}
	page := getPage(t, h, "initial", h.initial)
	if len(page.Items) != 3 || page.HasMoreBefore || page.Items[2].Summary != "live-002" {
		t.Fatal("empty native branch erased real captured suffix")
	}
}
