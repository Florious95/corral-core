package api

// Native GUI operations run on bounded ref-ordered lanes, never on the physical WS reader.
// @contract
// @pre validated wire scope; closures retain only their charged bounded request
// @post one ordinary operation per ref at a time; permission/abort can preempt a waiting operation
// @err admission overflow rejects visibly; connection/GUI-plane retirement cancels queued work without resend
// @inv <=8 refs, <=32 queued+inflight requests, <=256KiB wire payload; no idle polling/unbounded input goroutine

import (
	"context"
	"sync"
)

const (
	conversationCommandCount = 32
	conversationCommandBytes = 256 << 10
)

type conversationCommandKey struct {
	ref    string
	urgent bool
}
type conversationWork struct {
	bytes int
	run   func(context.Context)
}
type conversationCommandLanes struct {
	mu           sync.Mutex
	ctx          context.Context
	cancel       context.CancelFunc
	lanes        map[conversationCommandKey][]conversationWork
	refs         map[string]int
	count, bytes int
	workers      sync.WaitGroup // shutdown/tests may join off-reader; admission never waits for a worker
}

func newConversationCommandLanes(parent context.Context) *conversationCommandLanes {
	ctx, cancel := context.WithCancel(parent)
	return &conversationCommandLanes{ctx: ctx, cancel: cancel, lanes: map[conversationCommandKey][]conversationWork{}, refs: map[string]int{}}
}
func (q *conversationCommandLanes) enqueue(ref string, size int, urgent bool, run func(context.Context)) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.ctx.Err() != nil || ref == "" || size <= 0 || size > conversationCommandBytes-q.bytes || q.count >= conversationCommandCount || q.refs[ref] == 0 && len(q.refs) >= maxConversationSubs {
		return false
	}
	key := conversationCommandKey{ref, urgent}
	_, active := q.lanes[key]
	q.lanes[key] = append(q.lanes[key], conversationWork{size, run})
	q.refs[ref]++
	q.count++
	q.bytes += size
	if !active {
		q.workers.Add(1)
		go q.drain(key)
	}
	return true
}
func (q *conversationCommandLanes) releaseLocked(key conversationCommandKey, work conversationWork) {
	q.count--
	q.bytes -= work.bytes
	q.refs[key.ref]--
	if q.refs[key.ref] == 0 {
		delete(q.refs, key.ref)
	}
}
func (q *conversationCommandLanes) drain(key conversationCommandKey) {
	defer q.workers.Done()
	for {
		q.mu.Lock()
		pending := q.lanes[key]
		if len(pending) == 0 {
			delete(q.lanes, key)
			q.mu.Unlock()
			return
		}
		if q.ctx.Err() != nil {
			for _, work := range pending {
				q.releaseLocked(key, work)
			}
			delete(q.lanes, key)
			q.mu.Unlock()
			return
		}
		work := pending[0]
		q.mu.Unlock()
		work.run(q.ctx)
		q.mu.Lock()
		// The head is charged while running; overflow/retirement cannot release it before this return.
		q.lanes[key][0] = conversationWork{}
		q.lanes[key] = q.lanes[key][1:]
		q.releaseLocked(key, work)
		q.mu.Unlock()
	}
}
func (q *conversationCommandLanes) stop() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.cancel()
	refs := make([]string, 0, len(q.refs))
	for ref := range q.refs {
		refs = append(refs, ref)
	}
	return refs
}
func (c *wsConn) commandLanes() *conversationCommandLanes {
	c.convMu.Lock()
	defer c.convMu.Unlock()
	if c.convCommands == nil {
		c.convCommands = newConversationCommandLanes(c.ctx)
	}
	if c.guiAborted.Load() {
		c.convCommands.stop()
	}
	return c.convCommands
}
