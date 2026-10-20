package cursoracp

// @contract
// @pre Input is an owned, immutable native stdout record, not stderr or TUI text.
// @post Valid JSON-RPC objects preserve source bytes and field presence, including id=0/result=null.
// @err Malformed, ambiguous, excessive or non-UTF-8 records fail without logging their contents.
// @inv No provider-specific payload is executed or interpreted as an authorization here.

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrProtocol aliases the public invalid-message sentinel for internal parsing.
var ErrProtocol = ErrInvalidMessage

// Envelope borrows its fields from Raw. Its owner must keep the source immutable
// and release any decoder reservation only after processing the record.
type Envelope struct {
	Raw    json.RawMessage
	ID     json.RawMessage
	Method string
	Params json.RawMessage
	Result json.RawMessage
	Error  *RPCError
	idKey  string
}

// IDKey separates integer and string IDs in an instance-local namespace.
func (e Envelope) IDKey() string { return e.idKey }

// IsResponse tests field presence, including an explicit null error ID.
func (e Envelope) IsResponse() bool { return e.Method == "" && e.ID != nil }

// IsRequest distinguishes reverse requests from notifications.
func (e Envelope) IsRequest() bool { return e.Method != "" && e.ID != nil }

// decodeEnvelope validates an exact-case JSON-RPC envelope. Opaque business
// extensions inside params/result/data remain untouched and available in Raw.
func decodeEnvelope(raw []byte) (Envelope, error) {
	if len(raw) > MaxFrameBytes {
		return Envelope{}, ErrFrameTooLarge
	}
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return Envelope{}, ErrProtocol
	}
	p := jsonWalk{data: raw}
	p.space()
	if p.data[p.i] != '{' {
		return Envelope{}, ErrProtocol
	}
	fields, err := p.object(0, true)
	if err != nil {
		return Envelope{}, err
	}
	for key := range fields {
		switch key {
		case "jsonrpc", "id", "method", "params", "result", "error":
		default:
			return Envelope{}, ErrInvalidMessage
		}
	}
	var version string
	if json.Unmarshal(fields["jsonrpc"], &version) != nil || version != "2.0" {
		return Envelope{}, ErrProtocol
	}
	e := Envelope{Raw: raw, ID: fields["id"], Params: fields["params"], Result: fields["result"]}
	if e.ID != nil && !bytes.Equal(e.ID, []byte("null")) {
		e.idKey, err = idKey(e.ID)
		if err != nil {
			return Envelope{}, err
		}
	}
	if method, exists := fields["method"]; exists {
		if json.Unmarshal(method, &e.Method) != nil || e.Method == "" || e.Result != nil || fields["error"] != nil || bytes.Equal(e.ID, []byte("null")) {
			return Envelope{}, ErrProtocol
		}
		if e.Params != nil && (len(e.Params) == 0 || (e.Params[0] != '{' && e.Params[0] != '[')) {
			return Envelope{}, ErrProtocol
		}
		return e, nil
	}
	if e.ID == nil || e.Params != nil || (e.Result == nil) == (fields["error"] == nil) || (bytes.Equal(e.ID, []byte("null")) && fields["error"] == nil) {
		return Envelope{}, ErrProtocol
	}
	if rawError := fields["error"]; rawError != nil {
		if len(rawError) == 0 || rawError[0] != '{' {
			return Envelope{}, ErrProtocol
		}
		walk := jsonWalk{data: rawError}
		fields, err := walk.object(0, true)
		if err != nil || fields["code"] == nil || fields["message"] == nil || bytes.Equal(fields["message"], []byte("null")) || bytes.Equal(fields["code"], []byte("null")) {
			return Envelope{}, ErrProtocol
		}
		for key := range fields {
			switch key {
			case "code", "message", "data":
			default:
				return Envelope{}, ErrInvalidMessage
			}
		}
		e.Error = &RPCError{Data: fields["data"]}
		if json.Unmarshal(fields["code"], &e.Error.Code) != nil || json.Unmarshal(fields["message"], &e.Error.Message) != nil {
			return Envelope{}, ErrProtocol
		}
	}
	return e, nil
}

func idKey(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "", ErrProtocol
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) != nil || len(s) == 0 || len(s) > 128 {
			return "", ErrProtocol
		}
		return "s:" + s, nil
	}
	if strings.ContainsAny(string(raw), ".eE") {
		return "", ErrProtocol
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != string(raw) {
		return "", ErrProtocol
	}
	return "n:" + strconv.FormatInt(n, 10), nil
}

// json.Valid handles lexical grammar. This second walk rejects duplicate keys
// (also escaped aliases), bounds nesting/key tables, and records top-level
// slices without copying an entire 32 MiB params/result a second time.
type jsonWalk struct {
	data     []byte
	i        int
	keys     int
	keyBytes int
}

func (p *jsonWalk) space() {
	for p.i < len(p.data) && bytes.ContainsRune([]byte(" \r\n\t"), rune(p.data[p.i])) {
		p.i++
	}
}

func (p *jsonWalk) stringEnd() int {
	p.i++
	for {
		switch p.data[p.i] {
		case '\\':
			p.i += 2
		case '"':
			p.i++
			return p.i
		default:
			p.i++
		}
	}
}

func (p *jsonWalk) value(depth int) error {
	if depth > 128 {
		return ErrProtocol
	}
	p.space()
	switch p.data[p.i] {
	case '{':
		_, err := p.object(depth, false)
		return err
	case '[':
		p.i++
		p.space()
		if p.data[p.i] != ']' {
			for {
				if err := p.value(depth + 1); err != nil {
					return err
				}
				p.space()
				if p.data[p.i] != ',' {
					break
				}
				p.i++
			}
		}
		p.i++
	case '"':
		p.stringEnd()
	default:
		for p.i < len(p.data) && !bytes.ContainsRune([]byte(" \r\n\t,]}"), rune(p.data[p.i])) {
			p.i++
		}
	}
	return nil
}

func (p *jsonWalk) object(depth int, top bool) (map[string]json.RawMessage, error) {
	if depth > 128 {
		return nil, ErrProtocol
	}
	p.i++
	p.space()
	seen := make(map[string]json.RawMessage)
	if p.data[p.i] == '}' {
		p.i++
		return seen, nil
	}
	for {
		start := p.i
		end := p.stringEnd()
		p.keys++
		p.keyBytes += end - start
		if p.keys > 65536 || p.keyBytes > 1<<20 {
			return nil, ErrProtocol
		}
		var key string
		if json.Unmarshal(p.data[start:end], &key) != nil {
			return nil, ErrProtocol
		}
		if _, exists := seen[key]; exists {
			return nil, ErrProtocol
		}
		p.space()
		p.i++ // colon, already checked by json.Valid
		p.space()
		start = p.i
		if err := p.value(depth + 1); err != nil {
			return nil, err
		}
		if top {
			seen[key] = p.data[start:p.i]
		} else {
			seen[key] = nil
		}
		p.space()
		if p.data[p.i] == '}' {
			p.i++
			return seen, nil
		}
		p.i++ // comma
		p.space()
	}
}
