import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-scrolling-from-the-phone-never-puts-a-pane-in-copy-mode';
import t0 from '@repo/server/internal/bridge/scroll_test.go';
import t1 from '@repo/server/internal/bridge/scroll_visible_window_regression_test.go';
import t2 from '@repo/server/internal/api/scroll_api_test.go';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/a-scroll-wheel-reaches-a-mouse-app-as-sgr-bytes-and-never-puts-a-pane-in-copy-mode.md',
  title: {
    en: 'A scroll-wheel gesture reaches a mouse-tracking program as SGR wheel bytes, and no scroll-wheel frame puts a pane into tmux copy mode',
    zh: '滚轮手势对开启鼠标跟踪的程序以 SGR 滚轮字节送达；任何滚轮帧都不让面板进入 tmux 复制模式',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`scroll_wheel\` {\`ref\`, \`delta\`}: \`delta\` < 0 scrolls up toward history, \`delta\` > 0 scrolls down; frame validation refuses an empty \`ref\` or \`delta\` 0.

**State / Branches**
- The ref has no subscription on this connection: \`error\` with code \`session_not_found\` and reason \`not subscribed to session\`; nothing reaches tmux.
- The ref is not in the catalog: \`error\` \`session_not_found\`, \`unknown session ref\`.
- Otherwise the pane existence check runs, then \`display-message -p -t <pane> '#{mouse_any_flag}'\`.
- Flag \`1\`: one \`send-keys -H -t <pane> <hex…>\` carrying |delta| copies of \`ESC [ < 64 ; 1 ; 1 M\` (up) or \`ESC [ < 65 ; 1 ; 1 M\` (down). No capture is made.
- Any other flag, a pane already in copy mode included: no copy-mode command reaches tmux (no \`copy-mode\`, no \`send-keys -X\`), the pane's mode stays as it was, and no \`pane_mode_changed\` frame is sent. Whether such a frame is then refused with an \`error\` or dropped without a reply is not yet ruled. At f41ed2682 this branch instead runs \`copy-mode -e -t <pane>\` when \`#{pane_in_mode}\` is not \`1\`, then \`send-keys -X -N <|delta|> -t <pane> scroll-up\` (or \`scroll-down\`), sends \`pane_mode_changed\` {\`in_copy_mode\`: true} on entry and a snapshot of the copy-mode window after every notch, which is the drift that keeps this contract tentative.
- Pane gone: \`error\` \`session_not_found\`, \`pane unavailable\`. Any other failure: \`error\` code \`internal\`, \`scroll injection failed\`.

**Boundary Rules**
- A successful scroll gets no \`input_ack\`, and no Enter is ever sent.
- No raw bytes ever reach a pane whose \`mouse_any_flag\` is 0.
- No \`scroll_wheel\` frame puts a pane into copy mode or moves tmux's own viewport; history on such a pane is read through \`scrollback\` requests (history contracts).
- The wheel coordinate is always 1;1; the receiving program acts on the button code.
- The size of \`delta\` is not bounded by validation. On the mouse-tracking path, \`delta\` −2147483648 makes the bridge panic (scratch-copy probe; see the folded note).

**Expected Output / Refusal**
- Fake tmux with flag \`1\`, \`delta\` 2 → exactly \`send-keys -H -t %0 1b 5b 3c 36 35 3b 31 3b 31 4d 1b 5b 3c 36 35 3b 31 3b 31 4d\`, and no \`copy-mode\` call.
- Flag \`1\`, \`delta\` −2 → the same with \`36 34\` (button 64), and no \`copy-mode\` or \`capture-pane\` call.
- Flag \`0\`, \`delta\` −3 → no \`copy-mode\`, no \`send-keys -X\` and no \`-H\` call. At f41ed2682: \`copy-mode -e -t %0\` then \`send-keys -X -N 3 -t %0 scroll-up\`.
- Real bare \`sh\`, \`delta\` −1 → \`#{pane_in_mode}\` stays 0. At f41ed2682 it becomes 1.
- Real \`vim -c 'set mouse=a'\` (\`#{mouse_any_flag}\` 1) → \`#{pane_in_mode}\` stays 0.
- Killed pane → pane-not-found.
- On the wire: an unsubscribed ref → \`error\` \`session_not_found\`; a bare shell scrolled by −1 → no \`pane_mode_changed\`. At f41ed2682 it receives \`pane_mode_changed\` with \`in_copy_mode\` true.
- Fake tmux with flag \`1\`: after the scroll no \`capture-pane\` runs and no snapshot is produced.

**Primary witness**: for the mouse-tracking branch and the refusals, TestInjectScrollMouseTrackingNeverEntersCopyMode, TestInjectScrollArgvExactShapeMouseTrackingOn and TestInjectScrollDeadPane (scroll_test.go); TestMouseTrackingScrollNeverCapturesViewport and TestMouseTrackingSnapshotAfterScrollNeverCapturesViewport (scroll_visible_window_regression_test.go); TestScrollWheelUnsubscribedReturnsError and TestScrollWheelDeadPaneReturnsError (scroll_api_test.go). All GREEN in both ledger runs; the \`vim\` case would skip if \`vim\` did not enable mouse tracking, and in both runs it passed. The plain-pane branch has no witness of the ruled behaviour: TestInjectScrollEntersCopyModeForBareShell, TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt, TestInjectScrollArgvExactShapeBareShell and TestScrollWheelEntersCopyModeAndInputExitsIt are GREEN but assert the prohibited copy mode. TestPaneInMode and TestExitCopyMode witness the mode read and exit that the input contract's leave-a-mode step uses. TestScrollWheelDeadPaneReturnsError accepts any \`error\` frame, so it does not pin which failure branch produced it.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`scroll_wheel\` {\`ref\`, \`delta\`}：\`delta\` < 0 向上朝历史滚动，\`delta\` > 0 向下滚动；帧校验拒收空 \`ref\` 或 \`delta\` 为 0。

**状态与分支**
- 本连接没有订阅该引用：\`error\`，code 为 \`session_not_found\`，reason 为 \`not subscribed to session\`；不触达 tmux。
- 引用不在目录中：\`error\` \`session_not_found\`，\`unknown session ref\`。
- 否则执行面板存在性检查，然后 \`display-message -p -t <pane> '#{mouse_any_flag}'\`。
- 标志为 \`1\`：一次 \`send-keys -H -t <pane> <hex…>\`，携带 |delta| 份 \`ESC [ < 64 ; 1 ; 1 M\`（向上）或 \`ESC [ < 65 ; 1 ; 1 M\`（向下）。不做截取。
- 其他任何标志（包括已处于复制模式的面板）：不向 tmux 发送任何复制模式命令（没有 \`copy-mode\`，没有 \`send-keys -X\`），面板的模式保持原样，也不发送 \`pane_mode_changed\` 帧。这样的帧随后是回一个 \`error\` 拒收还是不回复直接丢弃，尚未裁定。在 f41ed2682 上，这一分支却在 \`#{pane_in_mode}\` 不为 \`1\` 时执行 \`copy-mode -e -t <pane>\`，再执行 \`send-keys -X -N <|delta|> -t <pane> scroll-up\`（或 \`scroll-down\`），进入时发送 \`pane_mode_changed\` {\`in_copy_mode\`: true}，每一格之后推送一份复制模式窗口的快照；这一漂移使本契约保持 tentative。
- 面板不存在：\`error\` \`session_not_found\`，\`pane unavailable\`。其他任何失败：\`error\`，code 为 \`internal\`，\`scroll injection failed\`。

**边界约束**
- 成功的滚动没有 \`input_ack\`，也绝不发送回车。
- 原始字节绝不送入 \`mouse_any_flag\` 为 0 的面板。
- 任何 \`scroll_wheel\` 帧都不让面板进入复制模式，也不移动 tmux 自己的视口；这类面板的历史经由 \`scrollback\` 请求读取（见历史契约）。
- 滚轮坐标恒为 1;1；接收程序依据按钮码动作。
- \`delta\` 的大小不受校验限制。在鼠标跟踪路径上，\`delta\` 为 −2147483648 会使桥接层 panic（临时副本探针；见折叠笔记）。

**预期输出与拒收条件**
- 伪 tmux 标志为 \`1\`、\`delta\` 2 → 恰好 \`send-keys -H -t %0 1b 5b 3c 36 35 3b 31 3b 31 4d 1b 5b 3c 36 35 3b 31 3b 31 4d\`，没有 \`copy-mode\` 调用。
- 标志为 \`1\`、\`delta\` −2 → 同上但为 \`36 34\`（按钮 64），没有 \`copy-mode\` 或 \`capture-pane\` 调用。
- 标志为 \`0\`、\`delta\` −3 → 没有 \`copy-mode\`、没有 \`send-keys -X\`、也没有 \`-H\` 调用。在 f41ed2682 上：\`copy-mode -e -t %0\`，然后 \`send-keys -X -N 3 -t %0 scroll-up\`。
- 真实的裸 \`sh\`、\`delta\` −1 → \`#{pane_in_mode}\` 保持 0。在 f41ed2682 上它变为 1。
- 真实的 \`vim -c 'set mouse=a'\`（\`#{mouse_any_flag}\` 为 1）→ \`#{pane_in_mode}\` 保持 0。
- 面板已被杀 → 面板不存在。
- 线上：未订阅的引用 → \`error\` \`session_not_found\`；裸 shell 滚动 −1 → 没有 \`pane_mode_changed\`。在 f41ed2682 上它收到 \`in_copy_mode\` 为真的 \`pane_mode_changed\`。
- 伪 tmux 标志为 \`1\`：滚动之后不执行 \`capture-pane\`，也不产生快照。

**主见证**：鼠标跟踪分支与各拒收分支由以下用例见证：TestInjectScrollMouseTrackingNeverEntersCopyMode、TestInjectScrollArgvExactShapeMouseTrackingOn 与 TestInjectScrollDeadPane（scroll_test.go）；TestMouseTrackingScrollNeverCapturesViewport 与 TestMouseTrackingSnapshotAfterScrollNeverCapturesViewport（scroll_visible_window_regression_test.go）；TestScrollWheelUnsubscribedReturnsError 与 TestScrollWheelDeadPaneReturnsError（scroll_api_test.go）。两次账本运行均为绿；若 \`vim\` 未开启鼠标跟踪，\`vim\` 用例会跳过，两次运行中它都实际通过。普通面板分支没有裁定行为的见证：TestInjectScrollEntersCopyModeForBareShell、TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt、TestInjectScrollArgvExactShapeBareShell 与 TestScrollWheelEntersCopyModeAndInputExitsIt 为绿，但断言的是被禁止的复制模式。TestPaneInMode 与 TestExitCopyMode 见证输入契约“退出已有模式”一步所用的模式读取与退出。TestScrollWheelDeadPaneReturnsError 接受任意 \`error\` 帧，因此不能确定是哪条失败分支产生了它。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
