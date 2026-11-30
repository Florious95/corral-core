import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-opening-a-session-shows-the-phone-sized-screen-then-live-output';
import t0 from '@repo/server/internal/api/reflow_gate_test.go';
import t1 from '@repo/server/internal/api/reflow_snapshot_fallback_test.go';
import t2 from '@repo/server/internal/api/reflow_barrier_test.go';
import t3 from '@repo/server/internal/api/reflow_regression_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'While a reflow epoch is open redraw bytes are drained on the host, and the hand-over from the fresh snapshot back to deltas neither loses nor repeats a byte',
    zh: '重排周期打开期间重画字节在主机上排空，从新快照交回增量的那一刻既不丢也不重复任何字节',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Pipe chunks that arrive while a reflow epoch is open (subscribe or a real resize) or while temporary snapshot recovery is on.
- Capture-and-publish attempts made by the hand-over; a publish queues the snapshot in the connection's single priority slot without blocking.

**State / Branches**
- Epoch open: every chunk is discarded (counted as reflow-discarded bytes and chunks) and marks the epoch dirty; no delta is sent.
- A capture during which any chunk was drained, or during which a synchronized frame is still open, is thrown away and retried; at most 3 captures per attempt.
- A clean capture: the snapshot is queued and delta forwarding resumes under the same lock, so a chunk that arrives during publication goes out as a delta after the snapshot and is never discarded.
- Publish refused (the priority slot is full) or the context cancelled: the epoch stays closed and no delta resumes; the caller retires the mirror (see the overflow contracts).
- All 3 captures contended: one more fresh capture is published. If it was clean, deltas resume at once. Otherwise temporary snapshot recovery starts: chunks stay discarded; a refresh worker, debounced 100 ms after each wake, publishes a changed snapshot at most once per second and never one identical to the last; the first clean capture is published once and deltas resume. A refresh that finds the priority slot full keeps the recovery dirty and retries later; any other refresh failure (capture error, grid mismatch) terminates the connection with close reason "mirror_loss: cannot refresh mirror snapshot".
- A resize whose readback equals the size before it: the epoch ends without a snapshot only if no chunk was drained; otherwise a snapshot follows.
- First subscribe: a chunk selected by the relay just as the epoch ends is held behind the snapshot and sent right after it.

**Boundary Rules**
- Output outside an epoch is never discarded and costs nothing from the reflow budget.
- Content on screen at capture time reaches the client once, in the snapshot; output produced after the hand-over arrives as deltas.
- A redraw burst of more than 2 MiB caused by a resize to 81x25 puts less than 150 KiB on the wire, less than 30 KiB in any 100 ms window, adds exactly one reflow epoch and at least 2 MiB of discarded bytes; the same holds for a first subscribe at 46x42 (wire < 150 KiB, one epoch, ≥ 2 MiB discarded).

**Expected Output / Refusal**
- Capture 1 races a drained "new screen": "new screen" is published after exactly 2 captures and the epoch is closed.
- Every capture races a drained chunk: the attempt fails as unstable after exactly 3 captures, nothing is published, and the epoch stays open.
- A chunk routed while publication is in progress is written after the snapshot ("snapshot" then "delta"), never lost.
- Same geometry with nothing drained: the epoch releases; with one drained chunk it does not.
- Publish refused: one publish call, epoch still open; cancelled during capture: zero publish calls, epoch still open.
- Three contended captures then a clean fallback: 4 captures, "screen-4" published, the next chunk is a delta.
- Recovery: an identical unstable frame is suppressed; a changed unstable frame within 1 s is held; after 1 s it is published; a clean capture is published once and the next chunk is a delta.
- A source updating until the cap: "POST_CAPTURE_MUST_SURVIVE" appears exactly once on the wire up to the "LIVENESS_AFTER_CAP" fence; "CAPTURE_ONCE_MARK" appears only in the snapshot and "POST_RELEASE_LIVE" only in deltas.

**Primary witness**: gate level TestReflowCaptureInvalidatedByDrain, TestReflowPublishAndOpenAreAtomic, TestReflowContendedCaptureFailsClosed, TestReflowUnchangedGeometryCannotLoseDrainedOutput, TestReflowPublishFailureAndCancellationKeepGateClosed, TestReflowContentionReturnsToDeltaAfterStableFallback, TestReflowContentionRecoveryCutsBackToDelta and TestReflowSnapshotRecoveryDeduplicatesAndRateLimits; real tmux TestReflowBarrier, TestInitialSubscribeReflowBarrier, TestReflowBarrierDoesNotDropNormalDelta, TestAstraInitialSnapshotNoOverlap and TestInitialReflowHardCapNoLoss. All GREEN in both ledger runs. The 100 ms refresh debounce is not asserted by any case.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 重排周期（订阅或真实 resize）打开期间、或临时快照恢复开启期间到达的管道块。
- 交接过程中的截图发布尝试；发布把快照放进连接唯一的优先槽，且不阻塞。

