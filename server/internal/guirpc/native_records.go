package guirpc

// Native stdout is framed before JSON projection; failed history captures cannot kill healthy I/O.
// @contract
// @pre one ordered reader owns this framer; query IDs came from the same native input gate
// @post oversized known history replies are drained without snapshot publication; later records survive
// @err unknown oversized records retain the existing visible bridge failure
// @inv at most MaxRecord buffered bytes, no synthetic native response/ordinal or increased framing limit

import (
	"bytes"
	"encoding/json"
	"errors"
)

var errNativeRecordLimit = errors.New("native record exceeds framing limit")
var errNativeHistoryLimit = errors.New("native history response exceeds framing limit")

// Only a bounded leading routing header is inspected, never the oversized JSON body.
// Native replies may order routing keys differently. Missing routing proof fails closed.
func nativeReplyID(prefix []byte) string { return nativeRoutingID(prefix, "response") }
func nativeRoutingID(prefix []byte, expected string) string {
	if len(prefix) > 4096 {
		prefix = prefix[:4096]
	}
	d := json.NewDecoder(bytes.NewReader(prefix))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return ""
	}
	var kind, id string
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return ""
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return ""
		}
		switch key {
		case "type":
			_ = json.Unmarshal(value, &kind)
		case "id":
			_ = json.Unmarshal(value, &id)
		}
		if kind == expected && id != "" {
			return id
		}
	}
	return ""
}

type nativeRecordReader struct {
	w        *worker
	accept   func([]byte)
	onDrop   func(int64)
	limit    int // MaxRecord in production; small limits exercise identical framing in tests
	buffer   []byte
	dropID   string
	dropSize int64
}

func (r *nativeRecordReader) feed(data []byte) error {
	for len(data) > 0 {
		at := bytes.IndexByte(data, '\n')
		end := len(data)
		if at >= 0 {
			end = at
		}
		part := data[:end]
		if r.dropID != "" {
			r.dropSize += int64(len(part))
		} else if len(part) > r.limit-len(r.buffer) {
			// Do not append an arbitrary bridge chunk beyond the framing budget.
			size := int64(len(r.buffer)) + int64(len(part))
			r.buffer = append(r.buffer, part[:r.limit-len(r.buffer)]...)
			id := nativeReplyID(r.buffer)
			if id == "" || !r.w.rejectHistoryRecord(id) {
				return errNativeRecordLimit
			}
			r.dropID = id
			r.dropSize = size
			r.buffer = nil
		} else {
			r.buffer = append(r.buffer, part...)
		}
		if at < 0 {
			return nil
		}
		if r.dropID != "" {
			// Exactly one ordinal for the actual newline-terminated native record. No freezer/observer.
			r.w.inputGate.droppedQuery(r.dropID)
			if r.onDrop != nil {
				r.onDrop(r.dropSize)
			}
			r.dropID, r.dropSize = "", 0
		} else {
			line := bytes.TrimSuffix(r.buffer, []byte{'\r'})
			if json.Valid(line) {
				r.accept(append([]byte(nil), line...))
			}
			if cap(r.buffer) > 64<<10 {
				r.buffer = nil
			} else {
				r.buffer = r.buffer[:0]
			}
		}
		data = data[at+1:]
	}
	return nil
}
