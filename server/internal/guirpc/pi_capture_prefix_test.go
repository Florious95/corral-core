package guirpc

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestPiCapturedPrefixFixedFileLimitAndNativeSuffixTransfer(t *testing.T) {
	cwd := t.TempDir()
	file, limit, _ := newWindowFile(t, []map[string]any{{"type": "session", "version": 3, "id": "native-session", "cwd": cwd}, historyRow("u1", "", "user", "first")})
	if err := validatePiPrefixHeader(file, limit, "native-session", cwd); err != nil {
		t.Fatal(err)
	}
	late, _ := json.Marshal(historyRow("physical-after-limit", "u1", "user", "not in captured native branch"))
	_, _ = file.Write(append(late, '\n'))
	last, err := lastPiEntryAt(context.Background(), file, limit)
	if err != nil || last != "u1" {
		t.Fatalf("captured physical prefix drifted: %s %v", last, err)
	}
	extra := historyRow("native-suffix", "u1", "assistant", []map[string]any{{"type": "text", "text": "actual in-memory suffix"}})
	raw, _ := json.Marshal(map[string]any{"entries": []any{extra}, "leafId": "native-suffix"})
	budget := &windowCacheBudget{}
	charge := int64(len(raw) + 512)
	if !budget.reserve(charge) {
		t.Fatal("fixture charge")
	}
	prefix := &piCapturedPrefix{file: file, limit: limit, epoch: "verified-source", cut: nativeIngressCut{ordinal: 99, data: raw}, budget: budget, charged: charge}
	history, err := prefix.history("view", 7)
	if err != nil {
		t.Fatal(err)
	}
	defer history.close()
	if prefix.file != nil || prefix.charged != 0 || len(prefix.cut.data) != 0 {
		t.Fatal("capture ownership was not transferred/released")
	}
	page := getPage(t, history, "initial", history.initial)
	if page.SnapshotSeq != 7 || len(page.Items) != 2 || page.Items[0].Summary != "first" || page.Items[1].Summary != "actual in-memory suffix" {
		t.Fatalf("F was mistaken for H or physical future leaked: %+v", page)
	}
	history.close()
	if budget.used != 0 {
		t.Fatalf("capture/page resources leaked %d", budget.used)
	}
}
func TestPiCapturedPrefixInvalidIdentityOrMissingLeafNeverBecomesEmptySuccess(t *testing.T) {
	cwd := t.TempDir()
	file, limit, _ := newWindowFile(t, []map[string]any{{"type": "session", "version": 3, "id": "real", "cwd": cwd}})
	for _, pair := range [][2]string{{"other", cwd}, {"real", cwd + "/other"}} {
		if validatePiPrefixHeader(file, limit, pair[0], pair[1]) == nil {
			t.Fatal("header ownership was guessed")
		}
	}
	for i, raw := range []string{`{"entries":[]}`, `{"entries":[],"leafId":5}`, `{"entries":[],"leafId":{}}`} {
		budget := &windowCacheBudget{}
		charge := int64(len(raw))
		if !budget.reserve(charge) {
			t.Fatal("fixture charge")
		}
		capture := &piCapturedPrefix{epoch: "source", cut: nativeIngressCut{data: []byte(raw)}, budget: budget, charged: charge}
		if _, err := capture.history(fmt.Sprint(i), 0); err == nil {
			t.Fatal("malformed native leaf became complete empty history")
		}
		capture.close()
		if budget.used != 0 {
			t.Fatal("failed capture resources leaked")
		}
	}
}
