package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre A successful correlated new/load RPC has the authorized request context.
// @post CL-01: load omission keeps the request ID; present echoes are exact, valid strings.
// @err Null/non-object/wrong/empty/null echoes fail; new always requires an explicit ID.
// @inv No trim/case folding, guessed identity, notification-derived new ID or load-to-new fallback.

import (
	"encoding/json"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func validNativeID(id string) bool { return id != "" && len(id) <= 1024 && utf8.ValidString(id) }
func resolveNativeSessionResult(create bool, requested string, result json.RawMessage) (string, error) {
	if !create && !validNativeID(requested) {
		return "", cursoracp.ErrInvalidMessage
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(result, &fields) != nil || fields == nil {
		return "", cursoracp.ErrInvalidMessage
	}
	raw, present := fields["sessionId"]
	if !present {
		if create {
			return "", cursoracp.ErrInvalidMessage
		}
		return requested, nil
	}
	var echoed string
	if json.Unmarshal(raw, &echoed) != nil || !validNativeID(echoed) {
		return "", cursoracp.ErrInvalidMessage
	}
	if !create && echoed != requested {
		return "", cursoracp.ErrInvalidMessage
	}
	if !create {
		return requested, nil
	}
	return echoed, nil
}

// QuarantinedNotifications reports foreign native updates isolated from this
// authorized session. Payloads/foreign session identifiers are not disclosed.
func (a *Adapter) QuarantinedNotifications() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.quarantined
}
func (a *Adapter) isolateNotification() {
	a.mu.Lock()
	if a.quarantined != ^uint64(0) {
		a.quarantined++
	}
	a.mu.Unlock()
}
