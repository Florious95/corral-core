package cursoracp

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type byteReader struct{ io.Reader }

func (r byteReader) Read(p []byte) (int, error) { return r.Reader.Read(p[:1]) }

func privateSpool(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(t.TempDir(), "acp-")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDecoderSplitUTF8AndCRLF(t *testing.T) {
	d, err := NewDecoder(byteReader{strings.NewReader("{\"jsonrpc\":\"2.0\",\"method\":\"x\",\"params\":{\"text\":\"你好\\n世界\"}}\r\n{\"jsonrpc\":\"2.0\",\"id\":0,\"result\":null}\n")}, privateSpool(t))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		r, err := d.Decode()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(r.Raw, []byte{'\r'}) || bytes.Contains(r.Raw, []byte{'\n'}) {
			t.Fatal("framing bytes retained")
		}
		r.Close()
		r.Close() // release is idempotent
	}
	if _, err := d.Decode(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF: %v", err)
	}
}

func TestDecoderIncompleteAndLimits(t *testing.T) {
	for _, input := range []string{`{"jsonrpc":"2.0","id":0,"result":null}`, `{"jsonrpc":"2.0","id":0`, "\n"} {
		d, err := NewDecoder(strings.NewReader(input), privateSpool(t))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Decode(); err == nil || errors.Is(err, io.EOF) {
			t.Fatalf("partial/empty record accepted: %v", err)
		}
	}
	d, err := NewDecoder(strings.NewReader(strings.Repeat("x", 100)+"\n"), privateSpool(t))
	if err != nil {
		t.Fatal(err)
	}
	d.maxFrame = 64
	d.spoolThreshold = 32
	if _, err := d.Decode(); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("oversize: %v", err)
	}
	files, _ := os.ReadDir(d.spoolDir)
	if len(files) != 0 {
		t.Fatal("oversized spool leaked")
	}
}

func TestDecoderSpoolAndReservations(t *testing.T) {
	dir := privateSpool(t)
	input := `{"jsonrpc":"2.0","method":"x","params":{"text":"` + strings.Repeat("x", 200) + `"}}` + "\n"
	budget := &decodeBudget{limit: 4096, maxLarge: 1}
	d, _ := NewDecoder(strings.NewReader(input+input), dir)
	d.spoolThreshold = 64
	d.budget = budget
	r, err := d.Decode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Decode(); !errors.Is(err, ErrBackpressure) {
		t.Fatalf("must reject retained large records: %v", err)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("spool not deleted after decode")
	}
	r.Close()
	if budget.used != 0 || budget.large != 0 {
		t.Fatal("native budget leaked")
	}
}

func TestDecoderRejectsUnsafeSpoolDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDecoder(strings.NewReader(""), dir); err == nil {
		t.Fatal("public spool accepted")
	}
}
