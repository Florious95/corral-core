import slow from '@native/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror';
import play0 from '@repo/e2e/harness/c1_sendq_probe_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { subscribe } from '@repo/server/internal/bridge/stream.go';
import { EncodeBinary } from '@repo/server/internal/protocol/binary.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A phone on a slow or stalled link never sees a mirror with holes: streaming output flows, and a link that cannot keep up is cut so a reconnect replays the screen',
    zh: '慢速或卡住链路上的手机绝不会看到有缺口的镜像：流式输出照常流动，跟不上的链路被切断，重连即重放屏幕',
  },
  text: {
    en: `Tentative: its black-box driver does not build at f41ed2682, and even once built it would wait for a log field the daemon no longer writes. Validates ${slow}.

**Executor**: the black-box send-queue probe against the daemon binary built from the pinned commit, with discovery narrowed to the probe's own tmux socket directory: TestC1SustainedStreamingDoesNotFill (a healthy reader, about 80 lines over 4 s), TestC1BlockedPeerBurstDoesNotFill (a client with a 2048-byte read window that stops reading during a 2000-line paced burst) and TestC1BurstThroughSlowLink (skipped unconditionally in its own body). All RED in the ledger (module build failure). The probe reads the teardown line \`ws: sendq health\` for a field \`conn.deltas_buffered\`; the daemon writes \`conn.deltas_dropped\`, so the probe's parser can never match.

**Partial white-box evidence (GREEN in both runs)**: TestReadyRelayOverflowWhileControlSendBlocked (real tmux, real bridge and a real WebSocket pair: with the writer held, pane output overflows the 512-chunk bridge backlog and the connection ends with the bridge cause and an empty queue) and TestWSQueueOverflowAbortsOnceAndDiscardsQueue (a real WebSocket transport ends once and no stale frame is flushed). Neither performs the reconnect.

**What a pass requires**: under sustained output a healthy reader gets every chunk with \`conn.frames_sent\` ≥ 40, no dropped delta and \`total.queue_peak\` ≤ 50; when a reader cannot keep up, the daemon ends the connection rather than sending deltas past a gap, and nothing queued before the cut is written; a reconnect and subscribe then replays the screen.

**What this track cannot prove**: a real cellular or tailnet link (loopback window auto-tuning absorbs bursts, which is the probe's own recorded finding), phone-side rendering of the recovery, and the reconnect step after a cut (no driver performs it).

**Code this scenario drives that no import can name** (methods): the connection's mirror sends with and without backpressure, abort, writer loop and flush, and the subscription relay.`,
    zh: `待定：黑盒驱动在 f41ed2682 上无法编译，即使能编译，它等待的日志字段守护进程也已不再输出。验证 ${slow}。

**执行者**：黑盒发送队列探针，对象是由固定提交构建的守护进程二进制，发现范围收窄到探针自己的 tmux socket 目录：TestC1SustainedStreamingDoesNotFill（健康读者，约 4 秒 80 行）、TestC1BlockedPeerBurstDoesNotFill（读窗口 2048 字节、在 2000 行有节奏突发期间停止读取的客户端）与 TestC1BurstThroughSlowLink（在自身代码里无条件跳过）。账本中全部为红（模块编译失败）。探针从拆除日志行 \`ws: sendq health\` 读取字段 \`conn.deltas_buffered\`；守护进程写的是 \`conn.deltas_dropped\`，探针的解析永远匹配不上。

**部分白盒证据（两次运行均为绿）**：TestReadyRelayOverflowWhileControlSendBlocked（真实 tmux、真实桥接和一对真实 WebSocket：写端被扣住时，面板输出撑爆 512 块的桥接积压，连接以桥接原因结束且队列为空）与 TestWSQueueOverflowAbortsOnceAndDiscardsQueue（真实 WebSocket 传输只结束一次，旧帧一个也不冲刷）。两者都不做重连。

**通过条件**：持续输出时健康读者收到每一块，\`conn.frames_sent\` ≥ 40，没有被丢的增量，\`total.queue_peak\` ≤ 50；读者跟不上时，守护进程结束连接，而不是越过缺口继续发增量，切断前排队的东西一个也不写出；随后重连并订阅即重放屏幕。

**本轨道无法证明的内容**：真实的蜂窝或 tailnet 链路（回环的窗口自动调节会吸收突发，这正是探针自己记录的结论）、手机端如何呈现恢复，以及切断之后的重连步骤（没有驱动执行它）。

**本场景驱动、但无法用导入表达的代码**（方法）：连接带背压与不带背压的镜像发送、中止、写循环与冲刷，以及订阅中继。`,
  },
  steps: [
    {
      en: 'Start the daemon with discovery narrowed to the probe\'s own tmux socket directory, subscribe with a healthy reader, stream about 80 lines over 4 s, then close; the teardown health line shows at least 40 frames, no drop and a queue peak of at most 50.',
      zh: '以收窄到探针自有 tmux socket 目录的发现范围启动守护进程，用健康读者订阅，约 4 秒输出 80 行后关闭；拆除健康行显示至少 40 帧、无丢弃、队列峰值不超过 50。',
    },
    {
      en: 'Connect with a 2048-byte read window, subscribe, stop reading and fire a 2000-line paced burst, then close; the queue peak stays well below the queue capacity.',
      zh: '以 2048 字节读窗口连接并订阅，停止读取并发起 2000 行有节奏突发，然后关闭；队列峰值远低于队列容量。',
    },
    {
      en: 'With the connection writer held and the pane producing more chunks than the 512-chunk bridge backlog, expect the connection to end with a close reason starting "mirror_loss:" and no queued frame to be written.',
      zh: '扣住连接写端，让面板产出的块数超过 512 块的桥接积压，预期连接以 "mirror_loss:" 开头的关闭原因结束，且排队的帧一个也不写出。',
    },
    {
      en: 'Reconnect, authenticate and subscribe again; expect a fresh snapshot of the current screen.',
      zh: '重新连接、认证并再次订阅；预期收到当前屏幕的新快照。',
    },
  ],
  script: play0,
  drives: [run, NewServer, subscribe, EncodeBinary],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [14, 15] },
  ],
} satisfies Scenario;
