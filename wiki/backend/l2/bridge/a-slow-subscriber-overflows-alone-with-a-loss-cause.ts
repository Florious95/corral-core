import parent from '@native/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror';
import scenario from '@native/backend/e2e/e2e-terminal-a-slow-link-never-shows-a-mirror-with-holes';
import t0 from '@repo/server/internal/bridge/overflow_recovery_candidate_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A subscriber whose 512-chunk queue is full is cut off alone: its stale bytes are discarded, a loss cause is published, and the shared pipe keeps feeding the others',
    zh: '队列（512 块）已满的订阅者被单独切断：丢弃其过时字节，发布丢失原因，共享管道继续向其他订阅者供数',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A chunk read from the pane's FIFO is offered to every subscriber of that pane. Each subscriber has a private queue of 512 chunks and a loss channel that holds at most one cause.
- A queue fills when its consumer does not read: a slow client, or a subscription whose first frame is still being prepared while its relay gate is closed.

**State / Branches**
- The queue has room: the chunk is appended.
- The queue is full: under the same lock that serialises fan-out and detach, the subscriber is removed from the pipe and its reference released; the cause \`bridge: subscriber queue overflow\` is put on its loss channel; every chunk still queued for it is discarded; then its loss and data channels are closed.
- The other subscribers are not affected and keep receiving every chunk in order.
- If the cut subscriber was the last one, the normal owner-checked teardown of the pipe is scheduled.
- The cut subscriber's own detach, called once or many times later, changes nothing: no second release.
- A normal end of the pipe (end of file, displacement) closes the loss channel without a cause.

**Boundary Rules**
- Queue limit 512 chunks per subscriber; FIFO read buffer 65536 bytes per chunk.
- An overflow never rebuilds the pane's pipe: the pipe generation is unchanged.
- At most one loss cause per subscriber; data after the loss boundary is never delivered to it.

**Expected Output / Refusal**
- Two subscribers whose queues hold one chunk, fed the 36 single bytes \`0123456789abcdefghijklmnopqrstuvwxyz\` while only the fast one reads: the fast one receives all 36 bytes in order (same SHA-256 as the source); the slow one's data channel is closed with no chunk left; the pipe holds 1 reference and 1 member.
- Detaching the slow subscriber twice leaves 1 reference, 1 member and generation 1; one more source byte \`!\` reaches the fast subscriber.
- Above the bridge, the WebSocket connection that owned the cut subscriber is terminated with a close reason \`mirror_loss: bridge: subscriber queue overflow\`; the client recovers by reconnecting and subscribing, which sends a fresh snapshot. That step belongs to the API overflow suites (for example TestReadyRelayOverflowWhileControlSendBlocked), not to this note's witness.

**Primary witness**: TestSubscriberOverflowStopsOnlySlowSubscriber (overflow_recovery_candidate_test.go), GREEN in both ledger runs. It drives the fan-out loop over an \`os.Pipe\` without tmux, and it does not read the loss channel, so the cause value is unasserted at this layer.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 从面板 FIFO 读到的每个块都提供给该面板的每个订阅者。每个订阅者有一个 512 块的私有队列，以及一个至多容纳一个原因的丢失通道。
- 当消费者不读取时队列会被填满：慢客户端，或首帧仍在准备、中继闸门尚未打开的订阅。

**状态与分支**
- 队列有空位：追加该块。
- 队列已满：在串行化扇出与解除订阅的同一把锁内，把该订阅者从管道中移除并释放其引用；把原因 \`bridge: subscriber queue overflow\` 放入其丢失通道；丢弃仍排队给它的所有块；然后关闭其丢失通道与数据通道。
- 其他订阅者不受影响，继续按顺序收到每个块。
- 若被切断的是最后一个订阅者，则安排正常的、带归属检查的管道拆除。
- 被切断的订阅者之后自己调用解除订阅，无论一次还是多次，都不产生变化：不会二次释放。
- 管道正常结束（文件结束、被外部拆除）时关闭丢失通道，不带原因。

**边界约束**
- 每个订阅者队列上限 512 块；每块的 FIFO 读缓冲为 65536 字节。
- 溢出绝不重建面板管道：管道的代号不变。
- 每个订阅者至多一个丢失原因；丢失边界之后的数据绝不再交给它。

**预期输出与拒收条件**
- 两个队列只能容纳一个块的订阅者，在只有快订阅者读取时被逐个喂入 36 个单字节 \`0123456789abcdefghijklmnopqrstuvwxyz\`：快订阅者按顺序收到全部 36 个字节（SHA-256 与源一致）；慢订阅者的数据通道已关闭且没有残留块；管道持有 1 个引用、1 个成员。
- 对慢订阅者解除订阅两次后，仍为 1 个引用、1 个成员、代号 1；再写入一个源字节 \`!\`，快订阅者收到它。
- 在桥接层之上，拥有被切断订阅者的 WebSocket 连接以关闭原因 \`mirror_loss: bridge: subscriber queue overflow\` 被终止；客户端通过重连并订阅来恢复，订阅会发送一份新快照。这一步属于 API 溢出测试集（例如 TestReadyRelayOverflowWhileControlSendBlocked），不是本笔记的见证。

**主见证**：TestSubscriberOverflowStopsOnlySlowSubscriber（overflow_recovery_candidate_test.go），两次账本运行均为绿。它在不使用 tmux 的 \`os.Pipe\` 上驱动扇出循环，且不读取丢失通道，因此原因的取值在这一层未被断言。`,
  },
  scripts: [t0],
} satisfies L2;
