package cursoracp

// @contract
// @pre Called outside this Client's callbacks without holding a callback-needed lock.
// @post The captured notification prefix returned normally and released retained records.
// @err Context/close/protocol failures before the target completes are never successful flushes.
// @inv Reader/reverse RPC continue; no marker frame, RPC, polling or extending target.

import "context"

// FlushNotifications waits for a fixed prefix of the serial notification queue.
// It is not a native Agent acknowledgement or a wait for background tools, and
// must never be invoked by a callback (or its synchronous dependency).
func (c *Client) FlushNotifications(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	target := c.notificationEnqueued
	for {
		if c.notificationCompleted >= target {
			c.mu.Unlock()
			return nil
		}
		if err := ctx.Err(); err != nil {
			c.mu.Unlock()
			return err
		}
		if c.err != nil {
			err := c.err
			c.mu.Unlock()
			return err
		}
		progress := c.notificationChanged
		c.mu.Unlock()
		select {
		case <-progress:
		case <-ctx.Done():
		case <-c.done:
		}
		c.mu.Lock()
	}
}
