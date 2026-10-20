package cursorprovider

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestStorePersistenceIdentityAndQuota(t *testing.T) {
	s := testStore(t)
	n, err := s.next()
	if err != nil || n != 1 {
		t.Fatalf("first: %d %v", n, err)
	}
	blob, err := s.archive([]byte("literal public source"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadBlob(blob.SHA256)
	if err != nil || !bytes.Equal(got, []byte("literal public source")) {
		t.Fatal("blob changed")
	}
	if err := s.save("identity", map[string]string{"card_id": "stable"}); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(s.dir); err == nil {
		t.Fatal("second store owner accepted")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := OpenStore(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s2.Close() })
	n, err = s2.next()
	if err != nil || n != 2 {
		t.Fatalf("restart: %d %v", n, err)
	}
	var record map[string]string
	if err := s2.load("identity", &record); err != nil || record["card_id"] != "stable" {
		t.Fatal("identity lost")
	}
	if _, err := s2.ReadBlob("../escape"); err == nil {
		t.Fatal("path escape accepted")
	}
	s2.maxBytes = s2.usedBytes + 2
	if _, err := s2.archive([]byte("cannot fit"), "text/plain"); err == nil {
		t.Fatal("quota not enforced")
	}
}
func TestStoreRejectsPublicDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(dir); err == nil {
		t.Fatal("unsafe store directory accepted")
	}
}
