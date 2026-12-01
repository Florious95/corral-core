import parent from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import scenario from '@native/backend/e2e/e2e-terminal-opening-a-session-shows-the-phone-sized-screen-then-live-output';
import t0 from '@repo/server/internal/api/subscribe_fast_path_test.go';
import t1 from '@repo/server/internal/api/reflow_regression_test.go';
import t2 from '@repo/server/internal/api/subscribe_geometry_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-first-snapshot-waits-for-the-cli-to-finish-redrawing-at-the-new-size.md',
  title: {
    en: 'After a size change the snapshot is captured only once the CLI has finished a complete redraw at the new size, or at an 800 ms cap, and only if tmux reports the requested grid',
    zh: '尺寸变化后，只有当 CLI 按新尺寸完整重画完毕、或到达 800 ms 上限时才截取快照，并且只在 tmux 报告的网格等于请求时才发布',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A reflow epoch opens on every \`subscribe\` (the resize step runs only when the requested cols × rows differ from \`#{pane_width}\` × \`#{pane_height}\`, or the size cannot be read) and on every \`resize\` that changes the pane (see the resize contract).
- Observed during the epoch: the raw pipe bytes, scanned for the exact sequences \`ESC[?2026h\` (frame open) and \`ESC[?2026l\` (frame close); each capture's \`pane_width\`, \`pane_height\`, and whether any row is soft-wrapped (a \`capture-pane -J\` join yields fewer rows than the pane has).

**State / Branches**
- No resize was needed: capture at once, without waiting for a redraw; the only wait is while a synchronized frame is still open, up to the cap.
- Resize issued: observation starts afresh just before the resize command. Early capture is allowed only after a complete frame, an open followed by a close, both seen in this epoch. A close with no open seen in this epoch is not a completion. A sequence split across pipe chunks at any byte is still recognised.
- No complete frame: capture at the 800 ms hard cap; silence alone never counts as completion.
- A frame still open when the cap is reached: the capture is refused as unstable and handed to the contention path of the cut contract.
- A complete frame whose capture shows soft-wrapped rows, before the cap: rejected as an old-width render, then wait for a newer frame or the cap. A newer completion that arrived during that capture is kept.
- Captured grid differs from the requested cols × rows: on a subscribe, \`error\` code \`internal\` with reason "mirror geometry mismatch: requested=<C>x<R> actual=<c>x<r>", no binary frame and no subscription; on a resize, the connection is terminated with close reason "mirror_loss: cannot establish fresh resize snapshot".

**Boundary Rules**
- The 800 ms cap counts from the start of the hand-off; captures per attempt are bounded by the cut contract (3).
- The grid check applies whenever the requested cols and rows are both > 0.
- This contract decides when to capture; what is kept or discarded around the capture is the cut contract.

**Expected Output / Refusal**
- Redraw in two stages at 250 ms and 600 ms after SIGWINCH: the first snapshot holds only the second stage, the pane reports 46x42, and the snapshot equals \`capture-pane -e\` plus the cursor escape.
- A source that writes \`ESC[?2026h\` … \`ESC[?2026l\` with its new size: the first snapshot shows "PI_FRAME_46_42" within 400 ms.
- Sequences split as "\\x1b[?20" + "26h…" and "…\\x1b[?202" + "6l": the first snapshot carries "SPLIT_FRAME_FINAL" within 400 ms.
- An old-width synchronized frame, then the 46-column frame 220 ms later: the first snapshot is "NEW_SOURCE_WIDTH_46", within 600 ms.
- A legitimately soft-wrapped synchronized frame: published through the bounded fallback and equal to \`capture-pane -e\`.
- An unpaired close, then a redraw 300 ms later: the first snapshot shows "REAL_LATE_FINAL".
- A same-size subscribe on a \`cat\` pane: the snapshot arrives in under 400 ms.
- Another owner resizes the window to 90x25 during the redraw: one \`error\` frame and no binary frame within 3 s.

**Primary witness**: TestInitialReflowTwoStageFirstFrame, TestAstraInitialSubscribeDelayedRedraw, TestInitialSubscribeSmallSynchronizedReflowAvoidsBudget, TestInitialSubscribeSplitSynchronizedFrameWaitsForEnd, TestInitialSubscribeOldWidthSyncFrameWaitsForCorrectGrid, TestInitialSubscribeWrappedSynchronizedOutputKeepsBoundedFallback, TestInitialSubscribeUnpairedSyncEndIsNotCompletion, TestInitialSubscribeSameGeometryAvoidsReflowBudget and TestInitialSubscribeRefusesDifferentCapturedGrid (real tmux, real WebSocket), plus the gate-level TestReflowSynchronizedOutputEverySplit, TestReflowRejectKeepsNewerCompletion and TestReflowSynchronizedOutputRequiresCurrentCompleteFrame. All GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 每次 \`subscribe\` 都开启一个重排周期（只有当请求的 cols × rows 与 \`#{pane_width}\` × \`#{pane_height}\` 不同、或尺寸读不出来时才执行改尺寸）；每次真正改变面板尺寸的 \`resize\` 也开启一个（见尺寸请求契约）。
- 周期内观察：原始管道字节，从中精确匹配 \`ESC[?2026h\`（帧开）与 \`ESC[?2026l\`（帧关）；每次截图的 \`pane_width\`、\`pane_height\`，以及是否有行被软换行（\`capture-pane -J\` 合并后的行数少于面板行数）。

**状态与分支**
- 无需改尺寸：立即截图，不等待重画；唯一的等待是同步帧仍处于打开状态时，最多等到上限。
- 已改尺寸：观察在改尺寸命令之前重新开始。只有看到一个完整帧（本周期内先开后关）才允许提前截图。本周期内没看到开、只看到关，不算完成。序列在任意字节处被拆到两个管道块里，仍能识别。
- 没有完整帧：到 800 ms 硬上限时截图；单纯的静默永远不算完成。
- 到上限时仍有帧处于打开状态：这次截图因不稳定被拒，转入截断契约的竞争路径。
- 上限之前出现完整帧、但截图里有软换行行：视为按旧宽度渲染而拒绝，继续等待更新的帧或上限。截图期间到达的更新完成帧会被保留。
- 截到的网格与请求的 cols × rows 不同：订阅时回 \`error\`，code \`internal\`，reason "mirror geometry mismatch: requested=<C>x<R> actual=<c>x<r>"，没有二进制帧，也没有订阅；resize 时连接被终止，关闭原因 "mirror_loss: cannot establish fresh resize snapshot"。

**边界约束**
- 800 ms 上限从交接开始计时；每次尝试的截图次数由截断契约限定（3 次）。
- 只要请求的 cols 与 rows 都大于 0，就做网格校验。
- 本契约决定何时截图；截图前后保留或丢弃什么，由截断契约决定。

**预期输出与拒收条件**
- SIGWINCH 之后 250 ms 与 600 ms 分两段重画：第一帧快照只含第二段，面板报告 46x42，快照等于 \`capture-pane -e\` 加游标定位序列。
- 源程序按新尺寸写出 \`ESC[?2026h\` … \`ESC[?2026l\`：400 ms 内第一帧快照显示 "PI_FRAME_46_42"。
- 序列被拆成 "\\x1b[?20" + "26h…" 与 "…\\x1b[?202" + "6l"：400 ms 内第一帧快照含 "SPLIT_FRAME_FINAL"。
- 先来一个旧宽度的同步帧，220 ms 后来 46 列的帧：第一帧快照是 "NEW_SOURCE_WIDTH_46"，600 ms 以内。
- 合法带软换行的同步帧：经有界兜底发布，且等于 \`capture-pane -e\`。
- 先来一个无配对的关，300 ms 后重画：第一帧快照显示 "REAL_LATE_FINAL"。
- \`cat\` 面板同尺寸订阅：400 ms 内收到快照。
- 重画期间另一个尺寸所有者把窗口改成 90x25：3 秒内收到一帧 \`error\`，没有二进制帧。

**主见证**：TestInitialReflowTwoStageFirstFrame、TestAstraInitialSubscribeDelayedRedraw、TestInitialSubscribeSmallSynchronizedReflowAvoidsBudget、TestInitialSubscribeSplitSynchronizedFrameWaitsForEnd、TestInitialSubscribeOldWidthSyncFrameWaitsForCorrectGrid、TestInitialSubscribeWrappedSynchronizedOutputKeepsBoundedFallback、TestInitialSubscribeUnpairedSyncEndIsNotCompletion、TestInitialSubscribeSameGeometryAvoidsReflowBudget 与 TestInitialSubscribeRefusesDifferentCapturedGrid（真实 tmux、真实 WebSocket），以及闸门级的 TestReflowSynchronizedOutputEverySplit、TestReflowRejectKeepsNewerCompletion 与 TestReflowSynchronizedOutputRequiresCurrentCompleteFrame。两次账本运行均为绿。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
