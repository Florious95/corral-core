package cursoracp

// @contract
// @pre Transport.Close interrupts blocked reads/writes; callbacks observe context cancellation.
// @post Calls correlate by instance-local IDs; reverse calls never block the stdout reader.
// @err I/O/protocol/budget failures close the instance; started writes retain outcome-unknown semantics.
// @inv No model/process launch, automatic permission, prompt retry, or implicit session/cancel.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"sync"
)

const retainedFrameLimit = 64 << 20

// ClientOptions configures only native frame limits and bounded callbacks.
type ClientOptions struct {
	MaxFrameBytes  int
	OnRequest      func(context.Context, Message) (json.RawMessage, *RPCError)
	OnNotification func(context.Context, Message)
}

// Client owns one duplex JSON-RPC instance and its bounded I/O queues.
type Client struct {
	transport             io.ReadWriteCloser
	codec                 *Codec
	options               ClientOptions
	ctx                   context.Context
	cancel                context.CancelFunc
	done                  chan struct{}
	writes                chan *outbound
	notifications         chan *Record
	requestSlots          chan struct{}
	mu                    sync.Mutex
	err                   error
	next                  uint64
	pending               map[string]*pendingCall
	inbound               map[string]struct{}
	heldBytes             int
	unknownResponses      uint64
	notificationEnqueued  uint64
	notificationCompleted uint64
	notificationChanged   chan struct{}
}

type pendingCall struct {
	work   *outbound
	result chan callResult
}
type callResult struct {
	record *Record
	err    error
}

type outbound struct {
	ctx       context.Context
	data      []byte
	done      chan error
	mu        sync.Mutex
	started   bool
	cancelled bool
}

func (w *outbound) cancelWaiting() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.started {
		w.cancelled = true
	}
	return w.started
}

func (w *outbound) hasStarted() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.started }

// NewClient starts native I/O; it never starts an Agent or authenticates one.
func NewClient(transport io.ReadWriteCloser, options ClientOptions) (*Client, error) {
	if transport == nil {
		return nil, ErrInvalidMessage
	}
	codec, err := NewCodec(transport, transport, options.MaxFrameBytes)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &Client{transport: transport, codec: codec, options: options, ctx: ctx, cancel: cancel, done: make(chan struct{}), writes: make(chan *outbound, 64), notifications: make(chan *Record, 64), requestSlots: make(chan struct{}, 16), pending: make(map[string]*pendingCall), inbound: make(map[string]struct{}), notificationChanged: make(chan struct{})}
	go c.readLoop()
	go c.writeLoop()
	go c.notificationLoop()
	return c, nil
}

// Done closes after an explicit close or fatal native I/O/protocol failure.
func (c *Client) Done() <-chan struct{} { return c.done }

// Err reports the first terminal cause without embedding native payloads.
func (c *Client) Err() error { c.mu.Lock(); defer c.mu.Unlock(); return c.err }

// Close cancels callback contexts and closes only this client's transport.
func (c *Client) Close() error { c.fail(ErrClosed); return nil }

func (c *Client) fail(err error) {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	c.err = err
	for key, p := range c.pending {
		cause := err
		if p.work.hasStarted() {
			cause = errors.Join(err, ErrOutcomeUnknown)
		}
		p.result <- callResult{err: cause}
		delete(c.pending, key)
	}
	c.cancel()
	c.mu.Unlock()
	// Close is an ownership requirement of io.ReadWriteCloser at this seam.
	// Do not wait for external callbacks, which may fail to cooperate.
	_ = c.transport.Close()
	close(c.done)
}

func (c *Client) queue(work *outbound) error {
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return err
	}
	if len(work.data) > retainedFrameLimit-c.heldBytes {
		c.mu.Unlock()
		c.fail(ErrBackpressure)
		return ErrBackpressure
	}
	select {
	case c.writes <- work:
		c.heldBytes += len(work.data)
		c.mu.Unlock()
		return nil
	default:
		c.mu.Unlock()
		c.fail(ErrBackpressure)
		return ErrBackpressure
	}
}

