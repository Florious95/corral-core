package guirpc

// Fixed-prefix Pi pages walk the captured parent chain and keep only bounded cursor metadata.
// @consumes internal/protocol
// @contract
// @pre exact native file/limit/leaf captured by the marker/query input fence; source epoch checked by caller
// @post latest render items and reversible observed page boundaries; no whole-history message tree
// @err stale/expired/oversize/unavailable pages return typed local errors, never cancel the native bridge
// @inv file positions/body locators are authenticated and never become client-chosen host paths

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

// HistoryError is a closed local page failure code; it carries no native stderr/path or payload.
type HistoryError string

// Error returns only the closed error code.
func (e HistoryError) Error() string { return string(e) }

type windowCacheBudget struct {
	mu            sync.Mutex
	used          int64
	resolverSlots chan struct{} // shared across Manager sources, allocated only on demand
}

func (b *windowCacheBudget) reserve(bytes int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if bytes > 64<<20-b.used {
		return false
	}
	b.used += bytes
	return true
}
func (b *windowCacheBudget) release(bytes int64) { b.mu.Lock(); b.used -= bytes; b.mu.Unlock() }
func (b *windowCacheBudget) acquireResolver(ctx context.Context) error {
	b.mu.Lock()
	if b.resolverSlots == nil {
		b.resolverSlots = make(chan struct{}, 4)
	}
	slots := b.resolverSlots
	b.mu.Unlock()
	select {
	case slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (b *windowCacheBudget) releaseResolver() { <-b.resolverSlots }

type piBodyLocation struct {
	End    int64           `json:"end"`
	Extra  int             `json:"extra"` // -1=file; nonnegative indexes only this immutable captured native suffix
	Entry  string          `json:"entry"` // digest of supported native entry identity, not text/time
	Index  int             `json:"index"`
	Result *piBodyLocation `json:"result,omitempty"`
}

// MarshalJSON keeps private authenticated offsets fixed-width, including nested Result.
// @contract
// @pre End is an internal nonnegative int64 position
// @post opaque end is a fixed 16-character lowercase hex string
// @err negative position returns stale_view
// @inv seek semantics, locator identity and HMAC signing remain unchanged
func (location piBodyLocation) MarshalJSON() ([]byte, error) {
	if location.End < 0 {
		return nil, HistoryError("stale_view")
	}
	type plain piBodyLocation
	return json.Marshal(struct {
		End string `json:"end"`
		*plain
	}{fmt.Sprintf("%016x", location.End), (*plain)(&location)})
}

// UnmarshalJSON accepts only canonical nonnegative int64 positions, including nested Result.
// @contract
// @pre authenticated private locator JSON, not a client-selected host path
// @post exact int64 restored without truncation or modulo
// @err malformed, noncanonical or out-of-range end returns stale_view
// @inv unknown fields are rejected and existing HMAC/view verification stays in force
func (location *piBodyLocation) UnmarshalJSON(raw []byte) error {
	type plain piBodyLocation
	var decoded plain
	wire := struct {
		End string `json:"end"`
		*plain
	}{plain: &decoded}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&wire) != nil || len(wire.End) != 16 {
		return HistoryError("stale_view")
	}
	end, err := strconv.ParseUint(wire.End, 16, 63)
	if err != nil || fmt.Sprintf("%016x", end) != wire.End {
		return HistoryError("stale_view")
	}
	decoded.End = int64(end)
	*location = piBodyLocation(decoded)
	return nil
}

type piToolResult struct {
	location      piBodyLocation
	summary, name string
	failed        bool
}
type piHistoryPosition struct {
	end       int64
	leaf      string
	exclusive int
	results   map[string]piToolResult
	headEnd   int // exclusive immutable captured live-suffix index, before continuing into native parents
}
type piHistoryCursor struct {
	position      piHistoryPosition
	initial       bool
	after, before string
	charge        int64
	lastUse       time.Time
}

type piWindowHistory struct {
	mu          sync.Mutex
	file        *os.File
	extras      []piSessionEntry
	extraIDs    map[string]int
	view, epoch string
	snapshot    uint64
	limit       int64
	secret      [32]byte
	pages       map[string]*piHistoryCursor
	initial     string
	budget      *windowCacheBudget
	charged     int64
	closed      bool
	readers     int // cache remains charged while a cancelled in-flight read still owns immutable source data
	sealed      bool
	head        []protocol.ConversationHistoryItem
	overrides   map[string]protocol.ConversationHistoryItem
	beforeNext  func(context.Context) error // nil in production; controlled native-read boundary in scoped tests
}

func newPiWindowHistory(file *os.File, limit int64, leaf string, extra []piSessionEntry, view, epoch string, snapshot uint64, budget *windowCacheBudget) (*piWindowHistory, error) {
	return makePiWindowHistory(file, limit, leaf, extra, view, epoch, snapshot, budget, true)
}

func makePiWindowHistory(file *os.File, limit int64, leaf string, extra []piSessionEntry, view, epoch string, snapshot uint64, budget *windowCacheBudget, sealed bool) (*piWindowHistory, error) {
	h := &piWindowHistory{file: file, extras: extra, extraIDs: make(map[string]int), view: view, epoch: epoch, snapshot: snapshot, limit: limit, pages: make(map[string]*piHistoryCursor), budget: budget, sealed: sealed}
	if _, err := rand.Read(h.secret[:]); err != nil {
		return nil, HistoryError("source_unavailable")
	}
	charge := int64(1024)
	for i, e := range extra {
		if e.ID == "" {
			continue
		}
		if _, duplicate := h.extraIDs[e.ID]; duplicate {
			return nil, HistoryError("source_unavailable")
		}
		h.extraIDs[e.ID] = i
		charge += int64(len(e.Message) + len(e.Content) + len(e.ID) + len(e.ParentID) + len(e.Name) + len(e.CWD) + len(e.Timestamp) + 256)
	}
	h.initial = newStreamID() + newStreamID()
	start := piHistoryPosition{end: limit, leaf: leaf, exclusive: -1, results: make(map[string]piToolResult)}
	charge += positionCharge(start)
	if !budget.reserve(charge) {
		return nil, HistoryError("too_large")
	}
	h.charged = charge
	h.pages[h.initial] = &piHistoryCursor{position: start, initial: true, lastUse: time.Now(), charge: positionCharge(start)}
	return h, nil
}
func positionCharge(p piHistoryPosition) int64 {
	n := int64(len(p.leaf) + 512)
	for id, r := range p.results {
		n += int64(len(id) + len(r.summary) + len(r.name) + len(r.location.Entry) + 512)
	}
	return n
}
func clonePosition(p piHistoryPosition) piHistoryPosition {
	copy := p
	copy.results = make(map[string]piToolResult, len(p.results))
	for id, r := range p.results {
		copy.results[id] = r
	}
	return copy
}
func nativeIdentity(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}

func (h *piWindowHistory) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	if h.file != nil {
		_ = h.file.Close()
	}
	h.releaseClosedLocked()
}
func (h *piWindowHistory) releaseClosedLocked() {
	if h.closed && h.readers == 0 {
		h.budget.release(h.charged)
		h.charged = 0
		h.pages = nil
		h.extras = nil
		h.extraIDs = nil
		h.head = nil
		h.overrides = nil
	}
}
func (h *piWindowHistory) beginRead() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return HistoryError("stale_view")
	}
	h.readers++
	return nil
}
func (h *piWindowHistory) endRead() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.readers--
	h.releaseClosedLocked()
}

