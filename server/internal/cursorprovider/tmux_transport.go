package cursorprovider

// @consumes internal/bridge
// @contract
// @pre Explicit verified socket/session, authorized cwd/executable and private scratch.
// @post Native exec agent acp uses raw/no-echo; shared pipe-pane stdout and stderr are separate.
// @err Startup, ownership, termios and I/O loss fail visibly and clean only owned resources.
// @inv No private Agent worker, existing-TUI takeover, default socket or idle subprocess polling.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// TmuxOptions is host-only configuration. Executable is an explicitly verified
// official agent path, or an explicit no-model offline test fixture.
type TmuxOptions struct{ Socket, Session, CWD, Executable, PrivateRoot string }

// TmuxTransport reuses the existing raw pipe-pane fanout and a persistent native
// control client. It owns a binding, not the user's Agent/pane lifetime.
type TmuxTransport struct {
	socket, pane, dir, ttyPath, binding, panePID string
	stderr                                       *os.File
	termState                                    *term.State
	commands                                     *nativeControl
	ctx                                          context.Context
	cancel                                       context.CancelFunc
	source                                       <-chan []byte
	loss                                         <-chan error
	detach                                       func()
	buffer                                       []byte
	closed, diagnosticFailed                     atomic.Bool
	stderrBytes                                  atomic.Int64
	stderrDone                                   chan struct{}
	drainStarted                                 bool
	readMu, writeMu                              sync.Mutex
	once                                         sync.Once
	closeErr                                     error
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
func tmuxRun(ctx context.Context, socket string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", append([]string{"-S", socket}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("cursor provider: native tmux command failed")
	}
	return strings.TrimSpace(string(out)), nil
}
func waitFile(ctx context.Context, path string) error {
	timer := time.NewTicker(10 * time.Millisecond)
	defer timer.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// NewTmuxTransport creates only an explicitly requested new ACP pane. It never
// modifies an existing TUI or guesses a default tmux socket/Agent executable.
func NewTmuxTransport(ctx context.Context, options TmuxOptions) (result *TmuxTransport, resultErr error) {
	for _, p := range []string{options.Socket, options.CWD, options.Executable, options.PrivateRoot} {
		if !filepath.IsAbs(p) {
			return nil, errors.New("cursor provider: native paths must be absolute")
		}
	}
	if options.Session == "" {
		return nil, errors.New("cursor provider: native session required")
	}
	if info, err := os.Lstat(options.Socket); err != nil || info.Mode()&os.ModeSocket == 0 {
		return nil, errors.New("cursor provider: explicit socket unavailable")
	}
	actual, err := tmuxRun(ctx, options.Socket, "display-message", "-p", "#{socket_path}")
	if err != nil || actual != options.Socket {
		return nil, errors.New("cursor provider: socket identity mismatch")
	}
	if info, err := os.Stat(options.Executable); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return nil, errors.New("cursor provider: authorized executable unavailable")
	}
	if info, err := os.Lstat(options.PrivateRoot); err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("cursor provider: scratch must be private")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp(options.PrivateRoot, "cursor-native-")
	if err != nil {
		return nil, err
	}
	lifeCtx, lifeCancel := context.WithCancel(context.Background())
	t := &TmuxTransport{socket: options.Socket, dir: dir, ctx: lifeCtx, cancel: lifeCancel, stderrDone: make(chan struct{})}
	ok := false
	defer func() {
		if !ok {
			if t.pane != "" {
				_, cleanupErr := tmuxRun(context.Background(), t.socket, "kill-pane", "-t", t.pane)
				resultErr = errors.Join(resultErr, cleanupErr)
			}
			resultErr = errors.Join(resultErr, t.Close())
		}
	}()
	errPath := filepath.Join(dir, "stderr.fifo")
	if err := unix.Mkfifo(errPath, 0600); err != nil {
		return nil, err
	}
	fd, err := unix.Open(errPath, unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0600)
	if err != nil {
		return nil, err
	}
	t.stderr = os.NewFile(uintptr(fd), errPath)
	nativeReady := filepath.Join(dir, "native-ready")
	command := "exec 2>" + shellQuote(errPath) + "; printf ready >" + shellQuote(nativeReady) + "; exec " + shellQuote(options.Executable) + " acp"
	t.pane, err = bridge.CreateWindow(ctx, options.Socket, options.Session, options.CWD, "Cursor ACP", []string{"/bin/sh", "-c", command})
	if err != nil {
		return nil, err
	}
	if err := waitFile(ctx, nativeReady); err != nil {
		return nil, err
	}
	t.ttyPath, err = tmuxRun(ctx, options.Socket, "display-message", "-p", "-t", t.pane, "#{pane_tty}")
	if err != nil || !strings.HasPrefix(t.ttyPath, "/dev/") {
		return nil, errors.New("cursor provider: invalid native tty")
	}
	fd, err = unix.Open(t.ttyPath, unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	t.termState, err = term.MakeRaw(fd)
	unix.Close(fd)
	if err != nil {
		return nil, errors.New("cursor provider: raw/no-echo failed")
	}
	t.binding = uuid()
	if _, err := tmuxRun(ctx, options.Socket, "set-option", "-p", "-t", t.pane, "@corral_acp_binding", t.binding); err != nil {
		return nil, err
	}
	t.panePID, err = tmuxRun(ctx, options.Socket, "display-message", "-p", "-t", t.pane, "#{pane_pid}")
	if err != nil {
		return nil, err
	}
	t.commands, err = acquireControl(ctx, options.Socket, options.Session)
	if err != nil {
		return nil, err
	}
	piped, err := tmuxRun(ctx, options.Socket, "display-message", "-p", "-t", t.pane, "#{pane_pipe}")
	if err != nil || piped != "0" {
		return nil, errors.New("cursor provider: native pipe already owned")
	}
	t.source, t.loss, t.detach, err = bridge.NewPane(options.Socket, t.pane).WithTimeout(3 * time.Second).SubscribeWithLoss(ctx)
	if err != nil {
		return nil, err
	}
	fd, err = unix.Open(errPath, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	reader := os.NewFile(uintptr(fd), errPath)
	t.stderr.Close()
	t.stderr = reader
	t.drainStarted = true
	go t.drainStderr()
	ok = true
	return t, nil
}

// Pane is the exact newly created pane ID, not a window wildcard.
func (t *TmuxTransport) Pane() string { return t.pane }

// StderrBytes reports content-free operands; stderr never enters native ACP stdout.
func (t *TmuxTransport) StderrBytes() int64 { return t.stderrBytes.Load() }

// StderrDiagnosticFailed reports storage loss while stderr draining continues.
func (t *TmuxTransport) StderrDiagnosticFailed() bool { return t.diagnosticFailed.Load() }

// Read returns original pipe-pane bytes and the bridge's explicit loss/EOF cause.
func (t *TmuxTransport) Read(p []byte) (int, error) {
	t.readMu.Lock()
	defer t.readMu.Unlock()
	if len(p) == 0 {
		return 0, nil
	}
	for len(t.buffer) == 0 {
		if t.closed.Load() {
			return 0, os.ErrClosed
		}
		select {
		case <-t.ctx.Done():
			return 0, os.ErrClosed
		case chunk, ok := <-t.source:
			if !ok {
				select {
				case err := <-t.loss:
					if err != nil {
						return 0, err
					}
				default:
				}
				return 0, io.EOF
			}
			t.buffer = chunk
		}
	}
	n := copy(p, t.buffer)
	t.buffer = t.buffer[n:]
	return n, nil
}

// Write sends native bytes through the socket's persistent, serialized hex-input channel.
func (t *TmuxTransport) Write(p []byte) (int, error) {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	if t.closed.Load() {
		return 0, os.ErrClosed
	}
	return t.commands.write(t.ctx, t.pane, p)
}
func (t *TmuxTransport) drainStderr() {
	defer close(t.stderrDone)
	path := filepath.Join(t.dir, "stderr.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.diagnosticFailed.Store(true)
		f = nil
	}
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	size := 0
	buffer := make([]byte, 32<<10)
	for {
		n, readErr := t.stderr.Read(buffer)
		if n > 0 {
			t.stderrBytes.Add(int64(n))
			line := []byte(fmt.Sprintf("stderr_bytes=%d\n", n))
			if f != nil {
				if size+len(line) > 8<<20 {
					f.Close()
					_ = os.Remove(path + ".2")
					_ = os.Rename(path+".1", path+".2")
					_ = os.Rename(path, path+".1")
					f, err = os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
					size = 0
					if err != nil {
						t.diagnosticFailed.Store(true)
						f = nil
					}
				}
				if f != nil {
					if _, err := f.Write(line); err != nil {
						t.diagnosticFailed.Store(true)
						f.Close()
						f = nil
					} else {
						size += len(line)
					}
				}
			}
		}
		if readErr != nil {
			return
		}
	}
}

// Close disposes only this binding. Termios is restored only if ownership,
// tty and pane PID still match, and an already-lost pipe is never detached anew.
func (t *TmuxTransport) Close() error {
	t.once.Do(func() {
		t.closed.Store(true)
		if t.cancel != nil {
			t.cancel()
		}
		if t.stderr != nil {
			t.stderr.Close()
		}
		t.writeMu.Lock()
		releaseControl(t.commands)
		t.writeMu.Unlock()
		if t.detach != nil {
			t.detach()
		}
		if t.termState != nil && t.binding != "" {
			identity, err := tmuxRun(context.Background(), t.socket, "display-message", "-p", "-t", t.pane, "#{@corral_acp_binding}\t#{pane_tty}\t#{pane_pid}")
			if err == nil && identity == t.binding+"\t"+t.ttyPath+"\t"+t.panePID {
				fd, err := unix.Open(t.ttyPath, unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
				if err == nil {
					err = term.Restore(fd, t.termState)
					unix.Close(fd)
				}
				if err != nil && !errors.Is(err, syscall.EIO) && !errors.Is(err, syscall.ENXIO) && !errors.Is(err, syscall.ENOENT) {
					t.closeErr = err
				}
				_, _ = tmuxRun(context.Background(), t.socket, "set-option", "-pu", "-t", t.pane, "@corral_acp_binding")
			}
		}
		if t.drainStarted {
			select {
			case <-t.stderrDone:
			case <-time.After(time.Second):
				t.closeErr = errors.New("cursor provider: stderr cleanup timed out")
			}
		}
		_ = os.RemoveAll(t.dir)
	})
	return t.closeErr
}

var _ io.ReadWriteCloser = (*TmuxTransport)(nil)
