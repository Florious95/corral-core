package cursorprovider

// @contract
// @pre Text comes only from explicit public agent_thought_chunk, with a proven turn binding.
// @post Each public segment has stable identity, append revisions and a truthful terminal boundary.
// @err Missing association, disclosure denial or resource exhaustion fails without invented reasoning.
// @inv EOF interrupts; a finished segment never revives; public thinking is not final assistant text.

import (
	"encoding/json"
	"errors"
	"os"
	"unicode/utf8"
)

type thoughtRecord struct {
	Card    Card         `json:"card"`
	Body    ThinkingBody `json:"body"`
	Content *Blob        `json:"content"`
}

// AppendThought appends one explicitly public chunk. Empty chunks create no card.
// A later public phase receives a new segment/card, leaving the sealed one intact.
func (m *Mapper) AppendThought(turnID, text string) (*Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if text == "" {
		return nil, nil
	}
	if !validUUID(turnID) || !utf8.ValidString(text) {
		return nil, errors.New("cursor provider: invalid public thought binding")
	}
	raw, _ := json.Marshal(text)
	if err := m.allowed("cursor.agent_thought_chunk", raw); err != nil {
		return nil, err
	}
	key := m.key("thought", turnID)
	var record thoughtRecord
	err := m.store.load(key, &record)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var content []byte
	if errors.Is(err, os.ErrNotExist) || record.Body.State != "streaming" {
		record.Body = ThinkingBody{SegmentID: uuid(), InstanceID: m.instance, TurnID: turnID, Source: "provider_public", State: "streaming", StartedAt: stamp(m.now())}
		record.Card, err = m.newCard("ThinkingCard", "Public thinking", record.Body)
		if err != nil {
			return nil, err
		}
	} else if record.Content != nil {
		content, err = m.store.ReadBlob(record.Content.SHA256)
		if err != nil {
			return nil, err
		}
	}
	if len(content) > 64<<20-len(text) {
		return nil, ErrResourceBudget
	}
	content = append(content, []byte(text)...)
	record.Content, err = m.store.archive(content, "text/plain")
	if err != nil {
		return nil, err
	}
	record.Body.TextPreview = preview(string(content), 4096)
	record.Body.PreviewComplete = utf8.RuneCount(content) <= 4096
	record.Body.ContentResource = nil
	if !record.Body.PreviewComplete {
		record.Body.ContentResource = record.Content
	}
	record.Card.Body = record.Body
	record.Card.RawResource = record.Content
	if err := m.revise(&record.Card); err != nil {
		return nil, err
	}
	if err := m.store.save(key, record); err != nil {
		return nil, err
	}
	card := record.Card
	return &card, nil
}

// FinishThought seals only the named turn's existing public segment, never a
// hidden/private segment, tool, different turn, or whole task.
func (m *Mapper) FinishThought(turnID, state, reason string) (*Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	valid := false
	switch state {
	case "completed":
		valid = reason == "text_boundary" || reason == "tool_boundary" || reason == "turn_finished"
	case "cancelled":
		valid = reason == "user_cancel"
	case "interrupted":
		valid = reason == "transport_lost" || reason == "instance_replaced" || reason == "timeout"
	case "failed":
		valid = reason == "native_error"
	}
	if !valid || !validUUID(turnID) {
		return nil, errors.New("cursor provider: invalid public thought boundary")
	}
	key := m.key("thought", turnID)
	var record thoughtRecord
	if err := m.store.load(key, &record); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if record.Body.State != "streaming" {
		record.Card.Body = record.Body
		return &record.Card, nil
	}
	now := stamp(m.now())
	if now < record.Body.StartedAt {
		now = record.Body.StartedAt
	}
	record.Body.State = state
	record.Body.EndReason = &reason
	record.Body.EndedAt = &now
	record.Card.Body = record.Body
	if err := m.revise(&record.Card); err != nil {
		return nil, err
	}
	if err := m.store.save(key, record); err != nil {
		return nil, err
	}
	return &record.Card, nil
}
