package cursoracp

// @contract
// @pre Streams belong to one native ACP instance; one reader, multiple writers allowed.
// @post Frames are LF terminated and each write is serialized in its entirety.
// @err Invalid bounds, malformed frames and zero-progress/failed writes are visible.
// @inv No line splitting, output interleaving or implicit request retry.

import (
	"bufio"
	"io"
	"sync"
)

// Codec reads a single native stream and serializes concurrent frame writes.
type Codec struct {
	decoder  *Decoder
	writer   io.Writer
	writeMu  sync.Mutex
	maxFrame int
}

// NewCodec validates streams and bounds; zero selects the native default limit.
func NewCodec(reader io.Reader, writer io.Writer, maxFrameBytes int) (*Codec, error) {
	if maxFrameBytes == 0 {
		maxFrameBytes = MaxFrameBytes
	}
	if reader == nil || writer == nil || maxFrameBytes < 1 || maxFrameBytes > MaxFrameBytes {
		return nil, ErrInvalidMessage
	}
	return &Codec{decoder: &Decoder{reader: bufio.NewReaderSize(reader, 64<<10), budget: sharedBudget, maxFrame: maxFrameBytes, spoolThreshold: spoolAfter}, writer: writer, maxFrame: maxFrameBytes}, nil
}

// Read returns one LF-terminated message; the returned data belongs to the caller.
func (c *Codec) Read() (Message, error) {
	r, err := c.decoder.Decode()
	if err != nil {
		return Message{}, err
	}
	defer r.Close()
	return messageFrom(r.Envelope), nil
}

func messageFrom(e Envelope) Message {
	return Message{JSONRPC: "2.0", ID: e.ID, Method: e.Method, Params: e.Params, Result: e.Result, Error: e.Error}
}

// Write emits one complete NDJSON frame, including through short writers.
func (c *Codec) Write(message Message) error {
	data, err := Encode(message)
	if err != nil {
		return err
	}
	if len(data) > c.maxFrame {
		return ErrFrameTooLarge
	}
	return c.writeBytes(append(data, '\n'))
}

func (c *Codec) writeBytes(data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	for len(data) > 0 {
		n, err := c.writer.Write(data)
		if n < 0 || n > len(data) {
			return io.ErrShortWrite
		}
		data = data[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}