func (h *piWindowHistory) next(ctx context.Context, p piHistoryPosition) (piSessionEntry, piBodyLocation, piHistoryPosition, error) {
	if h.beforeNext != nil {
		if err := h.beforeNext(ctx); err != nil {
			return piSessionEntry{}, piBodyLocation{}, p, err
		}
	}
	if err := ctx.Err(); err != nil {
		return piSessionEntry{}, piBodyLocation{}, p, historyContextError(err)
	}
	if p.leaf == "" {
		return piSessionEntry{}, piBodyLocation{}, p, io.EOF
	}
	if index, ok := h.extraIDs[p.leaf]; ok {
		e := h.extras[index]
		next := p
		next.leaf = e.ParentID
		next.exclusive = -1
		return e, piBodyLocation{Extra: index, Entry: nativeIdentity(e.ID)}, next, nil
	}
	if h.file == nil {
		return piSessionEntry{}, piBodyLocation{}, p, HistoryError("source_unavailable")
	}
	reader := &reverseJSONL{file: h.file, offset: p.end}
	for {
		end := reader.offset + int64(len(reader.buffer))
		raw, err := reader.next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return piSessionEntry{}, piBodyLocation{}, p, historyContextError(ctx.Err())
			}
			return piSessionEntry{}, piBodyLocation{}, p, HistoryError("source_unavailable")
		}
		var e piSessionEntry
		if json.Unmarshal(raw, &e) != nil {
			continue
		}
		if e.ID != p.leaf {
			continue
		} // only the authoritative captured parent, never an abandoned branch
		next := p
		next.end = reader.offset + int64(len(reader.buffer))
		next.leaf = e.ParentID
		next.exclusive = -1
		return e, piBodyLocation{End: end, Extra: -1, Entry: nativeIdentity(e.ID)}, next, nil
	}
}