func (c *Client) makeWork(ctx context.Context, message Message) (*outbound, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := Encode(message)
	if err != nil {
		return nil, err
	}
	if len(data) > c.codec.maxFrame {
		return nil, ErrFrameTooLarge
	}
	return &outbound{ctx: ctx, data: append(data, '\n'), done: make(chan error, 1)}, nil
}

// Call waits for exactly one correlated response. Cancellation never retries or
// sends session/cancel; a started write retains ErrOutcomeUnknown semantics.
func (c *Client) Call(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error) {
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return nil, err
	}
	if len(c.pending) >= 64 {
		c.mu.Unlock()
		c.fail(ErrBackpressure)
		return nil, ErrBackpressure
	}
	id := "corral-" + strconv.FormatUint(c.next, 10)
	c.next++
	c.mu.Unlock()
	rawID, _ := json.Marshal(id)
	work, err := c.makeWork(ctx, Message{ID: rawID, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	key, _ := idKey(rawID)
	p := &pendingCall{work: work, result: make(chan callResult, 1)}
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return nil, err
	}
	if len(c.pending) >= 64 {
		c.mu.Unlock()
		c.fail(ErrBackpressure)
		return nil, ErrBackpressure
	}
	c.pending[key] = p
	c.mu.Unlock()
	if err := c.queue(work); err != nil {
		c.mu.Lock()
		delete(c.pending, key)
		c.mu.Unlock()
		return nil, err
	}
	select {
	case result := <-p.result:
		return c.consume(result)
	case <-ctx.Done():
		c.mu.Lock()
		_, waiting := c.pending[key]
		if waiting {
			delete(c.pending, key)
		}
		c.mu.Unlock()
		if !waiting {
			return c.consume(<-p.result)
		}
		if work.cancelWaiting() {
			return nil, errors.Join(ctx.Err(), ErrOutcomeUnknown)
		}
		return nil, ctx.Err()
	}
}

func (c *Client) consume(result callResult) (json.RawMessage, error) {
	if result.record == nil {
		return nil, result.err
	}
	r := result.record
	defer c.releaseRecord(r)
	if r.Error != nil {
		return nil, r.Error
	}
	// Ownership of returned data transfers to the caller; its budget applies
	// after this return, rather than permanently charging the client queue.
	return r.Result, result.err
}

// Notify writes a notification once; success is an I/O receipt, not native effect.
func (c *Client) Notify(ctx context.Context, method string, params json.RawMessage) error {
	work, err := c.makeWork(ctx, Message{Method: method, Params: params})
	if err != nil {
		return err
	}
	return c.sendWork(work)
}

func (c *Client) sendWork(work *outbound) error {
	if err := c.queue(work); err != nil {
		return err
	}
	select {
	case err := <-work.done:
		if err != nil && work.hasStarted() {
			return errors.Join(err, ErrOutcomeUnknown)
		}
		return err
	case <-work.ctx.Done():
		if work.cancelWaiting() {
			return errors.Join(work.ctx.Err(), ErrOutcomeUnknown)
		}
		return work.ctx.Err()
	case <-c.done:
		err := c.Err()
		if work.hasStarted() {
			return errors.Join(err, ErrOutcomeUnknown)
		}
		return err
	}
}

func (c *Client) finishWrite(work *outbound, err error) {
	c.mu.Lock()
	c.heldBytes -= len(work.data)
	work.data = nil // completed writes are not retained by pending call metadata
	c.mu.Unlock()
	work.done <- err
}

func (c *Client) writeLoop() {
	defer func() {
		for {
			select {
			case work := <-c.writes:
				c.finishWrite(work, c.Err())
			default:
				return
			}
		}
	}()
	for {
		select {
		case <-c.ctx.Done():
			return
		case work := <-c.writes:
			work.mu.Lock()
			err := work.ctx.Err()
			if work.cancelled && err == nil {
				err = context.Canceled
			}
			if err == nil {
				err = c.ctx.Err()
			}
			if err == nil {
				work.started = true
			}
			work.mu.Unlock()
			if err != nil {
				c.finishWrite(work, err)
				continue
			}
			err = c.codec.writeBytes(work.data)
			c.finishWrite(work, err)
			if err != nil {
				c.fail(err)
				return
			}
		}
	}
}

