import parent from '@native/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror';
import scenario from '@native/backend/e2e/e2e-terminal-a-slow-link-never-shows-a-mirror-with-holes';
import t0 from '@repo/server/internal/api/overflow_recovery_test.go';
import t1 from '@repo/server/internal/api/overflow_recovery_concurrency_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-full-send-queue-or-lost-pipe-output-ends-the-connection-instead-of-leaving-a-hole.md',
  title: {
    en: 'A full send queue is waited out, but lost pipe output or an overflowing non-waiting send ends the whole connection at once, discarding every queued frame instead of sending a stream with a hole',
    zh: '发送队列满时等待，但一旦管道输出丢失或不等待的发送撞上满队列，就立即结束整条连接并丢弃所有排队帧，而不是发送有缺口的流',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Outbound frames of one connection: control replies, mirror deltas from subscription relays, snapshots and catalog frames. The shared send queue holds 512 frames; snapshots use a separate priority slot of 1; the writer drains the priority slot first, then the queue.
- Loss signals from the pane's pipe fan-out: a subscriber whose 512-chunk backlog overflows publishes "bridge: subscriber queue overflow".

**State / Branches**
- Control reply while the queue is full: the sender waits for room and is never dropped; it returns early only when the connection ends.
- Relay delta while the queue is full: waits for the writer (backpressure is not loss) and is enqueued intact once a slot frees; returns without enqueuing, and without aborting the connection, if its subscription is cancelled.
- Loss published before or while a relay waits: the connection is aborted with close reason "mirror_loss: bridge: subscriber queue overflow"; the waiting delta is not enqueued.
- A non-waiting mirror send that finds the queue full: the connection is aborted with close reason "mirror_loss: ws_send_queue_overflow" and one dropped delta is counted for the connection and for the process.
- Abort (any cause, at most once per connection): cancel the connection, stop the writer, discard every queued frame, close the socket without a close handshake. A frame the writer or the final flush has already taken off the queue is not written; later mirror sends are no-ops; blocked control senders return.
- Ordinary close (no abort): frames queued before the close are still flushed, then the socket closes.

**Boundary Rules**
- No delta is ever written after a loss, and no frame queued before an abort reaches the peer; the peer's read ends with a transport error, not with a deadline.
- The daemon sends no recovery snapshot on the cut connection; recovery is the client reconnecting and subscribing again, which replays the screen.
- One frame write is bounded by 30 s; a write error or timeout closes the connection.

**Expected Output / Refusal**
- Queue of 1 holding a stale delta, then a non-waiting send: the peer's read fails within 2 s, the queue is empty, and a second send leaves it empty.
- Queue of 1 full, relay send waiting: still waiting after 100 ms; after one dequeue it returns true and "queued-delta" is the next queued frame; the connection is not aborted.
- Same, then loss published: the send returns false, the connection is aborted, the queue is empty.
- Same, then the subscription is cancelled: the send returns false and the connection is not aborted.
- The writer holds a frame it already dequeued, the queue is refilled and overflows: zero write attempts, empty queue, the peer's transport ends.
- The final flush holds a dequeued frame when an abort with the bridge cause arrives: zero write attempts, the peer's transport ends.
- Real tmux and bridge: writer held, a control sender blocked on a full queue, the pane emits 640 records of more than 512 bytes: abort with the bridge cause, the blocked control sender returns, the queue is empty, the peer's transport ends.

**Primary witness**: TestWSQueueOverflowAbortsOnceAndDiscardsQueue, TestMirrorQueueBackpressureWaitsForWriter, TestMirrorQueueBackpressureObservesSubscriberLoss, TestMirrorQueueBackpressureObservesContext, TestWSOverflowStopsDequeuedWriterFrame, TestAbortDoesNotFlushFrameAlreadyDequeuedByFlush and TestReadyRelayOverflowWhileControlSendBlocked, GREEN in both ledger runs. The 30 s write timeout has no witness. The build-tagged delta-merge suite is not a witness (folded attachment).`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一条连接的出站帧：控制回复、订阅中继的镜像增量、快照与目录帧。共享发送队列容纳 512 帧；快照走单独的、容量为 1 的优先槽；写端先取优先槽，再取队列。
- 面板管道扇出的丢失信号：某个订阅者的 512 块积压溢出时发布 "bridge: subscriber queue overflow"。

**状态与分支**
- 队列满时的控制回复：发送方等待空位，绝不丢弃；只有连接结束时才提前返回。
- 队列满时的中继增量：等待写端（背压不是丢失），有空位后原样入队；若其订阅被取消，则不入队返回，也不中止连接。
- 中继等待之前或等待期间发布了丢失：连接被中止，关闭原因 "mirror_loss: bridge: subscriber queue overflow"；等待中的增量不入队。
- 不等待的镜像发送遇到满队列：连接被中止，关闭原因 "mirror_loss: ws_send_queue_overflow"，连接与进程各计一次丢弃的增量。
- 中止（任何原因，每条连接至多一次）：取消连接、停止写端、丢弃所有排队帧、不做关闭握手直接关闭套接字。写端或最后冲刷已从队列取出的帧不会被写出；之后的镜像发送都是空操作；被阻塞的控制发送方返回。
- 普通关闭（非中止）：关闭前排队的帧仍会被冲刷，然后关闭套接字。

**边界约束**
- 丢失之后绝不写出任何增量，中止前排队的帧一个也到不了对端；对端的读取以传输错误结束，而不是超时。
- 守护进程不在被切断的连接上发送恢复快照；恢复由客户端重连并重新订阅完成，订阅会重放屏幕。
- 单帧写入上限 30 秒；写错误或超时关闭连接。

**预期输出与拒收条件**
- 容量为 1 的队列里放着一帧旧增量，再做一次不等待的发送：对端读取在 2 秒内失败，队列为空，第二次发送后队列仍为空。
- 容量为 1 的队列已满，中继发送在等待：100 ms 后仍在等待；取走一帧后返回 true，下一帧排队的就是 "queued-delta"；连接未被中止。
- 同上，随后发布丢失：发送返回 false，连接被中止，队列为空。
- 同上，随后取消订阅：发送返回 false，连接未被中止。
- 写端扣着一帧已出队的帧，队列被重新填满并溢出：写入尝试 0 次，队列为空，对端传输结束。
- 最后冲刷扣着一帧已出队的帧时，带桥接原因的中止到来：写入尝试 0 次，对端传输结束。
- 真实 tmux 与桥接：写端被扣住，一个控制发送方阻塞在满队列上，面板输出 640 条、每条超过 512 字节的记录：以桥接原因中止，被阻塞的控制发送方返回，队列为空，对端传输结束。

**主见证**：TestWSQueueOverflowAbortsOnceAndDiscardsQueue、TestMirrorQueueBackpressureWaitsForWriter、TestMirrorQueueBackpressureObservesSubscriberLoss、TestMirrorQueueBackpressureObservesContext、TestWSOverflowStopsDequeuedWriterFrame、TestAbortDoesNotFlushFrameAlreadyDequeuedByFlush 与 TestReadyRelayOverflowWhileControlSendBlocked，两次账本运行均为绿。30 秒写超时没有见证。带构建标签的增量合并测试集不是见证（见折叠附件）。`,
  },
  scripts: [t0, t1],
} satisfies L2;
