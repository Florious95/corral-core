import parent from '@native/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror';
import scenario from '@native/backend/e2e/e2e-terminal-a-slow-link-never-shows-a-mirror-with-holes';
import t0 from '@repo/server/internal/api/sendq_metrics_test.go';
import t1 from '@repo/server/internal/api/reflow_observation_test.go';
import t2 from '@repo/server/internal/api/reflow_barrier_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/send-queue-health-and-reflow-decisions-are-logged-per-connection.md',
  title: {
    en: 'Each connection counts its own queue, wire and reflow activity apart from the process totals, logs them in one line when it ends, and each reflow hand-over logs one metadata-only decision line',
    zh: '每条连接把自己的队列、线上字节与重排活动与进程累计分开计数，在结束时记为一行日志；每次重排交接记一行只含元数据的决策日志',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Events on one connection: a mirror delta enqueued, a snapshot queued, a binary frame written successfully, a pipe chunk drained during a reflow epoch, an epoch opened, a subscribe frame, a resize snapshot, an abort for queue overflow, and the connection's teardown.
- Each reflow hand-over (first subscribe or real resize), successful or not.

**State / Branches**
- Per-connection counters: deltas dropped, snapshots pushed, snapshots from resize, snapshots from subscribe, frames sent, delta wire bytes, snapshot wire bytes, reflow-discarded bytes, reflow-discarded chunks, reflow epochs. Process counters: deltas dropped, snapshots pushed, snapshots from resize, subscribes, snapshots from subscribe, connections, queue peak, frames sent.
- Counting rules: wire bytes are added only after the writer wrote the whole binary message (snapshot or delta, by kind); every drained chunk adds its length and one chunk; every subscribe adds one reflow epoch, and a resize adds one only when it goes on to publish a snapshot; every subscribe frame adds one to snapshots-from-subscribe, even when it then fails; an abort for "mirror_loss: ws_send_queue_overflow" adds one dropped delta to both levels; frames sent and the queue peak move only when a mirror delta is enqueued.
- Teardown logs one Info line "ws: sendq health" with \`conn\`, the per-connection fields \`conn.deltas_dropped\`, \`conn.snapshots_pushed\`, \`conn.snapshots_from_resize\`, \`conn.snapshots_from_subscribe\`, \`conn.frames_sent\`, \`conn.delta_wire_bytes\`, \`conn.snapshot_wire_bytes\`, \`conn.reflow_discarded_bytes\`, \`conn.reflow_discarded_chunks\`, \`conn.reflow_epochs\`, the process fields \`total.deltas_dropped\`, \`total.snapshots_pushed\`, \`total.snapshots_from_resize\`, \`total.subscribes\`, \`total.snapshots_from_subscribe\`, \`total.connections\`, \`total.queue_peak\`, \`total.frames_sent\`, and \`close_reason\`. A connection served through the WebSocket endpoint always meets the logging condition, because the process connection total is already at least 1.
- Each hand-over logs exactly one Info line \`perf_reflow\` with \`conn\`, \`ref\`, \`epoch\`, \`resize\`, \`cols\`, \`rows\`, \`actual_cols\`, \`actual_rows\`, \`captures\`, \`completed_frame\`, \`wrapped_rejected\`, \`deadline_reached\`, \`elapsed_ms\`, \`fallback_reason\`, \`failure_stage\`, \`snapshot_recovery\`, \`success\`.

**Boundary Rules**
- Two connections never share or mix per-connection counters; the process totals are reported beside them, never in their place.
- Neither line contains screen content, tokens or credentials.

**Expected Output / Refusal**
- Connection 1 records 3 drops, 2 snapshots, 1 resize snapshot, 1 subscribe, 5 frames; connection 2 records 1 drop, 1 snapshot, 1 subscribe, 2 frames: each reports exactly its own numbers, and connection 2's resize count stays 0.
- Same geometry, no resize: \`captures=1\`, \`wrapped_rejected=0\`, \`completed_frame=0\`, \`deadline_reached=false\`. A completed synchronized frame with a resize: \`captures=1\`, \`completed_frame=1\`, \`deadline_reached=false\`. A resize with no completion: \`captures=1\`, \`deadline_reached=true\`. A completion whose capture has soft-wrapped rows: \`captures=2\`, \`wrapped_rejected=1\`, \`completed_frame=0\`, \`deadline_reached=true\`. Every case logs \`actual_cols=80\`, \`actual_rows=24\`, \`success=true\`, exactly one \`perf_reflow\` line, and never the pane text.
- A resize-triggered redraw burst over 2 MiB: reflow-discarded bytes grow by at least 2 MiB and reflow epochs by exactly 1. Ordinary typed output: reflow-discarded bytes unchanged, delta wire bytes grow.

**Primary witness**: TestConnMetricsIsolation, TestReflowDecisionLogDistinguishesFallbackCauses, TestReflowBarrier, TestInitialSubscribeReflowBarrier and TestReflowBarrierDoesNotDropNormalDelta, GREEN in both ledger runs. The teardown line itself (its presence and field names) has no direct witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一条连接上的事件：一帧镜像增量入队、一帧快照入队、一帧二进制被成功写出、重排周期内排空一个管道块、开启一个周期、一个订阅帧、一次 resize 快照、一次因队列溢出的中止，以及连接的拆除。
- 每次重排交接（首次订阅或真实 resize），无论成败。

**状态与分支**
- 连接级计数：丢弃的增量、推送的快照、来自 resize 的快照、来自订阅的快照、发送帧数、增量线上字节、快照线上字节、重排丢弃字节、重排丢弃块数、重排周期数。进程级计数：丢弃的增量、推送的快照、来自 resize 的快照、订阅次数、来自订阅的快照、连接数、队列峰值、发送帧数。
- 计数规则：只有写端把整条二进制消息写出后才累加线上字节（按 kind 区分快照或增量）；每排空一个块累加其长度并计一块；每次订阅加一个重排周期，resize 只有在继续发布快照时才加一；每个订阅帧都给「来自订阅的快照」加一，即便它随后失败；以 "mirror_loss: ws_send_queue_overflow" 中止时两级各加一次丢弃的增量；发送帧数与队列峰值只在镜像增量入队时变化。
- 拆除时记一行 Info 日志 "ws: sendq health"，含 \`conn\`、连接级字段 \`conn.deltas_dropped\`、\`conn.snapshots_pushed\`、\`conn.snapshots_from_resize\`、\`conn.snapshots_from_subscribe\`、\`conn.frames_sent\`、\`conn.delta_wire_bytes\`、\`conn.snapshot_wire_bytes\`、\`conn.reflow_discarded_bytes\`、\`conn.reflow_discarded_chunks\`、\`conn.reflow_epochs\`，进程级字段 \`total.deltas_dropped\`、\`total.snapshots_pushed\`、\`total.snapshots_from_resize\`、\`total.subscribes\`、\`total.snapshots_from_subscribe\`、\`total.connections\`、\`total.queue_peak\`、\`total.frames_sent\`，以及 \`close_reason\`。经 WebSocket 端点接入的连接总会满足记录条件，因为此时进程连接总数至少为 1。
- 每次交接恰好记一行 Info 日志 \`perf_reflow\`，含 \`conn\`、\`ref\`、\`epoch\`、\`resize\`、\`cols\`、\`rows\`、\`actual_cols\`、\`actual_rows\`、\`captures\`、\`completed_frame\`、\`wrapped_rejected\`、\`deadline_reached\`、\`elapsed_ms\`、\`fallback_reason\`、\`failure_stage\`、\`snapshot_recovery\`、\`success\`。

**边界约束**
- 两条连接的连接级计数从不共享或混合；进程累计与之并列报告，绝不顶替。
- 两种日志行都不含屏幕内容、令牌或凭据。

**预期输出与拒收条件**
- 连接 1 记 3 次丢弃、2 帧快照、1 次 resize 快照、1 次订阅、5 帧；连接 2 记 1 次丢弃、1 帧快照、1 次订阅、2 帧：各自恰好报告自己的数，连接 2 的 resize 计数保持为 0。
- 同尺寸、无 resize：\`captures=1\`、\`wrapped_rejected=0\`、\`completed_frame=0\`、\`deadline_reached=false\`。有 resize 且看到完整同步帧：\`captures=1\`、\`completed_frame=1\`、\`deadline_reached=false\`。有 resize 但没有完成帧：\`captures=1\`、\`deadline_reached=true\`。完成帧的截图带软换行：\`captures=2\`、\`wrapped_rejected=1\`、\`completed_frame=0\`、\`deadline_reached=true\`。每种情形都记 \`actual_cols=80\`、\`actual_rows=24\`、\`success=true\`，恰好一行 \`perf_reflow\`，且从不含面板文字。
- resize 引发的超过 2 MiB 的重画突发：重排丢弃字节至少增加 2 MiB，重排周期恰好加 1。普通打字输出：重排丢弃字节不变，增量线上字节增加。

**主见证**：TestConnMetricsIsolation、TestReflowDecisionLogDistinguishesFallbackCauses、TestReflowBarrier、TestInitialSubscribeReflowBarrier 与 TestReflowBarrierDoesNotDropNormalDelta，两次账本运行均为绿。拆除日志行本身（是否出现、字段名）没有直接见证。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
