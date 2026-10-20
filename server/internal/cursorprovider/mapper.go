package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre Native session identity is fixed and host disclosure is explicitly authorized.
// @post Tool patches preserve omitted/null fields and stable persistent identities.
// @err Unknown/invalid allowed data becomes faithful fallback; denial remains a security error.
// @inv Completed is not success evidence; no generated path/fragment becomes a verified diff.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

// ErrDisclosureDenied prevents fallback from bypassing host content authorization.
var ErrDisclosureDenied = errors.New("cursor provider: disclosure not authorized")

// Disclosure is the host's mandatory content-policy decision. In offline tests it
// may allow synthetic fixtures; a product host must filter secrets before allow.
type Disclosure func(providerType string, source json.RawMessage) bool

// Mapper projects only supplied native facts; it never reads workspace paths/URLs.
type Mapper struct {
	mu                               sync.Mutex
	store                            *Store
	session, instance, nativeSession string
	disclose                         Disclosure
	now                              func() time.Time
}

// NewMapper binds the projection to exactly one authorized native session.
func NewMapper(store *Store, sessionID, instanceID, nativeSessionID string, disclose Disclosure) (*Mapper, error) {
	if store == nil || !validUUID(sessionID) || !validUUID(instanceID) || nativeSessionID == "" || disclose == nil {
		return nil, errors.New("cursor provider: invalid projection binding")
	}
	return &Mapper{store: store, session: sessionID, instance: instanceID, nativeSession: nativeSessionID, disclose: disclose, now: time.Now}, nil
}
func (m *Mapper) newCard(kind, summary string, body any) (Card, error) {
	n, err := m.store.next()
	if err != nil {
		return Card{}, err
	}
	return Card{SchemaVersion: 1, CardID: uuid(), SessionID: m.session, Locator: hex64(n), Revision: hex64(n), Summary: preview(summary, 256), Type: kind, Body: body}, nil
}
func (m *Mapper) revise(c *Card) error {
	n, err := m.store.next()
	if err == nil {
		c.Revision = hex64(n)
	}
	return err
}
func (m *Mapper) key(kind, id string) string {
	return kind + ":" + m.session + ":" + m.instance + ":" + m.nativeSession + ":" + id
}
func (m *Mapper) allowed(kind string, raw []byte) error {
	if !m.disclose(kind, raw) {
		return ErrDisclosureDenied
	}
	return nil
}

// Fallback archives exact allowed bytes, including invalid or oversized objects.
// The preview is literal text; no raw object is promoted into an executable card.
func (m *Mapper) Fallback(providerType string, raw []byte, reason string) (Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fallback(providerType, raw, reason)
}
func (m *Mapper) fallback(providerType string, raw []byte, reason string) (Card, error) {
	if err := m.allowed(providerType, raw); err != nil {
		return Card{}, err
	}
	switch reason {
	case "unsupported", "invalid", "oversized", "capability_unavailable":
	default:
		return Card{}, errors.New("cursor provider: invalid fallback reason")
	}
	media := "application/octet-stream"
	if json.Valid(raw) {
		media = "application/json"
	}
	blob, err := m.store.archive(raw, media)
	if err != nil {
		return Card{}, err
	}
	text := preview(string(raw), 4096)
	if len(providerType) > 128 {
		text = preview("Provider type: "+preview(providerType, 1024)+"\n"+text, 4096)
	}
	if text == "" {
		text = "Provider returned an empty record"
	}
	card, err := m.newCard("FallbackRawCard", "Provider content (read-only)", FallbackBody{ProviderType: preview(providerType, 128), Reason: reason, TextPreview: text})
	card.RawResource = blob
	return card, err
}

type toolRecord struct {
	Card    Card     `json:"card"`
	Body    ToolBody `json:"body"`
	Input   *Blob    `json:"input"`
	Output  *Blob    `json:"output"`
	Content *Blob    `json:"content"`
}

