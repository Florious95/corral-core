package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre The client serializes complete NDJSON transactions, including short-write continuations.
// @post Prompt-written is signalled only after every byte of that request reached transport.
// @err Partial/failed writes never manufacture a send receipt or stopped turn.
// @inv A cancellation admitted before prompt scheduling cannot overtake that prompt on stdin.

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

type observedStream struct {
	io.ReadWriteCloser
	remaining  int
	prompt     bool
	written    func()
	guard      func(cursoracp.Message) error
	responseID json.RawMessage
	responded  func(json.RawMessage)
}

func (s *observedStream) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	if s.remaining == 0 {
		message, err := cursoracp.Decode(bytes.TrimSuffix(data, []byte{'\n'}))
		if err != nil {
			return 0, err
		}
		if s.guard != nil {
			if err := s.guard(message); err != nil {
				return 0, err
			}
		}
		s.prompt = message.Method == "session/prompt"
		if message.Method == "" && message.ID != nil {
			s.responseID = bytes.Clone(message.ID)
		}
		s.remaining = len(data)
	}
	n, err := s.ReadWriteCloser.Write(data)
	if n < 0 || n > len(data) {
		return 0, io.ErrShortWrite
	}
	s.remaining -= n
	if s.remaining == 0 && err == nil {
		prompt := s.prompt
		s.prompt = false
		if prompt {
			s.written()
		}
		if s.responseID != nil {
			if s.responded != nil {
				s.responded(s.responseID)
			}
			s.responseID = nil
		}
	}
	return n, err
}
func (a *Adapter) promptWritten() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active != nil && a.promptWriteDone != nil && !a.promptHasWritten {
		a.promptHasWritten = true
		close(a.promptWriteDone)
	}
}