func summarizeNativeContent(raw json.RawMessage) (string, error) {
	summary := ""
	parts := 0
	_, err := visitContent(raw, func(_ int, b nativeContentBlock) error {
		if b.Type != "text" {
			return nil
		}
		if parts > 0 && len(summary) < protocol.ConversationSummaryBytes {
			summary += "\n"
		}
		parts++
		summary += clipHistoryUTF8(b.Text, protocol.ConversationSummaryBytes-len(summary))
		return nil
	})
	return summary, err
}

func (h *piWindowHistory) bodyToken(location piBodyLocation) string {
	return h.signToken("item", location)
}
func (h *piWindowHistory) item(e piSessionEntry, location piBodyLocation, block nativeRenderBlock, results map[string]piToolResult) protocol.ConversationHistoryItem {
	item := block.item
	item.ID = nativeIdentity(e.ID + "\x00" + stringIndex(block.index))
	item.Revision = h.snapshot
	// Encoded offsets/extra ordinal establish native append order without guessing timestamps/text.
	order := location.End
	if location.Extra >= 0 {
		order = (1 << 62) + int64(location.Extra)
	}
	item.OrderKey = orderKey(order, block.index)
	location.Index = block.index
	if block.callID != "" {
		item.ToolID = item.ID
		if result, ok := results[nativeIdentity(block.callID)]; ok {
			item.Summary = result.summary
			item.ToolPhase = "succeeded"
			if result.failed {
				item.ToolPhase = "failed"
			}
			loc := result.location
			location.Result = &loc
		}
	}
	if item.BodyState == "deferred" {
		item.BodyRef = h.bodyToken(location)
	}
	if override, exists := h.overrides[item.ID]; exists {
		return override
	}
	return item
}

