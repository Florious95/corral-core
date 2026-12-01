import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-opening-a-session-shows-the-phone-sized-screen-then-live-output';
import t0 from '@repo/server/internal/api/api_tmux_test.go';
import t1 from '@repo/server/internal/api/scan_reader_boundary_test.go';
import t2 from '@repo/server/internal/api/ws_perf_subscribe_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A subscribe frame is answered with one cursor-anchored snapshot of the pane, after which the pane\'s new output arrives as delta frames; an unknown ref is refused',
    zh: '订阅帧先得到一帧带游标重锚的面板快照，之后面板的新输出以增量帧到达；未知 ref 被拒绝',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated connection sends \`subscribe\` with \`ref\`, \`rows\` and \`cols\` (both ≥ 1), optionally \`client_type\` (\`mobile\` or \`desktop\`) and \`retain_pane_size\`.
- The ref resolves when the current catalog lists it, or when it is a direct ref: an absolute socket path, the byte 0x1F, and a pane id \`%N\` (N an unsigned integer) whose socket path exists as a Unix socket. A direct ref is accepted while the catalog is still cold or a scan is held.

**State / Branches**
- Ref resolves: the pane's pipe is attached, the pane is resized when its size differs from cols × rows (the reflow contracts decide when the capture happens), one snapshot is queued, then deltas are forwarded.
- Ref neither listed nor a valid direct ref: one \`error\` frame, code \`session_not_found\`, reason "unknown session ref"; no binary frame, nothing attached.
- Pipe attach fails: \`error\` code \`internal\`, reason "cannot attach mirror".
- Snapshot cannot be established: \`error\` code \`internal\`, reason "cannot establish fresh mirror snapshot" (or the geometry-mismatch reason of the reflow contract); no live subscription remains.
- The ref is already subscribed on this connection: the old subscription is torn down first, and the new one sends its own snapshot.
- A malformed frame (empty ref, rows or cols 0, an unknown client_type) is refused by the codec with \`invalid_field\` before any of this runs.

**Boundary Rules**
- Snapshot bytes, in order: the mouse-tracking prefix; the \`capture-pane -e\` capture of the visible screen with its trailing LF bytes removed; \`ESC[<cursor_y+1>;<cursor_x+1>H\` for the pane's real cursor. The prefix is \`ESC[?1000h\` when standard, button or all-motion tracking is on, then \`ESC[?1002h\` when button or all-motion tracking is on, then \`ESC[?1006h\` when SGR encoding is on, and empty when \`#{mouse_any_flag}\` is 0. How tmux is read in one command group is the bridge's first-frame contract.
- The snapshot is the first binary frame for the ref on this connection; every delta (kind 2) for the ref follows it.
- Every subscribe frame, on every return path including an unknown ref, logs one Info line \`perf_subscribe\` with \`recv_ms\`, \`start_ms\`, \`done_ms\`, \`queue_ms\` = \`start_ms\` − \`recv_ms\` (process-monotonic milliseconds) and \`ref\`; nothing is formatted when Info is disabled; a \`list\` frame never logs it.

**Expected Output / Refusal**
- A \`cat\` pane at 80x24 subscribed at 80x24: the first binary frame has kind 1, the subscribed ref and non-empty data ending with the cursor escape; text typed afterwards appears in kind 2 frames.
- A pane that has written \`ESC[?1002h ESC[?1006h\`: the snapshot starts with \`ESC[?1000h ESC[?1002h ESC[?1006h\`.
- \`subscribe\` for "no-such-session-ref": exactly one \`error\` frame with code \`session_not_found\`.
- While the first catalog scan is held at its discovery step, a direct ref still receives the same full snapshot (marker, colour and cursor suffix \`ESC[7;10H\` in the witness).
- Timestamps recv 10, start 70, done 90 give \`queue_ms=60\`; an Error-level logger prints no \`perf_subscribe\` line.

**Primary witness**: TestSubscribeSnapshotThenDelta, TestSubscribeSnapshotPrefixesActiveMouseMode and TestSubscribeUnknownRef (real tmux, real WebSocket); TestColdSubscribeBypassesBlockedInitialCatalog for the direct-ref branch; TestLogPerfSubscribeQueueIsStartMinusRecv, TestLogPerfSubscribeDisabledSkipsLine, TestPerfSubscribeUnknownRefLogsOperands and TestPerfSubscribeNotEmittedForList for the timing line. All GREEN in both ledger runs. The attach-failure branch and the repeated-subscribe-without-unsubscribe branch have no witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接发送 \`subscribe\`，带 \`ref\`、\`rows\`、\`cols\`（均 ≥ 1），可选 \`client_type\`（\`mobile\` 或 \`desktop\`）与 \`retain_pane_size\`。
- ref 能解析的条件：当前目录列出了它；或者它是直接 ref——绝对 socket 路径、字节 0x1F、形如 \`%N\` 的面板标识（N 为无符号整数），且该 socket 路径确实是一个 Unix socket。目录尚未建立或扫描被卡住时，直接 ref 同样被接受。

**状态与分支**
- ref 能解析：挂上面板管道；面板尺寸与 cols × rows 不同时改尺寸（何时截图由重排契约决定）；排入一帧快照，然后转发增量。
- ref 既不在目录中也不是合法的直接 ref：一帧 \`error\`，code \`session_not_found\`，reason "unknown session ref"；没有二进制帧，什么也不挂。
- 挂管道失败：\`error\`，code \`internal\`，reason "cannot attach mirror"。
- 无法建立快照：\`error\`，code \`internal\`，reason "cannot establish fresh mirror snapshot"（或重排契约中的网格不符原因）；不留下任何活订阅。
- 本连接已订阅该 ref：先拆除旧订阅，新订阅发送自己的快照。
- 格式错误的帧（空 ref、rows 或 cols 为 0、未知 client_type）在这些步骤之前就被编解码器以 \`invalid_field\` 拒绝。

**边界约束**
- 快照字节依次为：鼠标跟踪前缀；可见屏幕的 \`capture-pane -e\` 截图去掉结尾的 LF；面板真实游标的 \`ESC[<cursor_y+1>;<cursor_x+1>H\`。前缀规则：标准、按键或全移动跟踪任一开启时先放 \`ESC[?1000h\`；按键或全移动跟踪开启时再放 \`ESC[?1002h\`；SGR 编码开启时再放 \`ESC[?1006h\`；\`#{mouse_any_flag}\` 为 0 时前缀为空。tmux 如何在一组命令中读出这些，是桥接层首帧契约的内容。
- 快照是本连接上该 ref 的第一帧二进制；该 ref 的每一帧增量（kind 2）都在它之后。
- 每个订阅帧（包括未知 ref 在内的每条返回路径）记一行 Info 日志 \`perf_subscribe\`，含 \`recv_ms\`、\`start_ms\`、\`done_ms\`、\`queue_ms\` = \`start_ms\` − \`recv_ms\`（进程单调毫秒）与 \`ref\`；Info 关闭时不做任何格式化；\`list\` 帧从不记这一行。

**预期输出与拒收条件**
- 80x24 的 \`cat\` 面板以 80x24 订阅：第一帧二进制 kind 为 1、ref 为所订阅的 ref、数据非空且以游标定位序列结尾；之后打的字出现在 kind 2 帧中。
- 面板曾输出 \`ESC[?1002h ESC[?1006h\`：快照以 \`ESC[?1000h ESC[?1002h ESC[?1006h\` 开头。
- 对 "no-such-session-ref" 发 \`subscribe\`：恰好一帧 code 为 \`session_not_found\` 的 \`error\`。
- 第一次目录扫描卡在发现步骤时，直接 ref 仍收到完整快照（见证中含标记、颜色与游标后缀 \`ESC[7;10H\`）。
- 时间戳 10、70、90 得到 \`queue_ms=60\`；Error 级别的日志器不输出 \`perf_subscribe\`。

**主见证**：TestSubscribeSnapshotThenDelta、TestSubscribeSnapshotPrefixesActiveMouseMode 与 TestSubscribeUnknownRef（真实 tmux、真实 WebSocket）；直接 ref 分支由 TestColdSubscribeBypassesBlockedInitialCatalog 见证；时间日志由 TestLogPerfSubscribeQueueIsStartMinusRecv、TestLogPerfSubscribeDisabledSkipsLine、TestPerfSubscribeUnknownRefLogsOperands 与 TestPerfSubscribeNotEmittedForList 见证。两次账本运行均为绿。挂管道失败分支、以及不先退订直接重复订阅的分支没有见证。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
