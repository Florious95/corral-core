package guirpc

// Native history is split into independently renderable blocks without retaining giant message trees.
// @consumes internal/protocol
// @contract
// @pre verified native entry identity/parent chain; callers own page/order/body locator generation
// @post each emitted summary is at most 1024 UTF-8 bytes; native text/arguments remain in the source
// @err malformed message/content fails visibly instead of pretending a complete empty history
// @inv no signatures, endpoint/key fields or base64 image data enter a rendered item

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type nativeRenderBlock struct {
	index  int
	item   protocol.ConversationHistoryItem
	callID string // private supported native tool occurrence link; never a text/timestamp guess
}

type nativeMessage struct {
	Role         string          `json:"role"`
	Content      json.RawMessage `json:"content"`
	Timestamp    int64           `json:"timestamp"`
	StopReason   string          `json:"stopReason"`
	ErrorMessage string          `json:"errorMessage"`
	Display      bool            `json:"display"`
	ToolCallID   string          `json:"toolCallId"`
	ToolName     string          `json:"toolName"`
	IsError      bool            `json:"isError"`
}

type nativeContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Thinking string `json:"thinking"`
	Redacted bool   `json:"redacted"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	// Arguments are not needed to render a small summary; body reads retrieve the original block.
}

func clipHistoryUTF8(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return strings.Clone(text[:limit]) // cache-sized summaries/chunks must not retain a giant decoded backing string
}

// visitContent processes one native block at a time; image payloads/arguments are ignored by the typed decoder.
func visitContent(raw json.RawMessage, visit func(int, nativeContentBlock) error) (int, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return 0, nil
	}
	if raw[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return 0, errors.New("invalid native text")
		}
		return 1, visit(0, nativeContentBlock{Type: "text", Text: text})
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('[') {
		return 0, errors.New("invalid native content")
	}
	count := 0
	for decoder.More() {
		var block nativeContentBlock
		if err = decoder.Decode(&block); err != nil {
			return 0, errors.New("invalid native content block")
		}
		if err = visit(count, block); err != nil {
			return 0, err
		}
		count++
	}
	if _, err = decoder.Token(); err != nil {
		return 0, errors.New("invalid native content end")
	}
	if _, err = decoder.Token(); err != io.EOF {
		return 0, errors.New("trailing native content")
	}
	return count, nil
}

func normalizeRenderedEntry(entry piSessionEntry) piSessionEntry {
	if entry.Type != "custom_message" {
		return entry
	}
	stamp, _ := time.Parse(time.RFC3339Nano, entry.Timestamp)
	var timestamp int64
	if !stamp.IsZero() {
		timestamp = stamp.UnixMilli()
	}
	entry.Message, _ = json.Marshal(map[string]any{"role": "custom", "content": entry.Content, "display": entry.Display, "timestamp": timestamp})
	entry.Type = "message"
	return entry
}

// renderPiEntry leaves toolResult pairing to the backward native turn walker; it never emits a duplicate card.
func renderPiEntry(entry piSessionEntry, emit func(nativeRenderBlock) error) error {
	entry = normalizeRenderedEntry(entry)
	if entry.Type != "message" {
		return nil
	}
	var message nativeMessage
	if json.Unmarshal(entry.Message, &message) != nil {
		return errors.New("invalid native history message")
	}
	base := protocol.ConversationHistoryItem{TimestampMS: message.Timestamp, BodyState: "complete"}
	switch message.Role {
	case "system", "toolResult":
		return nil
	case "user", "custom":
		if message.Role == "custom" && !message.Display {
			return nil
		}
		var summary strings.Builder
		total, images, parts := 0, 0, 0
		_, err := visitContent(message.Content, func(_ int, b nativeContentBlock) error {
			if b.Type == "image" {
				images++
				return nil
			}
			if b.Type != "text" {
				return nil
			}
			if parts > 0 {
				total++
				if summary.Len() < protocol.ConversationSummaryBytes {
					summary.WriteByte('\n')
				}
			}
			parts++
			total += len(b.Text)
			summary.WriteString(clipHistoryUTF8(b.Text, protocol.ConversationSummaryBytes-summary.Len()))
			return nil
		})
		if err != nil {
			return err
		}
		base.Kind = "user"
		if message.Role == "custom" {
			base.Kind = "notice"
		}
		base.Summary = summary.String()
		base.ImageCount = images
		if total > len(base.Summary) {
			base.BodyState = "deferred"
		}
		return emit(nativeRenderBlock{index: 0, item: base})
	case "assistant":
		count, err := visitContent(message.Content, func(index int, b nativeContentBlock) error {
			item := base
			var text string
			switch b.Type {
			case "text":
				item.Kind = "assistant"
				text = b.Text
				if strings.TrimSpace(text) == "" {
					return nil
				}
			case "thinking":
				item.Kind = "reasoning"
				text = b.Thinking
				item.Redacted = b.Redacted
				if strings.TrimSpace(text) == "" && !b.Redacted {
					return nil
				}
			case "toolCall":
				if b.ID == "" {
					return errors.New("native tool occurrence has no identity")
				}
				item.Kind = "tool"
				item.ToolName = clipHistoryUTF8(b.Name, 256)
				item.ToolPhase = "pending"
				item.BodyState = "deferred"
				return emit(nativeRenderBlock{index: index, item: item, callID: b.ID})
			default:
				return nil
			}
			item.Summary = clipHistoryUTF8(text, protocol.ConversationSummaryBytes)
			if len(text) > len(item.Summary) {
				item.BodyState = "deferred"
			}
			return emit(nativeRenderBlock{index: index, item: item})
		})
		if err != nil {
			return err
		}
		switch message.StopReason {
		case "error", "aborted", "length":
			base.Kind = "notice"
			base.Summary = clipHistoryUTF8(message.ErrorMessage, protocol.ConversationSummaryBytes)
			if base.Summary == "" {
				base.Summary = message.StopReason
			}
			if len(message.ErrorMessage) > len(base.Summary) {
				base.BodyState = "deferred"
			}
			return emit(nativeRenderBlock{index: count, item: base})
		}
		return nil
	default:
		return nil // Unknown native roles are not fabricated into another role.
	}
}
