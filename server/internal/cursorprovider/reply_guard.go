package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre The exact encoded native response is checked immediately before its first byte write.
// @post Expired/revoked human decisions cannot pass a delayed writer queue as current authority.
// @err A failed guard terminates the binding with unknown delivery; no positive reply is retried.
// @inv Explicit host cancellation remains safe; writing alone never confirms native delivery.

import (
	"encoding/json"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func nativeIDKey(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return "s:" + value
	}
	return "n:" + string(raw)
}
func (i *Interactions) checkNativeReply(message cursoracp.Message) error {
	i.mu.Lock()
	wait := i.replyGuards[nativeIDKey(message.ID)]
	if wait == nil {
		i.mu.Unlock()
		return nil
	}
	r := wait.record
	recheck := wait.recheck
	i.mu.Unlock()
	var result struct {
		Outcome struct {
			Outcome string `json:"outcome"`
		} `json:"outcome"`
	}
	if json.Unmarshal(message.Result, &result) == nil && (result.Outcome.Outcome == "cancelled" || result.Outcome.Outcome == "rejected") {
		return nil
	}
	if r.OperationID != "" {
		if !i.mapper.now().Before(expiry(r)) {
			return ErrInteractionExpired
		}
		if recheck != nil {
			return recheck()
		}
	}
	return nil
}
func (i *Interactions) replyWritten(id json.RawMessage) {
	i.mu.Lock()
	delete(i.replyGuards, nativeIDKey(id))
	i.mu.Unlock()
}
func (a *Adapter) checkNativeWrite(message cursoracp.Message) error {
	if message.Method != "" || message.ID == nil {
		return nil
	}
	a.mu.Lock()
	owner := a.interactions
	a.mu.Unlock()
	if owner != nil {
		return owner.checkNativeReply(message)
	}
	return nil
}
func (a *Adapter) nativeReplyWritten(id json.RawMessage) {
	a.mu.Lock()
	owner := a.interactions
	a.mu.Unlock()
	if owner != nil {
		owner.replyWritten(id)
	}
}
