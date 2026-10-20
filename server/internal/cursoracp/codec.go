package cursoracp

// @contract
// @pre A private spool directory and native stdout reader are supplied by the owner.
// @post A complete LF/CRLF record is decoded once; spool files are removed on every path.
// @err Partial EOF, oversized input, malformed JSON and exhausted shared budgets fail visibly.
// @inv At most two large records; retained native read/decode reservations total at most 64 MiB.

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// MaxFrameBytes is the native frame limit, excluding the LF/optional CR framing.
const (
	MaxFrameBytes = 32 << 20
	spoolAfter    = 4 << 20
)

// Frame and budget errors terminate a native binding rather than discarding bytes.
var (
	ErrFrameTooLarge = errors.New("cursor ACP: native record exceeds 32 MiB")
	ErrPartialRecord = ErrTruncatedFrame
	ErrBackpressure  = errors.New("cursor ACP: native decode budget exhausted")
	sharedBudget     = &decodeBudget{limit: 64 << 20, maxLarge: 2}
)

// A two-byte reservation per source byte allows for a decoded scalar copy in
// addition to the source. These are native-data budgets, not Go heap/RSS limits.
type decodeBudget struct {
	mu       sync.Mutex
	limit    int64
	used     int64
	maxLarge int
	large    int
}

func (b *decodeBudget) reserve(n int64, large bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n > b.limit-b.used || (large && b.large >= b.maxLarge) {
		return false
	}
	b.used += n
	if large {
		b.large++
	}
	return true
}

func (b *decodeBudget) release(n int64, large bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used -= n
	if large {
		b.large--
	}
}

// Record owns a native-data reservation. Close after consuming it; retaining
// unbounded events cannot silently defeat the package-wide memory budget.
type Record struct {
	Envelope
	once            sync.Once
	release         func()
	notificationSeq uint64
}

// Close idempotently releases this record's native-data reservation.
func (r *Record) Close() error {
	r.once.Do(func() {
		if r.release != nil {
			r.release()
		}
	})
	return nil
}

// Decoder is used by one stdout-reader goroutine. Decode errors are terminal:
// the caller must close its native binding, never skip damaged input and write on.
type Decoder struct {
	reader         *bufio.Reader
	spoolDir       string
	budget         *decodeBudget
	maxFrame       int
	spoolThreshold int
}

// NewDecoder supplies an explicitly private spool for the internal native reader.
func NewDecoder(r io.Reader, spoolDir string) (*Decoder, error) {
	info, err := os.Lstat(spoolDir)
	if err != nil || !filepath.IsAbs(spoolDir) || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("cursor ACP: spool directory must be private and absolute")
	}
	return &Decoder{reader: bufio.NewReaderSize(r, 64<<10), spoolDir: spoolDir, budget: sharedBudget, maxFrame: MaxFrameBytes, spoolThreshold: spoolAfter}, nil
}

// Decode reads one complete NDJSON frame; the caller must close its reservation.
func (d *Decoder) Decode() (_ *Record, resultErr error) {
	var raw []byte
	var spool *os.File
	var privateDir string
	var size int
	var last byte
	var reserved int64
	var large, handedOff bool
	defer func() {
		if spool != nil {
			_ = spool.Close()
			_ = os.Remove(spool.Name())
		}
		if privateDir != "" {
			_ = os.Remove(privateDir)
		}
		if !handedOff {
			d.budget.release(reserved, large)
		}
	}()
	for {
		chunk, err := d.reader.ReadSlice('\n')
		complete := len(chunk) > 0 && chunk[len(chunk)-1] == '\n'
		if complete {
			chunk = chunk[:len(chunk)-1]
		}
		size += len(chunk)
		if len(chunk) > 0 {
			last = chunk[len(chunk)-1]
		}
		// One possible framing CR may straddle a ReadSlice boundary.
		if size > d.maxFrame+1 {
			return nil, ErrFrameTooLarge
		}
		if spool == nil && size > d.spoolThreshold {
			if !d.budget.reserve(0, true) {
				return nil, ErrBackpressure
			}
			large = true
			dir := d.spoolDir
			if dir == "" {
				privateDir, resultErr = os.MkdirTemp("", "corral-acp-")
				if resultErr != nil {
					return nil, errors.New("cursor ACP: cannot create private spool directory")
				}
				dir = privateDir
			}
			spool, resultErr = os.CreateTemp(dir, "acp-*.ndjson")
			if resultErr != nil {
				return nil, errors.New("cursor ACP: cannot create private stdout spool")
			}
			if _, resultErr = spool.Write(raw); resultErr != nil {
				return nil, errors.New("cursor ACP: stdout spool write failed")
			}
			raw = nil
			d.budget.release(reserved, false)
			reserved = 0
		}
		if spool != nil {
			if _, resultErr = spool.Write(chunk); resultErr != nil {
				return nil, errors.New("cursor ACP: stdout spool write failed")
			}
		} else {
			weight := int64(len(chunk)) * 2
			if !d.budget.reserve(weight, false) {
				return nil, ErrBackpressure
			}
			reserved += weight
			raw = append(raw, chunk...)
		}
		if complete {
			break
		}
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			if errors.Is(err, io.EOF) {
				if size == 0 {
					return nil, io.EOF
				}
				return nil, ErrPartialRecord
			}
			return nil, err
		}
	}
	if size > 0 && last == '\r' {
		size--
		if spool == nil {
			raw = raw[:size]
		}
	}
	if size > d.maxFrame {
		return nil, ErrFrameTooLarge
	}
	if spool != nil {
		reserved = int64(size) * 2
		if !d.budget.reserve(reserved, false) {
			reserved = 0
			return nil, ErrBackpressure
		}
		raw = make([]byte, size)
		if _, err := spool.Seek(0, io.SeekStart); err != nil {
			return nil, errors.New("cursor ACP: stdout spool seek failed")
		}
		if _, err := io.ReadFull(spool, raw); err != nil {
			return nil, errors.New("cursor ACP: stdout spool read failed")
		}
	}
	envelope, err := decodeEnvelope(raw)
	if err != nil {
		return nil, err
	}
	handedOff = true
	return &Record{Envelope: envelope, release: func() { d.budget.release(reserved, large) }}, nil
}