// MapTool accepts ACP tool_call/tool_call_update update objects, with arbitrary
// JSON rawInput/rawOutput values. All native tools use this common execution shape.
func (m *Mapper) MapTool(update json.RawMessage) ([]Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.allowed("cursor.tool", update); err != nil {
		return nil, err
	}
	if len(update) > 1<<20 {
		return m.toolFallback(update, "oversized")
	}
	var fields map[string]json.RawMessage
	if _, validationErr := cursoracp.Encode(cursoracp.Message{Method: "projection", Params: update}); len(update) > 1<<20 || validationErr != nil || json.Unmarshal(update, &fields) != nil || fields == nil {
		return m.toolFallback(update, "invalid")
	}
	var id, kind string
	_ = json.Unmarshal(fields["toolCallId"], &id)
	_ = json.Unmarshal(fields["sessionUpdate"], &kind)
	if id == "" || len(id) > 1024 || (kind != "tool_call" && kind != "tool_call_update") {
		return m.toolFallback(update, "invalid")
	}
	key := m.key("tool", id)
	var record toolRecord
	err := m.store.load(key, &record)
	if errors.Is(err, os.ErrNotExist) {
		record.Body = ToolBody{ToolName: "Tool", ExecutionID: uuid(), Status: "unknown", Resources: []Blob{}}
		record.Card, err = m.newCard("ToolExecutionCard", "Tool execution", record.Body)
	} else if err != nil {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if value := fields["title"]; present(value) {
		var title string
		if json.Unmarshal(value, &title) != nil {
			return m.toolFallback(update, "invalid")
		}
		record.Body.ToolName = preview(title, 128)
	}
	if value := fields["rawInput"]; present(value) {
		record.Input, err = m.store.archive(value, "application/json")
		if err != nil {
			return nil, err
		}
		record.Body.InputPreview = preview(string(value), 2048)
	}
	var output json.RawMessage
	if value := fields["rawOutput"]; present(value) {
		output = value
		record.Output, err = m.store.archive(value, "application/json")
		if err != nil {
			return nil, err
		}
		record.Body.OutputPreview = preview(string(value), 2048)
	}
	var nativeStatus string
	if value := fields["status"]; present(value) {
		if json.Unmarshal(value, &nativeStatus) != nil {
			return m.toolFallback(update, "invalid")
		}
	}
	if nativeStatus == "completed" && output == nil && record.Output != nil {
		output, err = m.store.ReadBlob(record.Output.SHA256)
		if err != nil {
			return nil, err
		}
	}
	var blocks []json.RawMessage
	if content := fields["content"]; present(content) {
		if json.Unmarshal(content, &blocks) != nil {
			return m.toolFallback(update, "invalid")
		}
		record.Content, err = m.store.archive(content, "application/json")
		if err != nil {
			return nil, err
		}
	} else if record.Content != nil {
		content, e := m.store.ReadBlob(record.Content.SHA256)
		if e != nil {
			return nil, e
		}
		if json.Unmarshal(content, &blocks) != nil {
			return nil, errors.New("cursor provider: corrupt tool content archive")
		}
	}
	if record.Output == nil {
		var text strings.Builder
		for _, block := range blocks {
			var b struct {
				Type    string `json:"type"`
				Content struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}
			if json.Unmarshal(block, &b) == nil && b.Type == "content" && b.Content.Type == "text" {
				text.WriteString(b.Content.Text)
				if text.Len() > 8192 {
					break
				}
			}
		}
		record.Body.OutputPreview = preview(text.String(), 2048)
	}
	status, exit := executionStatus(nativeStatus, output)
	// A late start notification must not resurrect a completed execution.
	if record.Body.FinishedAt == nil || status != "queued" && status != "running" {
		if status != "" {
			record.Body.Status = status
		}
		if exit != nil {
			record.Body.ExitCode = exit
		}
	}
	if record.Body.Status == "queued" || record.Body.Status == "running" {
		record.Body.ExitCode = nil
	}
	now := stamp(m.now())
	if record.Body.Status == "running" && record.Body.StartedAt == nil {
		record.Body.StartedAt = &now
	}
	if nativeStatus == "completed" || nativeStatus == "failed" || nativeStatus == "cancelled" || record.Body.Status == "succeeded" || record.Body.Status == "failed" || record.Body.Status == "cancelled" {
		if record.Body.FinishedAt == nil {
			if record.Body.StartedAt != nil && now < *record.Body.StartedAt {
				now = *record.Body.StartedAt
			}
			record.Body.FinishedAt = &now
		}
	}
	record.Body.Resources = []Blob{}
	if record.Input != nil {
		record.Body.Resources = append(record.Body.Resources, *record.Input)
	}
	if record.Output != nil {
		record.Body.Resources = append(record.Body.Resources, *record.Output)
	}
	if record.Content != nil {
		record.Body.Resources = append(record.Body.Resources, *record.Content)
	}
	record.Card.Body = record.Body
	record.Card.Summary = preview(record.Body.ToolName+": "+record.Body.Status, 256)
	record.Card.RawResource, err = m.store.archive(update, "application/json")
	if err != nil {
		return nil, err
	}
	if err := m.revise(&record.Card); err != nil {
		return nil, err
	}
	if err := m.store.save(key, record); err != nil {
		return nil, err
	}
	cards := []Card{record.Card}
	// Generic ACP diff strings have no completeness/provenance proof. Preserve
	// them as fragments; only MapTrustedPatch may create structured diff cards.
	{
		for index, block := range blocks {
			var b struct {
				Type    string `json:"type"`
				Content struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}
			if json.Unmarshal(block, &b) != nil {
				c, e := m.stableFallback(key+":content:"+fmt.Sprint(index), "cursor.tool_content", block, "invalid")
				if e != nil {
					return nil, e
				}
				cards = append(cards, c)
				continue
			}
			if b.Type == "diff" {
				c, e := m.stableFallback(key+":content:"+fmt.Sprint(index), "cursor.diff_fragment", block, "unsupported")
				if e != nil {
					return nil, e
				}
				cards = append(cards, c)
			} else if b.Type != "content" && b.Type != "terminal" || b.Type == "content" && b.Content.Type != "text" {
				c, e := m.stableFallback(key+":content:"+fmt.Sprint(index), "cursor.tool_content", block, "unsupported")
				if e != nil {
					return nil, e
				}
				cards = append(cards, c)
			}
		}
	}
	return cards, nil
}
func present(raw []byte) bool {
	return raw != nil && !bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
func (m *Mapper) toolFallback(raw []byte, reason string) ([]Card, error) {
	if len(raw) > 1<<20 {
		reason = "oversized"
	}
	c, e := m.fallback("cursor.tool", raw, reason)
	return []Card{c}, e
}

func executionStatus(native string, raw json.RawMessage) (string, *int32) {
	var value any
	if raw != nil {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		_ = decoder.Decode(&value)
	}
	failed, succeeded, exit := outputEvidence(value)
	if native == "failed" || failed {
		return "failed", exit
	}
	if native == "cancelled" {
		return "cancelled", exit
	}
	switch native {
	case "pending":
		return "queued", nil
	case "in_progress":
		return "running", nil
	case "completed":
		if succeeded {
			return "succeeded", exit
		}
		return "unknown", exit
	case "":
		if succeeded {
			return "succeeded", exit
		}
		return "", exit
	default:
		return "unknown", exit
	}
}
func outputEvidence(value any) (failed, succeeded bool, exit *int32) {
	object, ok := value.(map[string]any)
	if !ok {
		return
	}
	for key, v := range object {
		switch key {
		case "exitCode", "exit_code":
			if n, ok := v.(json.Number); ok {
				if n, e := n.Int64(); e == nil && n >= -2147483648 && n <= 2147483647 {
					code := int32(n)
					exit = &code
					if n == 0 {
						succeeded = true
					} else {
						failed = true
					}
				}
			}
		case "error":
			if v != nil && v != "" && v != false {
				failed = true
			}
		case "isError", "permissionDenied", "rejected":
			if v == true {
				failed = true
			}
		case "case", "status":
			if s, ok := v.(string); ok {
				switch s {
				case "error", "failed", "rejected", "permissionDenied":
					failed = true
				case "success", "succeeded":
					succeeded = true
				}
			}
		case "success":
			if v != nil && v != false {
				succeeded = true
			}
		case "result":
			a, b, c := outputEvidence(v)
			failed = failed || a
			succeeded = succeeded || b
			if c != nil {
				exit = c
			}
		}
	}
	return
}

// ProjectForCapabilities is a per-reader downgrade only; it never answers,
// cancels or mutates an underlying questionnaire/thought segment.
func (m *Mapper) ProjectForCapabilities(card Card, thinking, questionnaire bool) (Card, error) {
	if card.SessionID != m.session {
		return Card{}, ErrForbidden
	}
	if card.Type != "ThinkingCard" && card.Type != "QuestionnaireCard" || card.Type == "ThinkingCard" && thinking || card.Type == "QuestionnaireCard" && questionnaire {
		return card, nil
	}
	raw, err := json.Marshal(card)
	if err != nil {
		return Card{}, err
	}
	blob, err := m.store.archive(raw, "application/json")
	if err != nil {
		return Card{}, err
	}
	text := "Read-only content requires a compatible client"
	if body, ok := card.Body.(ThinkingBody); ok {
		text = body.TextPreview
	}
	originalType := card.Type
	card.Type = "FallbackRawCard"
	card.RawResource = blob
	card.Body = FallbackBody{ProviderType: originalType, Reason: "capability_unavailable", TextPreview: preview(text, 4096)}
	return card, nil
}

func checkCardSize(card Card) error {
	data, err := json.Marshal(card)
	if err != nil {
		return err
	}
	if len(data) > 1<<20 {
		return fmt.Errorf("%w: card exceeds 1 MiB", ErrResourceBudget)
	}
	return nil
}
