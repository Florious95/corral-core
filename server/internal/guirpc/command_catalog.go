package guirpc

import (
	"encoding/json"
	"fmt"
)

func catalogCommands(raw []byte) string {
	var envelope map[string]json.RawMessage
	if json.Unmarshal(raw, &envelope) != nil {
		return ""
	}
	if envelope["data"] == nil {
		raw, _ = json.Marshal(map[string]any{"type": "response", "command": "get_commands", "success": true, "data": json.RawMessage(raw)})
	}
	var response struct {
		Data struct {
			Commands json.RawMessage `json:"commands"`
		} `json:"data"`
	}
	_ = json.Unmarshal(projectCommands(raw), &response)
	var commands []json.RawMessage
	if len(response.Data.Commands) > 512*1024 || json.Unmarshal(response.Data.Commands, &commands) != nil || commands == nil || len(commands) > 512 {
		return ""
	}
	return string(response.Data.Commands)
}

// Locked methods below require w.mu; request tracking does not change the writer,
// retry user commands or create timers/queries. Untracked/old replies cannot
// relabel an earlier session's metadata with a new production identity.
func (w *worker) catalogOwnerLocked() string {
	return fmt.Sprintf("%s:%s:%s:%d", w.stream, w.sessionID, w.mode, w.catalogEpoch)
}

func (w *worker) clearCatalogLocked() {
	w.catalogEpoch++
	w.bumpSourceGeneration()
	w.catalogCommands = ""
	w.catalogCommandsOwner = ""
	w.catalogRequests = nil
}

func (w *worker) rememberCatalogRequest(id string) {
	if id == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.mode != ModeRPC || len(w.catalogRequests) >= 32 {
		return
	}
	if w.catalogRequests == nil {
		w.catalogRequests = make(map[string]string)
	}
	w.catalogRequests[id] = w.catalogOwnerLocked()
}
