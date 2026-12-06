package bridge

import "context"

// ScrollbackPrefix captures the same range as Scrollback, draining stdout
// to completion but keeping only its first limit bytes.
func (p *Pane) ScrollbackPrefix(ctx context.Context, start, end, limit int) ([]byte, error) {
	cmd, stderr, ctx, cancel := newTmuxCommand(ctx, p.socket, p.timeout, p.scrollbackArgs(start, end)...)
	defer cancel()
	stdout := capturePrefix{limit: max(0, limit)}
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ErrTmuxTimeout
		}
		return nil, classifyTmuxError(stderr.String())
	}
	return stdout.data, nil
}

type capturePrefix struct {
	data  []byte
	limit int
}

func (s *capturePrefix) Write(p []byte) (int, error) {
	keep := min(len(p), s.limit-len(s.data))
	// Grow on demand for small pages, without reserving past the cap.
	if size := len(s.data) + keep; size > cap(s.data) {
		buf := make([]byte, len(s.data), min(s.limit, max(size, 2*cap(s.data))))
		copy(buf, s.data)
		s.data = buf
	}
	s.data = append(s.data, p[:keep]...)
	return len(p), nil
}
