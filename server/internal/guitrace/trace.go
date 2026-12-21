// Package guitrace records GUI transport causes and numeric operands without message contents.
// @contract
// @pre callers pass only opaque identities, closed-set causes and numeric operands
// @post disabled debug traces do not inspect message bodies; failures remain visible
// @err none
// @inv no timers, goroutines, payload/argv/path/error-string logging
package guitrace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strconv"
	"time"
)

var origin = time.Now()
var runID = strconv.FormatInt(origin.UnixNano(), 36)

// Ref hashes only a routing identifier, never the routed message or host path.
func Ref(ref string) string { h := sha256.Sum256([]byte(ref)); return hex.EncodeToString(h[:8]) }

// Log includes a process run identity and monotonic local timestamp in every record.
func Log(level slog.Level, cause string, attrs ...slog.Attr) {
	logger := slog.Default()
	if !logger.Enabled(context.Background(), level) {
		return
	}
	fields := make([]slog.Attr, 0, len(attrs)+3)
	fields = append(fields, slog.String("run_id", runID), slog.Int64("mono_ms", time.Since(origin).Milliseconds()), slog.String("cause", cause))
	logger.LogAttrs(context.Background(), level, "gui", append(fields, attrs...)...)
}