**状态与分支**
- 周期打开：每个块都被丢弃（计入重排丢弃字节数与块数）并把周期标为脏；不发任何增量。
- 截图期间只要排空过任何块、或有同步帧仍处于打开状态，这次截图作废重试；每次尝试最多截 3 次。
- 干净的截图：快照入队，增量转发在同一把锁下恢复，因此发布过程中到达的块作为增量排在快照之后发出，绝不被丢弃。
- 发布被拒（优先槽已满）或上下文被取消：周期保持关闭，增量不恢复；由调用方撤销镜像（见溢出契约）。
- 3 次截图都被竞争：再截一次新图并发布。若这次干净，立即恢复增量；否则进入临时快照恢复：块继续丢弃；刷新工作者每次被唤醒后防抖 100 ms，最多每秒发布一帧有变化的快照，与上一帧相同的从不发布；第一次干净截图发布一次后恢复增量。刷新时发现优先槽已满，则保持脏标记稍后重试；其他刷新失败（截图出错、网格不符）以关闭原因 "mirror_loss: cannot refresh mirror snapshot" 终止连接。
- 读回尺寸等于请求前尺寸的 resize：只有在没有排空任何块时才不发快照结束周期，否则补发快照。
- 首次订阅：中继恰在周期结束时选中的块被排在快照之后，紧随快照发出。

**边界约束**
- 周期之外的输出从不丢弃，也不消耗重排预算。
- 截图时屏幕上的内容只到达客户端一次（在快照中）；交接之后产生的输出以增量到达。
- resize 到 81x25 引发的超过 2 MiB 重画突发：线上总量少于 150 KiB，任意 100 ms 窗口少于 30 KiB，重排周期恰好加 1，丢弃字节至少 2 MiB；首次以 46x42 订阅时同样成立（线上 < 150 KiB、一个周期、丢弃 ≥ 2 MiB）。

**预期输出与拒收条件**
- 第 1 次截图与被排空的 "new screen" 竞争：恰好截 2 次后发布 "new screen"，周期关闭。
- 每次截图都与被排空的块竞争：恰好 3 次后以不稳定失败，什么也不发布，周期保持打开。
- 发布进行中被路由的块写在快照之后（先 "snapshot" 后 "delta"），绝不丢失。
- 同尺寸且未排空：周期释放；排空过一个块：不释放。
- 发布被拒：发布调用 1 次，周期仍打开；截图期间被取消：发布调用 0 次，周期仍打开。
- 3 次竞争后兜底截图干净：共截 4 次，发布 "screen-4"，下一个块作为增量发出。
- 恢复模式：相同的不稳定帧被抑制；1 秒内有变化的不稳定帧被扣住；满 1 秒后发布；干净截图发布一次，下一个块作为增量发出。
- 源程序一直刷新到上限：直到 "LIVENESS_AFTER_CAP" 栅栏为止，"POST_CAPTURE_MUST_SURVIVE" 在线上恰好出现一次；"CAPTURE_ONCE_MARK" 只在快照中出现，"POST_RELEASE_LIVE" 只在增量中出现。

**主见证**：闸门级的 TestReflowCaptureInvalidatedByDrain、TestReflowPublishAndOpenAreAtomic、TestReflowContendedCaptureFailsClosed、TestReflowUnchangedGeometryCannotLoseDrainedOutput、TestReflowPublishFailureAndCancellationKeepGateClosed、TestReflowContentionReturnsToDeltaAfterStableFallback、TestReflowContentionRecoveryCutsBackToDelta 与 TestReflowSnapshotRecoveryDeduplicatesAndRateLimits；真实 tmux 的 TestReflowBarrier、TestInitialSubscribeReflowBarrier、TestReflowBarrierDoesNotDropNormalDelta、TestAstraInitialSnapshotNoOverlap 与 TestInitialReflowHardCapNoLoss。两次账本运行均为绿。刷新的 100 ms 防抖没有用例断言。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
