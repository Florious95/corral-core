package api

// Windowed GUI credit covers queued, writing and unacknowledged wire bytes across all refs.
// @consumes internal/protocol
// @contract
// @pre complete encoded envelopes are admitted before queueing, each ticket has one writer completion
// @post acknowledgement or retirement releases bytes only after the writer drops/completes that ticket
// @err exhausted GUI credit requests a local small-window resync, never WS/TUI cancellation
// @inv data <=64KiB; control <=32 envelopes/64KiB; cancelled queued bytes cannot be uncharged early

import (
	"sync"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type conversationCredit struct {
	mu                            sync.Mutex
	bytes, controlBytes, controls int
	tickets                       map[*conversationCreditTicket]struct{}
}

type conversationCreditTicket struct {
	pool                          *conversationCredit
	sub                           *conversationSub
	seq                           uint64
	bytes                         int
	control, done, acked, retired bool // pool.mu
}

func (p *conversationCredit) reserve(sub *conversationSub, seq uint64, size int, control bool) *conversationCreditTicket {
	return p.reserveWithin(sub, seq, size, control, false)
}

// Half the envelope slots and 16KiB are retained for <=16 scoped terminal notices
// (8 current subscriptions + 8 command refs), within the same 32/64KiB total control bound.
func (p *conversationCredit) reserveTerminal(size int) *conversationCreditTicket {
	return p.reserveWithin(nil, 0, size, true, true)
}
func (p *conversationCredit) reserveWithin(sub *conversationSub, seq uint64, size int, control, terminal bool) *conversationCreditTicket {
	if size <= 0 || size > protocol.ConversationLiveBytes {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if control {
		count, bytes := 16, 48<<10
		if terminal {
			count, bytes = 32, 64<<10
		}
		if p.controls >= count || size > bytes-p.controlBytes {
			return nil
		}
	} else if size > protocol.ConversationLiveCreditBytes-p.bytes {
		return nil
	}
	if p.tickets == nil {
		p.tickets = make(map[*conversationCreditTicket]struct{})
	}
	t := &conversationCreditTicket{pool: p, sub: sub, seq: seq, bytes: size, control: control}
	p.tickets[t] = struct{}{}
	if control {
		p.controls++
		p.controlBytes += size
	} else {
		p.bytes += size
	}
	return t
}

func (p *conversationCredit) releaseLocked(t *conversationCreditTicket) {
	if _, exists := p.tickets[t]; !exists {
		return
	}
	delete(p.tickets, t)
	if t.control {
		p.controls--
		p.controlBytes -= t.bytes
	} else {
		p.bytes -= t.bytes
	}
}

// written is also used for a cancelled queued message, or failure before queue admission.
func (t *conversationCreditTicket) written(dropped bool) {
	if t == nil {
		return
	}
	p := t.pool
	p.mu.Lock()
	defer p.mu.Unlock()
	t.done = true
	if dropped || t.control || t.acked || t.retired {
		p.releaseLocked(t)
	}
}

func (p *conversationCredit) applied(sub *conversationSub, seq uint64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for t := range p.tickets {
		if t.sub == sub && !t.control && t.seq <= seq {
			t.acked = true
			if t.done {
				p.releaseLocked(t)
			}
		}
	}
}

func (p *conversationCredit) retire(sub *conversationSub) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for t := range p.tickets {
		if t.sub == sub {
			t.retired = true
			if t.done {
				p.releaseLocked(t)
			}
		}
	}
}

func (p *conversationCredit) usage() (int, int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bytes, p.controlBytes, p.controls
}
