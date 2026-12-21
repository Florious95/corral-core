package guirpc

// Native prefix capture is independent of legacy hydration and never cancels a healthy bridge on failure.
// @consumes internal/bridge
// @contract
// @pre verified Pi RPC owner, confirmed native session metadata, bounded same-owner active-state freezer
// @post file limit/real leaf/native suffix/F are fixed; H is assigned later by the projection owner
// @err identity/path/record/budget loss returns a closed local source failure; caller closes its capture
// @inv no get_messages, guessed session path, latest-leaf page rescan, input lock over reply or hidden native cancel

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/agentmirror/agentmirror/internal/guitrace"
	"os"
	"path/filepath"

	"github.com/agentmirror/agentmirror/internal/bridge"
)

type piCapturedPrefix struct {
	file            *os.File
	limit           int64
	id, path, epoch string
	process         bridge.NativeProcess
	generation      uint64
	cut             nativeIngressCut
	budget          *windowCacheBudget
	charged         int64
}

func (p *piCapturedPrefix) close() {
	if p.file != nil {
		_ = p.file.Close()
		p.file = nil
	}
	if p.charged != 0 {
		p.budget.release(p.charged)
		p.charged = 0
	}
	p.cut.data = nil
}

func lastPiEntryAt(ctx context.Context, file *os.File, limit int64) (string, error) {
	reader := &reverseJSONL{file: file, offset: limit}
	for {
		raw, err := reader.next(ctx)
		if err == io.EOF {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		var entry piSessionEntry
		if json.Unmarshal(raw, &entry) == nil && entry.Type != "session" && entry.ID != "" {
			return entry.ID, nil
		}
	}
}
func validatePiPrefixHeader(file *os.File, limit int64, id, cwd string) error {
	reader := bufio.NewReader(io.NewSectionReader(file, 0, limit))
	line, err := reader.ReadSlice('\n')
	if err != nil && err != io.EOF {
		return HistoryError("source_unavailable")
	}
	var header piSessionEntry
	if json.Unmarshal(line, &header) != nil || header.Type != "session" || header.ID != id || filepath.Clean(header.CWD) != filepath.Clean(cwd) {
		return HistoryError("source_unavailable")
	}
	return nil
}

func (s *session) capturePiPrefix(ctx context.Context, budget *windowCacheBudget, freeze func(uint64) (any, error)) (capture *piCapturedPrefix, err error) {
	phase := "verified_owner"
	var knownID, knownPath bool
	var fixedBytes int64
	defer func() {
		if err != nil {
			guitrace.Log(slog.LevelWarn, "prefix_capture_failed", slog.String("phase", phase), slog.Bool("session_id_known", knownID), slog.Bool("path_known", knownPath), slog.Int64("fixed_bytes", fixedBytes), slog.Bool("context_done", ctx.Err() != nil))
		}
	}()
	if freeze == nil || !filepath.IsAbs(s.pane.CWD) {
		return nil, HistoryError("source_unavailable")
	}
	process, err := s.verifiedPi(ctx)
	if err != nil {
		return nil, HistoryError("source_unavailable")
	}
	s.w.mu.Lock()
	id, path := s.w.sessionID, s.w.sessionFile
	generation := s.w.sourceGeneration.Load()
	s.w.mu.Unlock()
	knownID, knownPath = id != "", path != ""
	phase = "session_identity"
	if id == "" {
		return nil, HistoryError("source_unavailable")
	}
	p := &piCapturedPrefix{id: id, path: path, process: process, generation: generation, budget: budget}
	defer func() {
		if err != nil {
			p.close()
		}
	}()
	since := ""
	phase = "fixed_file"
	if path != "" {
		if !filepath.IsAbs(path) {
			return nil, HistoryError("source_unavailable")
		}
		p.file, err = openPiSession(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, HistoryError("source_unavailable")
		}
		if p.file != nil {
			stat, statErr := p.file.Stat()
			if statErr != nil {
				return nil, HistoryError("source_unavailable")
			}
			p.limit = stat.Size()
			fixedBytes = p.limit
			phase = "file_header"
			if err = validatePiPrefixHeader(p.file, p.limit, id, s.pane.CWD); err != nil {
				return nil, err
			}
			phase = "file_leaf"
			since, err = lastPiEntryAt(ctx, p.file, p.limit)
			if err != nil {
				return nil, HistoryError("source_unavailable")
			}
		}
	}
	owner := fmt.Sprintf("pi:%d:%s:%s:%d", process.PID, process.Started, id, generation)
	digest := sha256.Sum256([]byte(owner))
	p.epoch = hex.EncodeToString(digest[:16])
	phase = "marker_query_fence"
	p.cut, err = s.w.capturePiCut(ctx, owner, since, func(ordinal uint64) (any, error) {
		if s.w.sourceGeneration.Load() != generation {
			return nil, HistoryError("stale_view")
		}
		return freeze(ordinal)
	})
	if err != nil {
		return nil, historyContextErrorOrSource(err)
	}
	phase = "marker_identity"
	var marker struct {
		ID   string `json:"sessionId"`
		File string `json:"sessionFile"`
	}
	if json.Unmarshal(p.cut.marker, &marker) != nil || marker.ID != id || marker.File != path || s.w.sourceGeneration.Load() != generation {
		return nil, HistoryError("stale_view")
	}
	phase = "owner_recheck"
	current, verifyErr := s.verifiedPi(ctx)
	if verifyErr != nil || current.PID != process.PID || current.Started != process.Started || s.w.sourceGeneration.Load() != generation {
		return nil, HistoryError("stale_view")
	}
	if p.file != nil {
		before, statErr := p.file.Stat()
		now, pathErr := os.Stat(path)
		if statErr != nil || pathErr != nil || !os.SameFile(before, now) || before.Size() < p.limit {
			return nil, HistoryError("stale_view")
		}
	}
	phase = "cache_charge"
	p.charged = int64(len(p.cut.data) + len(p.cut.marker) + 512)
	if !budget.reserve(p.charged) {
		p.charged = 0
		return nil, HistoryError("too_large")
	}
	return p, nil
}
func historyContextErrorOrSource(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return historyContextError(err)
	}
	var local HistoryError
	if errors.As(err, &local) {
		return local
	}
	return HistoryError("source_unavailable")
}

// history transfers only this captured FD. The source owner supplies its real H, never F or legacy seq.
func (p *piCapturedPrefix) history(view string, snapshot uint64) (*piWindowHistory, error) {
	return p.consume(view, snapshot, true)
}
func (p *piCapturedPrefix) prepare(view string) (*piWindowHistory, error) {
	return p.consume(view, 0, false)
}
func (p *piCapturedPrefix) consume(view string, snapshot uint64, sealed bool) (*piWindowHistory, error) {
	var native struct {
		Entries []piSessionEntry `json:"entries"`
		Leaf    json.RawMessage  `json:"leafId"`
	}
	if json.Unmarshal(p.cut.data, &native) != nil || len(native.Leaf) == 0 {
		return nil, HistoryError("source_unavailable")
	}
	leaf := ""
	if string(native.Leaf) != "null" && json.Unmarshal(native.Leaf, &leaf) != nil {
		return nil, HistoryError("source_unavailable")
	}
	history, err := makePiWindowHistory(p.file, p.limit, leaf, native.Entries, view, p.epoch, snapshot, p.budget, sealed)
	if err != nil {
		return nil, err
	}
	p.file = nil // ownership transferred; close() below releases only the serialized capture cache charge
	p.close()
	return history, nil
}
