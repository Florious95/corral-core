package api

import (
	"context"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestConversationCreditCountsQueuedAndWritingUntilDone(t *testing.T) {
	var p conversationCredit
	a, b := &conversationSub{}, &conversationSub{}
	var tickets []*conversationCreditTicket
	for i := 0; i < 4; i++ {
		sub := a
		if i%2 != 0 {
			sub = b
		}
		ticket := p.reserve(sub, uint64(i+1), protocol.ConversationLiveBytes, false)
		if ticket == nil {
			t.Fatal("exact shared budget refused")
		}
		tickets = append(tickets, ticket)
	}
	if p.reserve(a, 5, 1, false) != nil {
		t.Fatal("all-ref shared credit exceeded")
	}
	p.applied(a, 4)
	p.retire(b)
	if used, _, _ := p.usage(); used != 64<<10 {
		t.Fatalf("queued/inflight bytes released early: %d", used)
	}
	for _, ticket := range tickets {
		ticket.written(false)
		ticket.written(false)
	}
	if used, _, _ := p.usage(); used != 0 {
		t.Fatalf("credit leaked/double released: %d", used)
	}
}

func TestConversationCreditAckBeforeWriterReturnsAndDuplicateAck(t *testing.T) {
	var p conversationCredit
	sub := &conversationSub{}
	ticket := p.reserve(sub, 1, 700, false)
	p.applied(sub, 1)
	if used, _, _ := p.usage(); used != 700 {
		t.Fatal("ACK released actual in-flight bytes")
	}
	ticket.written(false)
	p.applied(sub, 1)
	p.retire(sub)
	if used, _, _ := p.usage(); used != 0 {
		t.Fatal(used)
	}
	control := p.reserve(sub, 0, 100, true)
	control.written(false)
	if _, used, count := p.usage(); used != 0 || count != 0 {
		t.Fatalf("control leak %d/%d", used, count)
	}
}

func TestConversationCreditControlBoundAndCancelledQueuedDrop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sub := &conversationSub{ctx: ctx}
	c := &wsConn{}
	for i := 0; i < 32; i++ {
		var control *conversationCreditTicket
		if i < 16 {
			control = c.convCredit.reserve(sub, 0, 10, true)
		} else {
			control = c.convCredit.reserveTerminal(10)
		}
		if control == nil {
			t.Fatal(i)
		}
	}
	if c.convCredit.reserve(sub, 0, 10, true) != nil || c.convCredit.reserveTerminal(10) != nil {
		t.Fatal("total normal+terminal control count exceeded 32")
	}
	ticket := c.convCredit.reserve(sub, 1, 1000, false)
	cancel()
	// No real socket is required: cancelled GUI frames must be dropped before any WS write.
	if err := c.writeFrame(wsMsg{guiCredit: ticket, guiSub: sub}); err != nil {
		t.Fatal(err)
	}
	if used, _, _ := c.convCredit.usage(); used != 0 {
		t.Fatalf("dropped ticket still charged %d", used)
	}
}
