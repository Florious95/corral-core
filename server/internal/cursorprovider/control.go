package cursorprovider

// @contract
// @pre Every ref uses an explicit verified socket; only newly authorized ACP pane IDs are written.
// @post One persistent ignore-size/no-output control client per socket serializes native commands.
// @err Replies are finite; protocol/timeout/I/O loss invalidates the channel without retries.
// @inv No per-byte subprocess, default socket, hidden resize owner, or arbitrary shell command.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var controlOwners = struct {
	sync.Mutex
	entries map[string]*nativeControl
}{entries: map[string]*nativeControl{}}
var errControlLost = errors.New("cursor provider: native control channel lost")

type nativeControl struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	ready   chan error
	done    chan struct{}
	waited  chan struct{}
	gate    chan struct{}
	mu      sync.Mutex
	pending chan error
	err     error
	refs    int
	socket  string
}

func acquireControl(ctx context.Context, socket, session string) (*nativeControl, error) {
	controlOwners.Lock()
	defer controlOwners.Unlock()
	if c := controlOwners.entries[socket]; c != nil {
		select {
		case <-c.done:
			c.close()
			delete(controlOwners.entries, socket)
		default:
			c.refs++
			return c, nil
		}
	}
	c := &nativeControl{ready: make(chan error, 1), done: make(chan struct{}), waited: make(chan struct{}), gate: make(chan struct{}, 1), socket: socket, refs: 1}
	c.cmd = exec.Command("tmux", "-S", socket, "-C", "attach-session", "-f", "ignore-size,no-output", "-t", session)
	var err error
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := c.cmd.StdoutPipe()
	if err != nil {
		c.stdin.Close()
		return nil, err
	}
	if err := c.cmd.Start(); err != nil {
		c.stdin.Close()
		stdout.Close()
		return nil, err
	}
	go c.read(stdout)
	go func() { _ = c.cmd.Wait(); c.fail(errControlLost); close(c.waited) }()
	select {
	case err := <-c.ready:
		if err != nil {
			c.close()
			return nil, err
		}
	case <-c.done:
		c.close()
		return nil, errControlLost
	case <-ctx.Done():
		c.close()
		return nil, ctx.Err()
	}
	controlOwners.entries[socket] = c
	return c, nil
}
func releaseControl(c *nativeControl) {
	if c == nil {
		return
	}
	controlOwners.Lock()
	defer controlOwners.Unlock()
	c.refs--
	if c.refs == 0 {
		if controlOwners.entries[c.socket] == c {
			delete(controlOwners.entries, c.socket)
		}
		c.close()
	}
}
func (c *nativeControl) fail(err error) {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	c.err = err
	close(c.done)
	c.mu.Unlock()
	c.stdin.Close()
	if c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
}
func (c *nativeControl) close() { c.fail(errControlLost); <-c.waited }
func (c *nativeControl) read(source io.Reader) {
	scan := bufio.NewScanner(source)
	scan.Buffer(make([]byte, 4096), 64<<10)
	bootstrap := true
	for scan.Scan() {
		line := scan.Text()
		if strings.HasPrefix(line, "%exit") {
			break
		}
		isEnd := strings.HasPrefix(line, "%end ")
		isError := strings.HasPrefix(line, "%error ")
		if !isEnd && !isError {
			continue
		}
		var err error
		if isError {
			err = errControlLost
		}
		if bootstrap {
			bootstrap = false
			c.ready <- err
			continue
		}
		c.mu.Lock()
		reply := c.pending
		c.pending = nil
		c.mu.Unlock()
		if reply == nil {
			c.fail(errControlLost)
			return
		}
		reply <- err
	}
	c.fail(errControlLost)
}
func (c *nativeControl) command(ctx context.Context, command string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case c.gate <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return errControlLost
	}
	defer func() { <-c.gate }()
	reply := make(chan error, 1)
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return err
	}
	c.pending = reply
	c.mu.Unlock()
	if _, err := io.WriteString(c.stdin, command+"\n"); err != nil {
		c.fail(errControlLost)
		return errControlLost
	}
	// Once queued, preserve command/reply ownership until a reply or bounded
	// host-channel loss. A cancelled binding cannot misassociate the next ack.
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case err := <-reply:
		return err
	case <-timer.C:
		c.fail(errControlLost)
		return errControlLost
	case <-c.done:
		return errControlLost
	}
}
func (c *nativeControl) write(ctx context.Context, pane string, data []byte) (int, error) {
	if len(pane) < 2 || pane[0] != '%' {
		return 0, errControlLost
	}
	for _, r := range pane[1:] {
		if r < '0' || r > '9' {
			return 0, errControlLost
		}
	}
	written := 0
	for len(data) > 0 {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		n := len(data)
		if n > 512 {
			n = 512
		}
		var command strings.Builder
		command.WriteString("send-keys -H -t " + pane + " --")
		for _, b := range data[:n] {
			fmt.Fprintf(&command, " %02x", b)
		}
		if err := c.command(ctx, command.String()); err != nil {
			return written, err
		}
		written += n
		data = data[n:]
	}
	return written, nil
}
