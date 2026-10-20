package cursorprovider

// @contract
// @pre Directory is private, instance-owned and not used by another writer.
// @post Identities/decisions are durable before publication; archived bytes retain SHA-256 identity.
// @err Quota, lock, permissions or I/O failures are visible and never authorize an action.
// @inv Disk growth is bounded; no resource lookup leaves this instance's private store.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// ErrResourceBudget reports a bounded projection/storage resource exhaustion.
var ErrResourceBudget = errors.New("cursor provider: resource budget exhausted")

// Store is an exclusive private, quota-bounded instance archive. Its Blob paths
// are logical references; ReadBlob must only be called after host authorization.
type Store struct {
	mu        sync.Mutex
	dir       string
	lock      *os.File
	counter   uint64
	usedBytes int64
	entries   int
	maxBytes  int64
	failed    error
	closed    bool
}

// OpenStore opens or creates one private instance store and acquires a process lock.
func OpenStore(dir string) (*Store, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("cursor provider: store must be absolute")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	for _, p := range []string{dir, filepath.Join(dir, "records"), filepath.Join(dir, "blobs")} {
		if err := os.Mkdir(p, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		info, err := os.Lstat(p)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return nil, errors.New("cursor provider: unsafe store permissions")
		}
	}
	lockPath := filepath.Join(dir, "owner.lock")
	fd, err := unix.Open(lockPath, unix.O_CREAT|unix.O_RDWR|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return nil, err
	}
	lock := os.NewFile(uintptr(fd), lockPath)
	if info, err := lock.Stat(); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		lock.Close()
		return nil, errors.New("cursor provider: unsafe ownership lock")
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		lock.Close()
		return nil, errors.New("cursor provider: instance store already owned")
	}
	s := &Store{dir: dir, lock: lock, maxBytes: 256 << 20}
	ok := false
	defer func() {
		if !ok {
			s.Close()
		}
	}()
	for _, sub := range []string{"records", "blobs"} {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil || !info.Mode().IsRegular() {
				return nil, errors.New("cursor provider: invalid archive entry")
			}
			s.entries++
			s.usedBytes += info.Size()
			if s.entries > 8192 || s.usedBytes > s.maxBytes {
				return nil, ErrResourceBudget
			}
		}
	}
	var state struct {
		Counter *uint64 `json:"counter"`
	}
	if err := s.load("counter", &state); err == nil {
		if state.Counter == nil || *state.Counter == 0 {
			return nil, errors.New("cursor provider: corrupt revision counter")
		}
		s.counter = *state.Counter
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	ok = true
	return s, nil
}

// Close releases only this store's ownership lock, preserving durable history.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	_ = unix.Flock(int(s.lock.Fd()), unix.LOCK_UN)
	return s.lock.Close()
}

func hash(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func (s *Store) recordPath(key string) string {
	return filepath.Join(s.dir, "records", hash([]byte(key))+".json")
}
func (s *Store) check() error {
	if s.closed {
		return errors.New("cursor provider: archive closed")
	}
	return s.failed
}

func (s *Store) atomicWrite(path string, data []byte) error {
	if err := s.check(); err != nil {
		return err
	}
	var oldSize int64
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("cursor provider: nonregular archive target")
		}
		oldSize = info.Size()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if s.usedBytes-oldSize+int64(len(data)) > s.maxBytes || (info == nil && s.entries >= 8192) {
		return ErrResourceBudget
	}
	f, err := os.CreateTemp(filepath.Dir(path), "write-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err == nil {
		d, e := os.Open(filepath.Dir(path))
		if e == nil {
			e = d.Sync()
			d.Close()
		}
		err = e
	}
	if err != nil {
		s.failed = errors.New("cursor provider: archive write outcome unknown")
		return s.failed
	}
	s.usedBytes += int64(len(data)) - oldSize
	if info == nil {
		s.entries++
	}
	return nil
}

func (s *Store) next() (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.counter == ^uint64(0) {
		return 0, ErrResourceBudget
	}
	n := s.counter + 1
	data, _ := json.Marshal(struct {
		Counter uint64 `json:"counter"`
	}{n})
	if err := s.atomicWrite(s.recordPath("counter"), data); err != nil {
		return 0, err
	}
	s.counter = n
	return n, nil
}
func (s *Store) save(key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) > 1<<20 {
		return ErrResourceBudget
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.atomicWrite(s.recordPath(key), data)
}
func (s *Store) load(key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.check(); err != nil {
		return err
	}
	data, err := readBounded(s.recordPath(key), 1<<20)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}
func readBounded(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, ErrResourceBudget
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, ErrResourceBudget
	}
	return data, err
}
func (s *Store) archive(data []byte, mediaType string) (*Blob, error) {
	if len(data) > 64<<20 {
		return nil, ErrResourceBudget
	}
	digest := hash(data)
	path := filepath.Join(s.dir, "blobs", digest)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.check(); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
			return nil, errors.New("cursor provider: archive identity mismatch")
		}
	} else if errors.Is(err, os.ErrNotExist) {
		if err := s.atomicWrite(path, data); err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}
	return &Blob{Path: "/v1/blobs/" + digest, Size: int64(len(data)), SHA256: digest, MediaType: mediaType, ExpiresAt: stamp(time.Now().Add(24 * time.Hour))}, nil
}

// ReadBlob reads an already authorized digest from this instance only. It does
// not turn a URL, file URI, model path or a different instance into authorization.
func (s *Store) ReadBlob(digest string) ([]byte, error) {
	if len(digest) != 64 {
		return nil, fmt.Errorf("cursor provider: invalid blob identity")
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return nil, errors.New("cursor provider: invalid blob identity")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.check(); err != nil {
		return nil, err
	}
	data, err := readBounded(filepath.Join(s.dir, "blobs", digest), 64<<20)
	if err == nil && hash(data) != digest {
		return nil, errors.New("cursor provider: corrupt blob")
	}
	return data, err
}
