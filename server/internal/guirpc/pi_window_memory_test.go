package guirpc

import (
	"context"
	"strings"
	"testing"
	"unsafe"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestHistoryClipDoesNotRetainGiantDecodedBackingString(t *testing.T) {
	source := strings.Repeat("界", 1<<18)
	clipped := clipHistoryUTF8(source, protocol.ConversationSummaryBytes)
	if len(clipped) > protocol.ConversationSummaryBytes || !strings.HasPrefix(source, clipped) {
		t.Fatal("clip changed content/budget")
	}
	start := uintptr(unsafe.Pointer(unsafe.StringData(source)))
	pointer := uintptr(unsafe.Pointer(unsafe.StringData(clipped)))
	if pointer >= start && pointer < start+uintptr(len(source)) {
		t.Fatal("1KiB cached summary retains giant native backing allocation")
	}
}
func TestPiWindowCloseKeepsInFlightSourceBytesCharged(t *testing.T) {
	h, budget := openHistory(t, []map[string]any{historyRow("row", "", "user", "native source")})
	if err := h.beginRead(); err != nil {
		t.Fatal(err)
	}
	before := budget.used
	h.close()
	if before == 0 || budget.used != before {
		t.Fatalf("retired in-flight data was uncharged early: before=%d now=%d", before, budget.used)
	}
	if h.beginRead() != HistoryError("stale_view") {
		t.Fatal("closed source accepted a new reader")
	}
	h.endRead()
	if budget.used != 0 {
		t.Fatalf("final reader leaked source charge: %d", budget.used)
	}
}
func TestPiWindowReadCloneCannotExceedGlobalCacheBudget(t *testing.T) {
	h, budget := openHistory(t, []map[string]any{historyRow("row", "", "user", "native source")})
	held := int64(64<<20) - budget.used
	if !budget.reserve(held) {
		t.Fatal("fixture reserve")
	}
	_, err := h.page(context.Background(), protocol.ConversationHistoryRequest{ViewID: h.view, RequestID: "read", Op: "initial", Cursor: h.initial})
	if err != HistoryError("too_large") {
		t.Fatalf("in-flight cursor clone exceeded shared budget: %v", err)
	}
	budget.release(held)
	h.close()
	if budget.used != 0 {
		t.Fatal("failed read leaked a reader/cache reservation", budget.used)
	}
}
