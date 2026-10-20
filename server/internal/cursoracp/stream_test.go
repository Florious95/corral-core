package cursoracp

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

type shortWriter struct{ bytes.Buffer }

func (w *shortWriter) Write(p []byte) (int, error) {
	if len(p) > 3 {
		p = p[:3]
	}
	return w.Buffer.Write(p)
}

type stuckWriter struct{}

func (stuckWriter) Write(p []byte) (int, error) { return 0, nil }

func TestCodecConcurrentShortWrites(t *testing.T) {
	w := &shortWriter{}
	c, err := NewCodec(strings.NewReader(""), w, 0)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := c.Write(Message{Method: "fixture", Params: json.RawMessage(`{"text":"line\n你好"}`)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	lines := bytes.Split(bytes.TrimSuffix(w.Bytes(), []byte{'\n'}), []byte{'\n'})
	if len(lines) != 20 {
		t.Fatalf("interleaved frames: %d", len(lines))
	}
	for _, line := range lines {
		if _, err := Decode(line); err != nil {
			t.Fatal(err)
		}
	}
	bad, _ := NewCodec(strings.NewReader(""), stuckWriter{}, 0)
	if err := bad.Write(Message{Method: "fixture"}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("zero progress: %v", err)
	}
}

func TestCodecExactBoundaryAndCRLF(t *testing.T) {
	const limit = 128
	base := `{"jsonrpc":"2.0","method":"x","params":{"x":"` + strings.Repeat("x", limit-len(`{"jsonrpc":"2.0","method":"x","params":{"x":""}}`)) + `"}}`
	if len(base) != limit {
		t.Fatal("fixture length")
	}
	for _, ending := range []string{"\n", "\r\n"} {
		c, err := NewCodec(byteReader{strings.NewReader(base + ending)}, io.Discard, limit)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Read(); err != nil {
			t.Fatalf("exact boundary %q: %v", ending, err)
		}
	}
	c, _ := NewCodec(strings.NewReader(base+" \n"), io.Discard, limit)
	if _, err := c.Read(); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("limit+1: %v", err)
	}
}

func TestCodecConstructionAndEncodeRejectsInvalidUTF8(t *testing.T) {
	for _, limit := range []int{-1, MaxFrameBytes + 1} {
		if _, err := NewCodec(strings.NewReader(""), io.Discard, limit); err == nil {
			t.Fatal("invalid bound accepted")
		}
	}
	if _, err := NewCodec(nil, io.Discard, 0); err == nil {
		t.Fatal("nil reader accepted")
	}
	if _, err := NewCodec(strings.NewReader(""), nil, 0); err == nil {
		t.Fatal("nil writer accepted")
	}
	for _, m := range []Message{{Method: "\xff"}, {Method: "x", Params: json.RawMessage("{\"text\":\"\xff\"}")}, {ID: json.RawMessage(`0`), Error: &RPCError{Message: "\xff"}}} {
		if _, err := Encode(m); !errors.Is(err, ErrInvalidMessage) {
			t.Fatalf("invalid UTF-8 encoded: %v", err)
		}
	}
}

func FuzzDecodeDoesNotPanic(f *testing.F) {
	for _, s := range []string{`{"jsonrpc":"2.0","id":0,"result":null}`, `{"jsonrpc":"2.0","method":"x","params":{"a":[1,{},"\\"]}}`, `[]`, `null`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if m, err := Decode(data); err == nil {
			encoded, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Decode(encoded); err != nil {
				t.Fatal(err)
			}
		}
	})
}
