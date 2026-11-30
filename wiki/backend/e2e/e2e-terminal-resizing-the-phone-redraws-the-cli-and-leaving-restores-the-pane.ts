import redraw from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { snapshotFromCapture, validateCapturedGeometry } from '@repo/server/internal/api/ws_handler.go';
import { teardownSubscription } from '@repo/server/internal/api/ws_conn.go';
import { newReflowGate } from '@repo/server/internal/api/reflow_gate.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Resizing on the phone makes the CLI redraw at the new size with one fresh snapshot, and when the last viewer leaves the pane gets its original size back',
    zh: '在手机上改尺寸会让 CLI 按新尺寸重画并补发一帧新快照；最后一个观看者离开时面板恢复原始尺寸',
  },
  text: {
    en: `Validates ${redraw}.

**Executor**: white-box journeys with a real isolated tmux pane (80x24 at start), the real API server and one or two real WebSocket clients: TestMultipleSubscribersAlternateResizeRestoresOriginalPaneSize (two clients resize in turn, both exit orders), TestResizeRepushesSnapshot, TestSameSizeResizeDoesNotRepushSnapshot, TestSameSizeResizeKeepsConnectionHealthy, TestSecondSubscriberDoesNotRebase and TestAbnormalTeardownRestoresPaneGeometry, all GREEN in both ledger runs. The black-box subtest resize_dims of TestLayer1 is RED: the harness module does not compile.

**What a pass requires**: every real resize sets the pane to exactly the requested columns and rows and is followed by a snapshot for the ref that contains the live marker and ends with the cursor escape; a same-size resize sends no snapshot within 800 ms and the next input is still acknowledged ok with its echo; after the last subscriber leaves, by unsubscribe or by an abrupt close and in either order, the pane is back at 80x24.

**What this track cannot prove**: the interplay with a desktop tmux client attached at the same time (the window option \`window-size latest\` against a real attached client), phone rotation or keyboard events, presence frames (no driver asserts them), and the readback-only branches (the three hosted PERF17 cases are skipped by default and were not run).

**Code this scenario drives that no import can name** (methods): the connection's resize, subscribe and unsubscribe handlers, the reflow publisher, the pane-level geometry acquire and release, and the bridge pane's size, resize and capture.`,
    zh: `验证 ${redraw}。

**执行者**：白盒旅程，使用一个真实的隔离 tmux 面板（初始 80x24）、真实 API 服务器与一到两个真实 WebSocket 客户端：TestMultipleSubscribersAlternateResizeRestoresOriginalPaneSize（两个客户端轮流改尺寸，两种退出顺序）、TestResizeRepushesSnapshot、TestSameSizeResizeDoesNotRepushSnapshot、TestSameSizeResizeKeepsConnectionHealthy、TestSecondSubscriberDoesNotRebase 与 TestAbnormalTeardownRestoresPaneGeometry，两次账本运行均为绿。TestLayer1 的黑盒子用例 resize_dims 为红：夹具模块无法编译。

**通过条件**：每次真实的尺寸变化都把面板恰好设为请求的列行数，随后补发一帧该 ref 的快照，其中含实时标记并以游标定位序列结尾；同尺寸请求在 800 ms 内不补发快照，下一次输入仍得到 ok 回执和回显；最后一个订阅者以退订或异常断开（任一顺序）离开后，面板回到 80x24。

**本轨道无法证明的内容**：同时连着一个桌面 tmux 客户端时的相互作用（窗口选项 \`window-size latest\` 与真实已连接客户端的较量）、手机旋转或键盘事件、在场帧（没有驱动断言它），以及只与读回值相关的分支（三个托管 PERF17 用例默认跳过，未运行）。

**本场景驱动、但无法用导入表达的代码**（方法）：连接的 resize、订阅与退订处理器，重排发布器，面板级尺寸记账的获取与释放，以及桥接面板的读尺寸、改尺寸与截图。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux pane at 80x24 running cat; client A subscribes at 108x96: the pane reports 108x96 and the snapshot ends with the cursor escape.',
      zh: '启动运行 cat 的 80x24 隔离 tmux 面板；客户端 A 以 108x96 订阅：面板报告 108x96，快照以游标定位序列结尾。',
    },
    {
      en: 'A types a marker, then sends resize 100x40: the pane reports 100x40 and A receives a snapshot containing the marker.',
      zh: 'A 打出一个标记，再发送 100x40 的 resize：面板报告 100x40，A 收到含该标记的快照。',
    },
    {
      en: 'Client B subscribes at 70x30, then resizes to 60x20; A resizes to 90x35: after each step the pane reports the newest size and the resizing client receives a snapshot with the marker.',
      zh: '客户端 B 以 70x30 订阅，再改为 60x20；A 改为 90x35：每一步之后面板都报告最新尺寸，发起改尺寸的客户端收到含标记的快照。',
    },
    {
      en: 'Send a resize equal to the current size: no snapshot arrives within 800 ms, and a following input is acknowledged ok with its echo in the mirror.',
      zh: '发送与当前尺寸相同的 resize：800 ms 内没有快照，随后的一次输入得到 ok 回执且回显出现在镜像中。',
    },
    {
      en: 'Close A abruptly and unsubscribe B (and in a second run the reverse order); expect the pane back at 80x24.',
      zh: '异常关闭 A 并让 B 退订（第二轮反过来）；预期面板回到 80x24。',
    },
  ],
  script: play0,
  drives: [NewServer, snapshotFromCapture, validateCapturedGeometry, teardownSubscription, newReflowGate, NewPane],
  sources: [
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [15, 16] },
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [20, 21] },
  ],
} satisfies Scenario;
