// Package cursorprovider projects a single authorized native Cursor ACP instance
// into internal Corral state and cards. It does not expose HTTP/WS or replace Pi.
package cursorprovider

// @contract
// @pre The host supplies an authorized session/instance and disclosure policy.
// @post Cards use the frozen v1 five-card shape or the explicit 1.1 additions.
// @err Invalid source content is read-only fallback; authorization failures are not bypassed.
// @inv Card identifiers are host-generated; no card contains executable callbacks or host paths.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Blob names an internal archived resource, to be served only by a future
// session-authorized Blob route. Creating this reference does not expose a route.
type Blob struct {
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	MediaType string `json:"media_type"`
	ExpiresAt string `json:"expires_at"`
}

// Card is the common stable identity; Body is one of the typed surface bodies.
type Card struct {
	SchemaVersion int    `json:"schema_version"`
	CardID        string `json:"card_id"`
	SessionID     string `json:"session_id"`
	Locator       string `json:"locator"`
	Revision      string `json:"revision"`
	Summary       string `json:"summary"`
	RawResource   *Blob  `json:"raw_resource"`
	Type          string `json:"type"`
	Body          any    `json:"body"`
}

// ToolBody is the read-only CTR-06 ToolExecutionCard payload.
type ToolBody struct {
	ToolName      string  `json:"tool_name"`
	ExecutionID   string  `json:"execution_id"`
	Status        string  `json:"status"`
	InputPreview  string  `json:"input_preview"`
	OutputPreview string  `json:"output_preview"`
	Resources     []Blob  `json:"resources"`
	ExitCode      *int32  `json:"exit_code"`
	StartedAt     *string `json:"started_at"`
	FinishedAt    *string `json:"finished_at"`
}

// FallbackBody preserves an allowed provider object without granting actions.
type FallbackBody struct {
	ProviderType string `json:"provider_type"`
	Reason       string `json:"reason"`
	TextPreview  string `json:"text_preview"`
}

// ThinkingBody represents only explicitly public ACP thought segments.
type ThinkingBody struct {
	SegmentID       string  `json:"segment_id"`
	InstanceID      string  `json:"instance_id"`
	TurnID          string  `json:"turn_id"`
	Source          string  `json:"source"`
	State           string  `json:"state"`
	TextPreview     string  `json:"text_preview"`
	PreviewComplete bool    `json:"preview_complete"`
	ContentResource *Blob   `json:"content_resource"`
	StartedAt       string  `json:"started_at"`
	EndedAt         *string `json:"ended_at"`
	EndReason       *string `json:"end_reason"`
}

// ApprovalBody deliberately exposes only allow_once and deny, never native IDs.
type ApprovalBody struct {
	ApprovalID string   `json:"approval_id"`
	ScopeText  string   `json:"scope_text"`
	Choices    []string `json:"choices"`
	ExpiresAt  string   `json:"expires_at"`
	State      string   `json:"state"`
}

// Question and QuestionOption contain host-local opaque identifiers.
type Question struct {
	QuestionID    string           `json:"question_id"`
	Prompt        string           `json:"prompt"`
	Options       []QuestionOption `json:"options"`
	AllowMultiple bool             `json:"allow_multiple"`
	Required      bool             `json:"required"`
}

// QuestionOption is a plain-text option, not a native authorization token.
type QuestionOption struct {
	OptionID string `json:"option_id"`
	Label    string `json:"label"`
}

// Answer is the public questionnaire answer shape.
type Answer struct {
	QuestionID string   `json:"question_id"`
	OptionIDs  []string `json:"option_ids"`
}

// QuestionnaireBody separates human settlement from native delivery truth.
type QuestionnaireBody struct {
	QuestionnaireID string     `json:"questionnaire_id"`
	InstanceID      string     `json:"instance_id"`
	TurnID          string     `json:"turn_id"`
	Intro           string     `json:"intro"`
	Questions       []Question `json:"questions"`
	State           string     `json:"state"`
	NativeDelivery  string     `json:"native_delivery"`
	ExpiresAt       string     `json:"expires_at"`
	ResolvedAt      *string    `json:"resolved_at"`
	Answers         []Answer   `json:"answers"`
	Resolution      *string    `json:"resolution"`
}

// DiffBody is a validated structured patch, never reconstructed provider snippets.
type DiffBody struct {
	Files        []DiffFile `json:"files"`
	Truncated    bool       `json:"truncated"`
	DiffResource *Blob      `json:"diff_resource"`
}

// DiffFile contains only a relative project path and truthful hunk counts.
type DiffFile struct {
	Path     string  `json:"path"`
	OldPath  *string `json:"old_path"`
	Status   string  `json:"status"`
	Language *string `json:"language"`
	Hunks    []Hunk  `json:"hunks"`
}

// Hunk preserves native unified-diff coordinates.
type Hunk struct {
	OldStart int        `json:"old_start"`
	OldLines int        `json:"old_lines"`
	NewStart int        `json:"new_start"`
	NewLines int        `json:"new_lines"`
	Lines    []DiffLine `json:"lines"`
}

// DiffLine is literal display content, never a command or HTML fragment.
type DiffLine struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func uuid() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("system random source unavailable")
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func validUUID(s string) bool {
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	return err == nil
}
func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
func preview(s string, limit int) string {
	var out strings.Builder
	count := 0
	for _, r := range s {
		if count == limit {
			break
		}
		out.WriteRune(r)
		count++
	}
	return out.String() // bounded copy: never retain or allocate the entire source as []rune
}
func hex64(n uint64) string    { return fmt.Sprintf("%016x", n) }
func pointer(s string) *string { return &s }
