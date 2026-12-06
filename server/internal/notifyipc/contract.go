// Package notifyipc defines the local daemon notification contract.
package notifyipc

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

type Request struct {
	RequestID  string `json:"request_id,omitempty"`
	Title      string `json:"title,omitempty"`
	Body       string `json:"body"`
	SessionRef string `json:"session_ref,omitempty"`
	Level      string `json:"level,omitempty"`
}

type Response struct {
	Accepted     bool   `json:"accepted"`
	ID           string `json:"id,omitempty"`
	HostID       string `json:"host_id,omitempty"`
	StreamID     string `json:"stream_id,omitempty"`
	Seq          string `json:"seq,omitempty"`
	RequestID    string `json:"request_id,omitempty"`
	Deduplicated bool   `json:"deduplicated,omitempty"`
	Warning      string `json:"warning,omitempty"`
	Error        string `json:"error,omitempty"`
}

func SocketPath(stateDir string) string {
	path := filepath.Join(stateDir, "notify.sock")
	// AF_UNIX paths are typically limited to 104-108 bytes on macOS/Linux;
	// test sandboxes often have much longer temp roots.
	if len(path) < 100 {
		return path
	}
	sum := sha256.Sum256([]byte(stateDir))
	return filepath.Join(os.TempDir(), "corral-notify-"+hex.EncodeToString(sum[:8])+".sock")
}