func (c *Client) retainRecord(r *Record) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil || len(r.Raw) > retainedFrameLimit-c.heldBytes {
		return false
	}
	c.heldBytes += len(r.Raw)
	return true
}
func (c *Client) releaseRecord(r *Record) {
	c.mu.Lock()
	c.heldBytes -= len(r.Raw)
	c.mu.Unlock()
	r.Close()
}

func (c *Client) readLoop() {
	defer func() {
		for {
			select {
			case r := <-c.notifications:
				c.releaseRecord(r)
			default:
				return
			}
		}
	}()
	for {
		r, err := c.codec.decoder.Decode()
		if err != nil {
			c.fail(err)
			return
		}
		if !c.retainRecord(r) {
			r.Close()
			c.fail(ErrBackpressure)
			return
		}
		if r.IsResponse() {
			c.mu.Lock()
			p, ok := c.pending[r.IDKey()]
			if ok {
				delete(c.pending, r.IDKey())
				p.result <- callResult{record: r}
			} else {
				c.unknownResponses++
			}
			c.mu.Unlock()
			if !ok {
				c.releaseRecord(r)
			}
			continue
		}
		if r.IsRequest() {
			c.mu.Lock()
			_, duplicate := c.inbound[r.IDKey()]
			if !duplicate {
				c.inbound[r.IDKey()] = struct{}{}
			}
			c.mu.Unlock()
			if duplicate {
				c.releaseRecord(r)
				c.fail(ErrInvalidMessage)
				return
			}
			select {
			case c.requestSlots <- struct{}{}:
				go c.handleRequest(r)
			default:
				c.releaseRecord(r)
				c.fail(ErrBackpressure)
				return
			}
			continue
		}
		if c.options.OnNotification == nil {
			c.releaseRecord(r)
			continue
		}
		c.mu.Lock()
		if c.notificationEnqueued == ^uint64(0) {
			c.mu.Unlock()
			c.releaseRecord(r)
			c.fail(ErrBackpressure)
			return
		}
		r.notificationSeq = c.notificationEnqueued + 1
		select {
		case c.notifications <- r:
			c.notificationEnqueued = r.notificationSeq
			c.mu.Unlock()
		default:
			c.mu.Unlock()
			c.releaseRecord(r)
			c.fail(ErrBackpressure)
			return
		}
	}
}

func (c *Client) handleRequest(r *Record) {
	defer func() { c.mu.Lock(); delete(c.inbound, r.IDKey()); c.mu.Unlock(); <-c.requestSlots; c.releaseRecord(r) }()
	if c.ctx.Err() != nil {
		return
	}
	var result json.RawMessage
	var rpcErr *RPCError
	if c.options.OnRequest == nil {
		rpcErr = &RPCError{Code: -32601, Message: "Method not found"}
	} else {
		result, rpcErr = c.options.OnRequest(c.ctx, messageFrom(r.Envelope))
	}
	if result != nil && rpcErr != nil {
		rpcErr = &RPCError{Code: -32603, Message: "Invalid reverse handler result"}
	}
	if result == nil && rpcErr == nil {
		result = json.RawMessage("null")
	}
	if rpcErr != nil {
		result = nil
	}
	work, err := c.makeWork(c.ctx, Message{ID: r.ID, Result: result, Error: rpcErr})
	if err != nil {
		if c.ctx.Err() == nil {
			c.fail(err)
		}
		return
	}
	_ = c.sendWork(work)
}

func (c *Client) notificationLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case r := <-c.notifications:
			called := c.ctx.Err() == nil
			if called {
				c.options.OnNotification(c.ctx, messageFrom(r.Envelope))
			}
			c.releaseRecord(r)
			if called {
				c.mu.Lock()
				c.notificationCompleted = r.notificationSeq
				close(c.notificationChanged)
				c.notificationChanged = make(chan struct{})
				c.mu.Unlock()
			}
		}
	}
}