func (h *piWindowHistory) page(ctx context.Context, request protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error) {
	if err := h.beginRead(); err != nil {
		return protocol.ConversationHistoryPage{}, err
	}
	defer h.endRead()
	h.mu.Lock()
	h.pruneLocked(time.Now())
	cursor := h.pages[request.Cursor]
	if h.closed || !h.sealed {
		h.mu.Unlock()
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	if cursor == nil || time.Since(cursor.lastUse) > 10*time.Minute {
		h.mu.Unlock()
		return protocol.ConversationHistoryPage{}, HistoryError("cursor_expired")
	}
	if request.ViewID != h.view {
		h.mu.Unlock()
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	cursor.lastUse = time.Now()
	readCharge := positionCharge(cursor.position)
	if !h.budget.reserve(readCharge) {
		h.mu.Unlock()
		return protocol.ConversationHistoryPage{}, HistoryError("too_large")
	}
	defer h.budget.release(readCharge)
	position := clonePosition(cursor.position)
	initial := cursor.initial
	after := cursor.after
	if cursor.before == "" || h.pages[cursor.before] == nil {
		cursor.before = newStreamID() + newStreamID()
	}
	beforeID := cursor.before
	h.mu.Unlock()
	page := h.pageBase(request)
	maxItems, maxBytes := protocol.ConversationPageItems, protocol.ConversationPageBytes
	if initial {
		maxItems, maxBytes = protocol.ConversationInitialItems, protocol.ConversationInitialBytes
	}
	page.BeforeCursor = beforeID
	page.HasMoreBefore = true
	page.AfterCursor = after
	page.HasMoreAfter = after != ""
	var newest []protocol.ConversationHistoryItem
	done := false
	for !done && (position.headEnd > 0 || position.leaf != "") {
		if len(newest) >= maxItems {
			break
		}
		if err := ctx.Err(); err != nil {
			return page, historyContextError(err)
		}
		if position.headEnd > 0 {
			if len(newest) >= maxItems {
				break
			}
			item := h.head[position.headEnd-1]
			trial := append(newest, item)
			page.Items = ascendingHistoryItems(trial)
			encoded, encodeErr := json.Marshal(page)
			if encodeErr != nil || len(encoded) > maxBytes {
				if len(newest) == 0 {
					return page, HistoryError("too_large")
				}
				break
			}
			newest = trial
			position.headEnd--
			continue
		}
		entry, location, next, err := h.next(ctx, position)
		if err != nil {
			return page, err
		}
		var message nativeMessage
		if entry.Type == "message" && json.Unmarshal(entry.Message, &message) != nil {
			return page, HistoryError("source_unavailable")
		}
		if message.Role == "toolResult" {
			if message.ToolCallID == "" {
				return page, HistoryError("source_unavailable")
			}
			summary, err := summarizeNativeContent(message.Content)
			if err != nil {
				return page, HistoryError("source_unavailable")
			}
			key := nativeIdentity(message.ToolCallID)
			if _, exists := position.results[key]; exists {
				return page, HistoryError("source_unavailable")
			}
			position.results[key] = piToolResult{location: location, summary: summary, name: clipHistoryUTF8(message.ToolName, 256), failed: message.IsError}
			if positionCharge(position) > 64<<20 {
				return page, HistoryError("too_large")
			}
			next.results = position.results
			position = next
			continue
		}
		// Keep only the newest candidate blocks needed for this page, even within one huge assistant turn.
		slots := maxItems - len(newest) + 1
		blocks := make([]nativeRenderBlock, 0, slots)
		err = renderPiEntry(entry, func(b nativeRenderBlock) error {
			if position.exclusive >= 0 && b.index >= position.exclusive {
				return nil
			}
			blocks = append(blocks, b)
			if len(blocks) > slots {
				copy(blocks, blocks[1:])
				blocks = blocks[:slots]
			}
			return nil
		})
		if err != nil {
			return page, HistoryError("source_unavailable")
		}
		for i := len(blocks) - 1; i >= 0; i-- {
			block := blocks[i]
			if len(newest) >= maxItems {
				done = true
				break
			}
			item := h.item(entry, location, block, position.results)
			trial := append(newest, item)
			page.Items = ascendingHistoryItems(trial)
			encoded, err := json.Marshal(page)
			if err != nil || len(encoded) > maxBytes {
				if len(newest) == 0 {
					return page, HistoryError("too_large")
				}
				done = true
				break
			}
			newest = trial
			if block.callID != "" {
				delete(position.results, nativeIdentity(block.callID))
			}
			// Resume this same entry strictly before the oldest already adopted block.
			position.end = location.End
			if location.Extra >= 0 {
				position.end = next.end
			}
			position.leaf = entry.ID
			position.exclusive = block.index
		}
		if done {
			break
		}
		next.results = position.results
		position = next
		if len(newest) >= maxItems {
			done = true
		}
	}
	page.Items = ascendingHistoryItems(newest)
	if position.headEnd == 0 && position.leaf == "" {
		if len(position.results) > 0 {
			return page, HistoryError("source_unavailable")
		}
		page.BeforeCursor = ""
		page.HasMoreBefore = false
	}
	if ctx.Err() != nil {
		return page, historyContextError(ctx.Err())
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return page, HistoryError("stale_view")
	}
	// Cache boundaries only; never retain page JSON or body trees. Access-driven eviction is added at registry scope.
	if page.HasMoreBefore && h.pages[beforeID] == nil {
		charge := positionCharge(position)
		for !h.budget.reserve(charge) {
			if !h.evictOldestLocked(request.Cursor) {
				return page, HistoryError("too_large")
			}
		}
		h.charged += charge
		h.pages[beforeID] = &piHistoryCursor{position: clonePosition(position), after: request.Cursor, charge: charge, lastUse: time.Now()}
	}
	return page, nil
}
func historyContextError(err error) error {
	if errors.Is(err, context.Canceled) {
		return HistoryError("cancelled")
	}
	return HistoryError("deadline")
}
func (h *piWindowHistory) pruneLocked(now time.Time) {
	for id, cursor := range h.pages {
		if now.Sub(cursor.lastUse) > 10*time.Minute {
			delete(h.pages, id)
			h.charged -= cursor.charge
			h.budget.release(cursor.charge)
		}
	}
}
func (h *piWindowHistory) evictOldestLocked(keep string) bool {
	id := ""
	var oldest time.Time
	for key, cursor := range h.pages {
		if key != keep && (id == "" || cursor.lastUse.Before(oldest)) {
			id = key
			oldest = cursor.lastUse
		}
	}
	if id == "" {
		return false
	}
	cursor := h.pages[id]
	delete(h.pages, id)
	h.charged -= cursor.charge
	h.budget.release(cursor.charge)
	return true
}
func (h *piWindowHistory) verifyToken(domain, token string, out any) error {
	if len(token) > 4096 {
		return HistoryError("stale_view")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return HistoryError("stale_view")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return HistoryError("stale_view")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return HistoryError("stale_view")
	}
	mac := hmac.New(sha256.New, h.secret[:])
	mac.Write([]byte(domain))
	mac.Write(raw)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return HistoryError("stale_view")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(out) != nil {
		return HistoryError("stale_view")
	}
	return nil
}
func (h *piWindowHistory) signToken(domain string, value any) string {
	raw, _ := json.Marshal(value)
	mac := hmac.New(sha256.New, h.secret[:])
	mac.Write([]byte(domain))
	mac.Write(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func (h *piWindowHistory) readLocation(ctx context.Context, location piBodyLocation) (piSessionEntry, error) {
	if ctx.Err() != nil {
		return piSessionEntry{}, historyContextError(ctx.Err())
	}
	var entry piSessionEntry
	if location.Extra >= 0 {
		if location.Extra >= len(h.extras) {
			return entry, HistoryError("stale_view")
		}
		entry = h.extras[location.Extra]
	} else {
		if h.file == nil || location.End < 0 || location.End > h.limit {
			return entry, HistoryError("stale_view")
		}
		reader := &reverseJSONL{file: h.file, offset: location.End}
		raw, err := reader.next(ctx)
		if err != nil || json.Unmarshal(raw, &entry) != nil {
			return entry, HistoryError("source_unavailable")
		}
	}
	if nativeIdentity(entry.ID) != location.Entry {
		return entry, HistoryError("stale_view")
	}
	return entry, nil
}
func nativeFullText(content json.RawMessage) (string, error) {
	var result strings.Builder
	parts := 0
	_, err := visitContent(content, func(_ int, b nativeContentBlock) error {
		if b.Type == "text" {
			if parts > 0 {
				result.WriteByte('\n')
			}
			result.WriteString(b.Text)
			parts++
		}
		return nil
	})
	return result.String(), err
}
func nativeBody(entry piSessionEntry, index int) (string, json.RawMessage, error) {
	entry = normalizeRenderedEntry(entry)
	var message nativeMessage
	if json.Unmarshal(entry.Message, &message) != nil {
		return "", nil, HistoryError("source_unavailable")
	}
	if message.Role != "assistant" {
		text, err := nativeFullText(message.Content)
		return text, nil, err
	}
	raw := bytes.TrimSpace(message.Content)
	if len(raw) > 0 && raw[0] == '"' {
		text, err := nativeFullText(raw)
		return text, nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('[') {
		return "", nil, HistoryError("source_unavailable")
	}
	at := 0
	for decoder.More() {
		var block struct {
			Type      string          `json:"type"`
			Text      string          `json:"text"`
			Thinking  string          `json:"thinking"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if decoder.Decode(&block) != nil {
			return "", nil, HistoryError("source_unavailable")
		}
		if at == index {
			switch block.Type {
			case "text":
				return block.Text, nil, nil
			case "thinking":
				return block.Thinking, nil, nil
			case "toolCall":
				if block.Arguments == nil {
					block.Arguments = json.RawMessage(`null`)
				}
				return "", block.Arguments, nil
			}
			return "", nil, HistoryError("source_unavailable")
		}
		at++
	}
	if at == index && message.ErrorMessage != "" {
		return message.ErrorMessage, nil, nil
	}
	return "", nil, HistoryError("source_unavailable")
}

type piBodyCursor struct {
	Reference string `json:"reference"`
	Offset    int    `json:"offset"`
}

func (h *piWindowHistory) body(ctx context.Context, request protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error) {
	if err := h.beginRead(); err != nil {
		return protocol.ConversationHistoryPage{}, err
	}
	defer h.endRead()
	h.mu.Lock()
	closed := h.closed || !h.sealed
	h.mu.Unlock()
	if closed || request.ViewID != h.view {
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	var location piBodyLocation
	if err := h.verifyToken("item", request.BodyRef, &location); err != nil {
		return protocol.ConversationHistoryPage{}, err
	}
	entry, err := h.readLocation(ctx, location)
	if err != nil {
		return protocol.ConversationHistoryPage{}, err
	}
	full, arguments, err := nativeBody(entry, location.Index)
	if err != nil {
		return protocol.ConversationHistoryPage{}, HistoryError("source_unavailable")
	}
	if arguments != nil {
		if location.Result != nil {
			result, err := h.readLocation(ctx, *location.Result)
			if err != nil {
				return protocol.ConversationHistoryPage{}, err
			}
			full, _, err = nativeBody(result, 0)
			if err != nil {
				return protocol.ConversationHistoryPage{}, HistoryError("source_unavailable")
			}
		}
		body, _ := json.Marshal(struct {
			Arguments json.RawMessage `json:"arguments"`
			Output    string          `json:"output"`
		}{arguments, full})
		full = string(body)
	}
	return h.bodyText(ctx, request, full)
}

// Source disclosure is part of the encoded byte budget, never a post-packing mutation.
func (h *piWindowHistory) pageBase(request protocol.ConversationHistoryRequest) protocol.ConversationHistoryPage {
	page := protocol.ConversationHistoryPage{RequestID: request.RequestID, ViewID: h.view, SourceEpoch: h.epoch, SnapshotSeq: h.snapshot, Items: []protocol.ConversationHistoryItem{}, HistorySupport: "complete"}
	return page
}

// bodyText shares complete-envelope/UTF-8 chunking between immutable native and typed live bodies.
// Caller owns a history reader lease and the full body's cache charge until this call returns.
func (h *piWindowHistory) bodyText(ctx context.Context, request protocol.ConversationHistoryRequest, full string) (protocol.ConversationHistoryPage, error) {
	if ctx.Err() != nil {
		return protocol.ConversationHistoryPage{}, historyContextError(ctx.Err())
	}
	offset := 0
	if request.Cursor != h.initial {
		var cursor piBodyCursor
		if err := h.verifyToken("chunk", request.Cursor, &cursor); err != nil {
			return protocol.ConversationHistoryPage{}, err
		}
		if cursor.Reference != nativeIdentity(request.BodyRef) {
			return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
		}
		offset = cursor.Offset
	}
	if offset < 0 || offset > len(full) || (offset < len(full) && !utf8.RuneStart(full[offset])) {
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	base := h.pageBase(request)
	base.BodyRef = request.BodyRef
	remaining := full[offset:]
	low, high := 0, len(remaining)
	if high > protocol.ConversationBodyBytes {
		high = protocol.ConversationBodyBytes
	}
	best := base
	bestN := -1
	for low <= high {
		mid := (low + high) / 2
		chunk := clipHistoryUTF8(remaining, mid)
		trial := base
		trial.Body = chunk
		trial.BodyComplete = len(chunk) == len(remaining)
		if !trial.BodyComplete {
			trial.BodyCursor = h.signToken("chunk", piBodyCursor{Reference: nativeIdentity(request.BodyRef), Offset: offset + len(chunk)})
		}
		encoded, _ := json.Marshal(trial)
		if len(encoded) <= protocol.ConversationBodyBytes {
			best = trial
			bestN = len(chunk)
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if bestN < 0 || (bestN == 0 && len(remaining) > 0) {
		return base, HistoryError("too_large")
	}
	h.mu.Lock()
	closed := h.closed || !h.sealed
	h.mu.Unlock()
	if closed {
		return base, HistoryError("stale_view")
	}
	if ctx.Err() != nil {
		return base, historyContextError(ctx.Err())
	}
	return best, nil
}

func stringIndex(index int) string            { return strconv.Itoa(index) }
func orderKey(offset int64, index int) string { return fmt.Sprintf("%016x:%08x", offset, index) }

func ascendingHistoryItems(newest []protocol.ConversationHistoryItem) []protocol.ConversationHistoryItem {
	items := make([]protocol.ConversationHistoryItem, len(newest))
	for i, item := range newest {
		items[len(newest)-1-i] = item
	}
	return items
}
