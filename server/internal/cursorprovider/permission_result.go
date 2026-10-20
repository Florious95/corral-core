package cursorprovider

// @contract
// @pre A terminal native tool result has the exact instance-scoped toolCallId.
// @post Only explicit execution/denial evidence can confirm a selected permission.
// @err Contradictory/missing evidence remains unconfirmed, never inferred from preview text.
// @inv queued/running, a successful write and a different tool cannot acknowledge permission.

import (
	"bytes"
	"encoding/json"
)

func (i *Interactions) observeToolResult(id, status string, output json.RawMessage) error {
	if id == "" || (status != "completed" && status != "failed") || !present(output) {
		return nil
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return nil
	}
	_, success, exit := outputEvidence(value)
	denied := denialEvidence(value)
	i.mu.Lock()
	confirm := []string{}
	for target := range i.unconfirmed {
		var r interactionRecord
		if i.mapper.store.load(i.recordKey(target), &r) != nil {
			continue
		}
		if r.Kind != "session/request_permission" || r.ToolCallID != id || !r.Settled {
			continue
		}
		if r.Action == "allow_once" && !denied && (success || exit != nil) || r.Action == "deny" && denied && exit == nil {
			confirm = append(confirm, target)
		}
	}
	i.mu.Unlock()
	for _, target := range confirm {
		if _, err := i.Confirm(target); err != nil {
			return err
		}
	}
	return nil
}
func denialEvidence(value any) bool {
	m, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for key, value := range m {
		switch key {
		case "rejected", "permissionDenied":
			if value == true {
				return true
			}
		case "result":
			if denialEvidence(value) {
				return true
			}
		}
	}
	return false
}
