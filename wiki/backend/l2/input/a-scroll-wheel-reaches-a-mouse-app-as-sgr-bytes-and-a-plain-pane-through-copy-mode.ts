import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-scrolling-a-plain-shell-pages-through-copy-mode-and-typing-returns-to-the-prompt';
import t0 from '@repo/server/internal/bridge/scroll_test.go';
import t1 from '@repo/server/internal/bridge/scroll_visible_window_regression_test.go';
import t2 from '@repo/server/internal/api/scroll_api_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-scroll-wheel-reaches-a-mouse-app-as-sgr-bytes-and-a-plain-pane-through-copy-mode.md',
  title: {
    en: 'A scroll-wheel gesture goes to a mouse-tracking app as SGR wheel bytes and to any other pane through tmux copy-mode, never both',
    zh: '滚轮手势对开启鼠标跟踪的程序以 SGR 滚轮字节送达，对其他面板通过 tmux copy-mode 送达，二者绝不同时发生',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`scroll_wheel\` {\`ref\`, \`delta\`}: \`delta\` < 0 scrolls up toward history, \`delta\` > 0 scrolls down; frame validation refuses an empty \`ref\` or \`delta\` 0.

**State / Branches**
- The ref has no subscription on this connection: \`error\` with code \`session_not_found\` and reason \`not subscribed to session\`; nothing reaches tmux.
- The ref is not in the catalog: \`error\` \`session_not_found\`, \`unknown session ref\`.
- Otherwise the pane existence check runs, then \`display-message -p -t <pane> '#{mouse_any_flag}'\`.
- Flag \`1\`: one \`send-keys -H -t <pane> <hex…>\` carrying |delta| copies of \`ESC [ < 64 ; 1 ; 1 M\` (up) or \`ESC [ < 65 ; 1 ; 1 M\` (down). Copy-mode is not entered and no capture is made.
- Any other flag: \`display-message -p -t <pane> '#{pane_in_mode}'\`; when it is not \`1\`, \`copy-mode -e -t <pane>\` (copy-mode entered); then \`send-keys -X -N <|delta|> -t <pane> scroll-up\` (or \`scroll-down\`).
- Pane gone: \`error\` \`session_not_found\`, \`pane unavailable\`. Any other failure: \`error\` code \`internal\`, \`scroll injection failed\`.
- Copy-mode was entered by this gesture: \`pane_mode_changed\` {\`ref\`, \`in_copy_mode\`: true}. Then the copy-mode snapshot step runs (separate contract).

**Boundary Rules**
- A successful scroll gets no \`input_ack\`, and no Enter is ever sent.
- No raw bytes ever reach a pane whose \`mouse_any_flag\` is 0.
- Entering copy-mode is idempotent: a pane already in copy-mode only scrolls, and no \`in_copy_mode\` true is sent.
- The wheel coordinate is always 1;1; the receiving app acts on the button code.
- The size of \`delta\` is not bounded by validation. On the mouse-tracking path, \`delta\` −2147483648 makes the bridge panic (scratch-copy probe; see the folded note).

**Expected Output / Refusal**
- Fake tmux with flag \`1\`, \`delta\` 2 → exactly \`send-keys -H -t %0 1b 5b 3c 36 35 3b 31 3b 31 4d 1b 5b 3c 36 35 3b 31 3b 31 4d\`, copy-mode not entered.
- Flag \`1\`, \`delta\` −2 → the same with \`36 34\` (button 64), and no \`copy-mode\` or \`capture-pane\` call.
- Flag \`0\`, \`delta\` −3 → \`copy-mode -e -t %0\` then \`send-keys -X -N 3 -t %0 scroll-up\`, copy-mode entered, no \`-H\` call.
- Real bare \`sh\`, \`delta\` −1 → copy-mode entered and \`#{pane_in_mode}\` is 1; already in copy-mode → not entered again and still in copy-mode.
- Real \`vim -c 'set mouse=a'\` (\`#{mouse_any_flag}\` 1) → not entered, \`#{pane_in_mode}\` stays 0.
- Killed pane → pane-not-found.
- On the wire: an unsubscribed ref → \`error\` \`session_not_found\`; a bare shell scrolled by −1 → \`pane_mode_changed\` with \`in_copy_mode\` true and the same ref.

**Primary witness**: TestInjectScrollEntersCopyModeForBareShell, TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt, TestInjectScrollMouseTrackingNeverEntersCopyMode, TestInjectScrollArgvExactShapeMouseTrackingOn, TestInjectScrollArgvExactShapeBareShell and TestInjectScrollDeadPane (scroll_test.go); TestMouseTrackingScrollNeverCapturesViewport (scroll_visible_window_regression_test.go); TestScrollWheelUnsubscribedReturnsError, TestScrollWheelDeadPaneReturnsError and TestScrollWheelEntersCopyModeAndInputExitsIt (scroll_api_test.go). All GREEN in both ledger runs; the \`vim\` case would skip if \`vim\` did not enable mouse tracking, and in both runs it passed. TestScrollWheelDeadPaneReturnsError accepts any \`error\` frame, so it does not pin which failure branch produced it.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`scroll_wheel\` {\`ref\`, \`delta\`}：\`delta\` < 0 向上朝历史滚动，\`delta\` > 0 向下滚动；帧校验拒收空 \`ref\` 或 \`delta\` 为 0。

**状态与分支**
- 本连接没有订阅该引用：\`error\`，code 为 \`session_not_found\`，reason 为 \`not subscribed to session\`；不触达 tmux。
- 引用不在目录中：\`error\` \`session_not_found\`，\`unknown session ref\`。
- 否则执行面板存在性检查，然后 \`display-message -p -t <pane> '#{mouse_any_flag}'\`。
- 标志为 \`1\`：一次 \`send-keys -H -t <pane> <hex…>\`，携带 |delta| 份 \`ESC [ < 64 ; 1 ; 1 M\`（向上）或 \`ESC [ < 65 ; 1 ; 1 M\`（向下）。不进入 copy-mode，不做截取。
- 其他任何标志：\`display-message -p -t <pane> '#{pane_in_mode}'\`；不为 \`1\` 时执行 \`copy-mode -e -t <pane>\`（记为已进入 copy-mode）；然后 \`send-keys -X -N <|delta|> -t <pane> scroll-up\`（或 \`scroll-down\`）。
- 面板不存在：\`error\` \`session_not_found\`，\`pane unavailable\`。其他任何失败：\`error\`，code 为 \`internal\`，\`scroll injection failed\`。
- 本次手势进入了 copy-mode：\`pane_mode_changed\` {\`ref\`, \`in_copy_mode\`: true}。随后执行 copy-mode 快照步骤（另一契约）。

**边界约束**
- 成功的滚动没有 \`input_ack\`，也绝不发送回车。
- 原始字节绝不送入 \`mouse_any_flag\` 为 0 的面板。
- 进入 copy-mode 是幂等的：已处于 copy-mode 的面板只滚动，不发送 \`in_copy_mode\` 为真。
- 滚轮坐标恒为 1;1；接收程序依据按钮码动作。
- \`delta\` 的大小不受校验限制。在鼠标跟踪路径上，\`delta\` 为 −2147483648 会让桥接层 panic（临时副本中的探针；见折叠附件）。

**预期输出与拒收条件**
- 伪 tmux 标志为 \`1\`、\`delta\` 为 2 → 恰好 \`send-keys -H -t %0 1b 5b 3c 36 35 3b 31 3b 31 4d 1b 5b 3c 36 35 3b 31 3b 31 4d\`，不进入 copy-mode。
- 标志为 \`1\`、\`delta\` 为 −2 → 同样形状但为 \`36 34\`（按钮 64），且没有 \`copy-mode\` 或 \`capture-pane\` 调用。
- 标志为 \`0\`、\`delta\` 为 −3 → \`copy-mode -e -t %0\`，然后 \`send-keys -X -N 3 -t %0 scroll-up\`，记为已进入 copy-mode，没有 \`-H\` 调用。
- 真实裸 \`sh\`、\`delta\` 为 −1 → 进入 copy-mode，\`#{pane_in_mode}\` 为 1；已处于 copy-mode 时 → 不再记为进入，仍处于 copy-mode。
- 真实 \`vim -c 'set mouse=a'\`（\`#{mouse_any_flag}\` 为 1）→ 不进入，\`#{pane_in_mode}\` 保持 0。
- 面板已被杀掉 → 面板不存在。
- 线上：未订阅的引用 → \`error\` \`session_not_found\`；对裸 shell 滚动 −1 → 收到同一引用、\`in_copy_mode\` 为真的 \`pane_mode_changed\`。

**主见证**：TestInjectScrollEntersCopyModeForBareShell、TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt、TestInjectScrollMouseTrackingNeverEntersCopyMode、TestInjectScrollArgvExactShapeMouseTrackingOn、TestInjectScrollArgvExactShapeBareShell 与 TestInjectScrollDeadPane（scroll_test.go）；TestMouseTrackingScrollNeverCapturesViewport（scroll_visible_window_regression_test.go）；TestScrollWheelUnsubscribedReturnsError、TestScrollWheelDeadPaneReturnsError 与 TestScrollWheelEntersCopyModeAndInputExitsIt（scroll_api_test.go）。两次账本运行均为绿；\`vim\` 用例在 \`vim\` 未开启鼠标跟踪时会跳过，两次运行中它都实际通过。TestScrollWheelDeadPaneReturnsError 接受任意 \`error\` 帧，因此没有锁定是哪个失败分支产生了它。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
