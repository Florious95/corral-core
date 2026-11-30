import parent from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import scenario from '@native/backend/e2e/e2e-terminal-resizing-the-phone-redraws-the-cli-and-leaving-restores-the-pane';
import t0 from '@repo/server/internal/api/api_tmux_test.go';
import t1 from '@repo/server/internal/api/resize_readback_health_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-resize-reshapes-the-pane-and-pushes-one-fresh-snapshot-only-when-the-size-changes.md',
  title: {
    en: 'A resize on a subscribed session sets the pane to the phone grid and pushes one fresh snapshot only when the pane size really changes; other resizes are ignored or refused',
    zh: '对已订阅会话的尺寸请求把面板设为手机网格，只有面板尺寸真正变化时才补发一帧新快照；其余请求被忽略或拒绝',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated connection sends \`resize\` with \`ref\`, \`rows\` ≥ 1 and \`cols\` ≥ 1.
- The pane size is read as \`#{pane_width}x#{pane_height}\` before anything changes; applying a size sets the window option \`window-size latest\` and, when the readback still differs, runs \`resize-window -x <cols> -y <rows>\`, then reads the size back.

**State / Branches**
- Ref not in the catalog (direct refs are not accepted here): \`error\` code \`session_not_found\`, reason "unknown session ref".
- Ref listed but not subscribed on this connection, or its subscription is being retired: ignored; no reply, pane untouched.
- Current size already equals cols × rows: no tmux resize, not one live byte drained, no snapshot; the connection keeps working.
- Size before cannot be read: treated as different; the resize proceeds and a snapshot follows.
- Another epoch is still converging on this subscription: the request is ignored.
- Resize applied and the readback equals the size before it with nothing drained: no snapshot. Otherwise: a fresh snapshot (kind 1) with the current screen and the cursor escape, published by the reflow contracts and counted as a resize snapshot.
- Resize command fails: the subscription is retired first, then \`error\` code \`session_not_found\` reason "pane unavailable" when the pane is gone, else code \`internal\` reason "resize failed".
- The fresh snapshot cannot be published: the connection is terminated with close reason "mirror_loss: cannot establish fresh resize snapshot".

**Boundary Rules**
- There is no resize acknowledgement frame; the snapshot is the receipt.
- The pane follows whoever resized last; two subscribers resizing in turn each get their own snapshot.
- A no-op resize must leave the delta stream undisturbed: the next input is acknowledged ok and echoed, and no delayed snapshot arrives.

**Expected Output / Refusal**
- Pane 80x24 subscribed at 80x24, resize rows 30 cols 120: the pane reports 120x30.
- After typing "RESIDUAL_MARK_9", resize rows 30 cols 120: a snapshot for the ref that contains the marker and ends with the cursor escape.
- Resize 80x24 → rows 12 cols 50: a snapshot arrives.
- Resize to the current 80x24: no snapshot within 800 ms; input req_id 1701 "PERF17_HEALTH" is then acknowledged ok and echoed.
- Resize rows 30 cols 120 for a listed but unsubscribed ref: pane size unchanged after 300 ms, no reply.
- Resize for "no-such-session-ref": \`error\` code \`session_not_found\`.

**Primary witness**: TestResizeChangesPane, TestResizeRepushesSnapshot, TestRealResizeStillRepushesSnapshot, TestSameSizeResizeDoesNotRepushSnapshot, TestSameSizeResizeKeepsConnectionHealthy, TestResizeUnsubscribedKnownRefIsNoOp and TestResizeUnknownRefReturnsError (real tmux, real WebSocket), GREEN in both ledger runs. TestResizeBeforeReadFailureStillRepushesSnapshot, TestResizeInternalFailureReturnsSessionNotFound and TestResizeUsesActualReadback are SKIPPED-BY-DEFAULT: they need a hosted tmux wrapper (\`PERF17_CONTROL_MODE\`, \`PERF17_FAILURE_STATE\`, \`PERF17_READBACK_SEQUENCE\`, \`PERF17_READBACK_STATE\`) that is not in the repository, and no gated run exists. The before-read-failure, resize-failure, readback-equality and publish-failure branches therefore have no admitted witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接发送 \`resize\`，带 \`ref\`、\`rows\` ≥ 1、\`cols\` ≥ 1。
- 在任何改动之前先以 \`#{pane_width}x#{pane_height}\` 读面板尺寸；应用尺寸时把窗口选项设为 \`window-size latest\`，读回仍不同则执行 \`resize-window -x <cols> -y <rows>\`，然后再读回尺寸。

**状态与分支**
- ref 不在目录中（这里不接受直接 ref）：\`error\`，code \`session_not_found\`，reason "unknown session ref"。
- ref 在目录中但本连接未订阅，或其订阅正在撤销：忽略；不回帧，面板不动。
- 当前尺寸已等于 cols × rows：不调用 tmux 改尺寸，一个实时字节都不排空，不发快照；连接照常工作。
- 读不出改动前的尺寸：视为不同，继续改尺寸并补发快照。
- 本订阅上另一个周期仍在收敛：忽略这次请求。
- 已改尺寸、读回等于改动前尺寸且没有排空：不发快照。否则：补发一帧新快照（kind 1），含当前屏幕与游标定位序列，由重排契约发布，并计为一次 resize 快照。
- 改尺寸命令失败：先撤销订阅，再回 \`error\`——面板已不存在时 code \`session_not_found\`、reason "pane unavailable"，否则 code \`internal\`、reason "resize failed"。
- 新快照无法发布：连接被终止，关闭原因 "mirror_loss: cannot establish fresh resize snapshot"。

**边界约束**
- 没有 resize 回执帧；快照就是回执。
- 面板跟随最后一次改尺寸的人；两个订阅者轮流改尺寸，各自收到自己的快照。
- 无变化的 resize 不得扰动增量流：下一次输入得到 ok 回执并回显，也不会迟到一帧快照。

**预期输出与拒收条件**
- 80x24 面板以 80x24 订阅后 resize rows 30 cols 120：面板报告 120x30。
- 打出 "RESIDUAL_MARK_9" 后 resize rows 30 cols 120：收到该 ref 的快照，含该标记并以游标定位序列结尾。
- 80x24 → resize rows 12 cols 50：收到快照。
- resize 到当前的 80x24：800 ms 内没有快照；随后 req_id 1701 的输入 "PERF17_HEALTH" 得到 ok 回执并回显。
- 对在目录中但未订阅的 ref 发 rows 30 cols 120 的 resize：300 ms 后面板尺寸不变，不回帧。
- 对 "no-such-session-ref" 发 resize：\`error\`，code \`session_not_found\`。

**主见证**：TestResizeChangesPane、TestResizeRepushesSnapshot、TestRealResizeStillRepushesSnapshot、TestSameSizeResizeDoesNotRepushSnapshot、TestSameSizeResizeKeepsConnectionHealthy、TestResizeUnsubscribedKnownRefIsNoOp 与 TestResizeUnknownRefReturnsError（真实 tmux、真实 WebSocket），两次账本运行均为绿。TestResizeBeforeReadFailureStillRepushesSnapshot、TestResizeInternalFailureReturnsSessionNotFound 与 TestResizeUsesActualReadback 默认跳过：它们需要一个托管的 tmux 包装器（\`PERF17_CONTROL_MODE\`、\`PERF17_FAILURE_STATE\`、\`PERF17_READBACK_SEQUENCE\`、\`PERF17_READBACK_STATE\`），而它不在仓库中，也没有门控运行。因此「读前尺寸失败」「改尺寸失败」「读回相等」「发布失败」这几条分支没有被接纳的见证。`,
  },
  scripts: [t0, t1],
} satisfies L2;
