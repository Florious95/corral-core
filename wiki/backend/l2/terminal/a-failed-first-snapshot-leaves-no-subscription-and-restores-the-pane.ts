import parent from '@native/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror';
import scenario from '@native/backend/e2e/e2e-terminal-a-slow-link-never-shows-a-mirror-with-holes';
import t0 from '@repo/server/internal/api/overflow_recovery_initial_test.go';
import t1 from '@repo/server/internal/api/overflow_recovery_concurrency_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'While the first snapshot is pending, bursts are absorbed without breaking the connection, and a first snapshot that fails or cannot be queued leaves no subscription and the pane at its original size',
    zh: '首帧快照未完成期间，突发输出被吸收而不断开连接；首帧失败或无法入队时，不留下任何订阅，面板回到原始尺寸',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A \`subscribe\` whose first capture is in progress, blocked, failing, or whose snapshot finds the priority slot (capacity 1) already taken.
- Pane output and pipe-loss signals during that window. The subscription's relay owns loss from the moment the pipe is attached, before any snapshot exists.

**State / Branches**
- Pane output while the first capture runs: drained under the initial reflow epoch or held in the subscriber backlog (up to 512 chunks); the connection is not aborted. When the capture completes, the snapshot carries the current screen and later output arrives as deltas; burst bytes already covered by the snapshot are not repeated.
- Capture error with no loss: one \`error\` frame (code \`internal\`, reason "cannot establish fresh mirror snapshot"), no live subscription, the pane back at its size before the subscribe, the connection still healthy.
- Priority slot already full: the connection is aborted with close reason "mirror_loss: ws_send_queue_overflow" (no \`error\` frame gets through); no live subscription; the pane back at its original size.
- Loss published while the first snapshot is pending, then a capture error: the loss wins; the connection is aborted with the bridge cause ("bridge: subscriber queue overflow"); no subscription; the pane restored.
- Capture blocked and the connection cancelled: no subscription, the pane restored, no abort recorded.

**Boundary Rules**
- Every failure path runs the same teardown as an unsubscribe, so the pane geometry is released exactly once.
- A failed first snapshot never leaves a subscription that could later forward deltas without a snapshot in front of them.

**Expected Output / Refusal**
- Subscribe at 108x96 with the capture held; the pane writes 128 KiB of "X" and the title "INITIAL_SNAPSHOT_READY": no abort; after release the snapshot contains the run of X and equals \`capture-pane -e\`; a later title "POST_SUBSCRIBE_LIVE" arrives as a delta; the deltas contain neither the 128 KiB run nor the ready title.
- Subscribe at 108x96 with a capture that returns an error: an \`error\` frame is queued, the connection is not aborted, no subscription remains, the pane reads 80x24.
- Subscribe at 108x96 with the priority slot pre-filled: abort observed, no subscription, the pane reads 80x24.
- Relay held, 1024 paced records emitted (more than the 512-chunk backlog), then a capture error: close reason contains "bridge: subscriber queue overflow", no subscription, the pane reads 80x24.
- A 16 MiB burst while the capture is blocked: no abort within 250 ms; cancelling leaves no subscription and the pane at 80x24.

**Primary witness**: TestInitialSubscribeBurstDoesNotAbortConnection, TestInitialSubscribeDrainDoesNotAbortBlockedCapture, TestInitialSubscribeFullSnapshotQueueAborts, TestInitialSubscribeCaptureErrorReleasesGeometry and TestInitialPublishedLossWinsCaptureFailure (real tmux and bridge), GREEN in both ledger runs. Boundary with the queue contract: that one covers frames of a live subscription; this one covers the window before the first snapshot.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次 \`subscribe\`，其首次截图正在进行、被阻塞、失败，或其快照发现优先槽（容量 1）已被占用。
- 这段时间里的面板输出与管道丢失信号。从挂上管道那一刻起（任何快照存在之前），订阅的中继就负责处理丢失。

**状态与分支**
- 首次截图期间的面板输出：在首个重排周期内被排空，或暂存在订阅者积压中（至多 512 块）；连接不被中止。截图完成后，快照携带当前屏幕，之后的输出以增量到达；已被快照覆盖的突发字节不会重复发送。
- 截图出错且没有丢失：一帧 \`error\`（code \`internal\`，reason "cannot establish fresh mirror snapshot"），不留活订阅，面板回到订阅前的尺寸，连接仍然健康。
- 优先槽已满：连接被中止，关闭原因 "mirror_loss: ws_send_queue_overflow"（不会有 \`error\` 帧送达）；不留活订阅；面板回到原始尺寸。
- 首帧未完成时已发布丢失，随后截图出错：丢失优先；连接以桥接原因（"bridge: subscriber queue overflow"）中止；不留订阅；面板恢复。
- 截图被阻塞时连接被取消：不留订阅，面板恢复，不记录中止。

**边界约束**
- 每条失败路径都走与退订相同的拆除，因此面板尺寸恰好释放一次。
- 失败的首帧绝不会留下一个之后可能在没有快照打头的情况下转发增量的订阅。

**预期输出与拒收条件**
- 以 108x96 订阅且截图被扣住；面板写出 128 KiB 的 "X" 与标题 "INITIAL_SNAPSHOT_READY"：不中止；放行后快照含那串 X 且等于 \`capture-pane -e\`；随后的标题 "POST_SUBSCRIBE_LIVE" 以增量到达；增量里既没有那 128 KiB，也没有就绪标题。
- 以 108x96 订阅且截图返回错误：一帧 \`error\` 入队，连接未被中止，不留订阅，面板读数为 80x24。
- 以 108x96 订阅且优先槽预先占满：观察到中止，不留订阅，面板读数为 80x24。
- 扣住中继，输出 1024 条有节奏的记录（超过 512 块积压），随后截图出错：关闭原因含 "bridge: subscriber queue overflow"，不留订阅，面板读数为 80x24。
- 截图被阻塞时出现 16 MiB 突发：250 ms 内不中止；取消后不留订阅，面板为 80x24。

**主见证**：TestInitialSubscribeBurstDoesNotAbortConnection、TestInitialSubscribeDrainDoesNotAbortBlockedCapture、TestInitialSubscribeFullSnapshotQueueAborts、TestInitialSubscribeCaptureErrorReleasesGeometry 与 TestInitialPublishedLossWinsCaptureFailure（真实 tmux 与桥接），两次账本运行均为绿。与队列契约的分界：那一份覆盖活订阅的帧，这一份覆盖首帧快照之前的时间窗。`,
  },
  scripts: [t0, t1],
} satisfies L2;
