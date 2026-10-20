package cursor_gui_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func TestCodecNDJSONFragmentsCRLFUTF8AndZeroID(t *testing.T) {
	reader, writer := net.Pipe()
	codec, err := cursoracp.NewCodec(reader, reader, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })

	raw := []byte("{\"jsonrpc\":\"2.0\",\"id\":0,\"result\":{\"text\":\"广州\"}}\r\n")
	writeDone := make(chan error, 1)
	go func() {
		// Deliberately split before, inside, and after the multibyte UTF-8
		// sequence. The public API promises arbitrary read fragmentation.
		for _, chunk := range [][]byte{raw[:1], raw[1:7], raw[7:18], raw[18:35], raw[35:]} {
			if _, err := writer.Write(chunk); err != nil {
				writeDone <- err
				return
			}
		}
		writeDone <- nil
	}()
	message, err := codec.Read()
	if err != nil {
		t.Fatalf("Read fragmented CRLF frame: %v", err)
	}
	if err := <-writeDone; err != nil {
		t.Fatal(err)
	}
	if string(message.ID) != "0" || message.Result == nil || message.Method != "" || message.Error != nil {
		t.Fatalf("decoded response = %+v", message)
	}
	var result struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(message.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.Text != "广州" {
		t.Fatalf("UTF-8 result = %q", result.Text)
	}
}

func TestCodecLongFrameAndShortWriter(t *testing.T) {
	reader, writer := net.Pipe()
	codec, err := cursoracp.NewCodec(reader, reader, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	payload := strings.Repeat("x", 9001)
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	writeDone := make(chan error, 1)
	go func() {
		_, err := writer.Write(append([]byte(`{"jsonrpc":"2.0","id":"long","result":`), append(encoded, '}')...))
		if err == nil {
			_, err = writer.Write([]byte("\n"))
		}
		writeDone <- err
	}()
	message, err := codec.Read()
	if err != nil {
		t.Fatalf("Read >4KiB frame: %v", err)
	}
	if err := <-writeDone; err != nil {
		t.Fatal(err)
	}
	var got string
	if err := json.Unmarshal(message.Result, &got); err != nil {
		t.Fatal(err)
	}
	if got != payload {
		t.Fatalf("long result bytes=%d want=%d", len(got), len(payload))
	}

	short := &shortWriter{limit: 3}
	shortCodec, err := cursoracp.NewCodec(strings.NewReader(""), short, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := shortCodec.Write(cursoracp.Message{JSONRPC: "2.0", ID: json.RawMessage(`"short"`), Result: json.RawMessage(`null`)}); err != nil {
		t.Fatalf("short writer write: %v", err)
	}
	if !strings.HasSuffix(short.buf.String(), "\n") || !json.Valid(bytesTrimLF([]byte(short.buf.String()))) {
		t.Fatalf("short writer emitted invalid frame: %q", short.buf.String())
	}
}

type shortWriter struct {
	limit int
	buf   bytes.Buffer
}

func (w *shortWriter) Write(p []byte) (int, error) {
	n := w.limit
	if n > len(p) {
		n = len(p)
	}
	_, _ = w.buf.Write(p[:n])
	return n, nil
}

func bytesTrimLF(p []byte) []byte {
	if len(p) > 0 && p[len(p)-1] == '\n' {
		return p[:len(p)-1]
	}
	return p
}

func TestCodecRejectsInvalidFramesAndSentinelBoundaries(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"trailing_object", `{"jsonrpc":"2.0","id":"1","result":{}} {"jsonrpc":"2.0","id":"2","result":{}}`},
		{"duplicate_nested_key", `{"jsonrpc":"2.0","id":"1","result":{"x":1,"x":2}}`},
		{"array", `[]`},
		{"wrong_version", `{"jsonrpc":"1.0","id":"1","result":{}}`},
		{"null_request_id", `{"jsonrpc":"2.0","id":null,"method":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := cursoracp.Decode([]byte(tc.raw)); !errors.Is(err, cursoracp.ErrInvalidMessage) {
				t.Fatalf("Decode error = %v, want ErrInvalidMessage", err)
			}
		})
	}

	reader, writer := net.Pipe()
	codec, err := cursoracp.NewCodec(reader, reader, 32)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	writeDone := make(chan error, 1)
	go func() {
		_, err := writer.Write([]byte("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\n"))
		writeDone <- err
	}()
	_, readErr := codec.Read()
	_ = reader.Close()
	_ = writer.Close()
	_ = <-writeDone
	if !errors.Is(readErr, cursoracp.ErrFrameTooLarge) {
		t.Fatalf("oversized frame error = %v, want ErrFrameTooLarge", readErr)
	}

	if _, err := cursoracp.Decode([]byte(`{"jsonrpc":"2.0","id":"1","result":{}}`)); err != nil && errors.Is(err, io.EOF) {
		t.Fatal("pure Decode unexpectedly returned io.EOF")
	}
}
