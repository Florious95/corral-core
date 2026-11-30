import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-scrolling-a-plain-shell-pages-through-copy-mode-and-typing-returns-to-the-prompt';
import t0 from '@repo/server/internal/api/scroll_visible_window_red_test.go';
import t1 from '@repo/server/internal/bridge/scroll_visible_window_regression_test.go';
import t2 from '@repo/server/internal/api/scroll_api_test.go';
import t3 from '@repo/server/internal/bridge/scroll_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/every-copy-mode-scroll-or-exit-is-mirrored-as-a-fresh-snapshot.md',
  title: {
    en: 'After every copy-mode scroll, and after an input that leaves copy-mode, the client gets a snapshot of exactly the window tmux is showing',
    zh: '每次 copy-mode 滚动之后、以及每次因输入而退出 copy-mode 之后，客户端都收到一份恰好等于 tmux 当前显示窗口的快照',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A \`scroll_wheel\` that succeeded (scroll contract).
- An \`input\` frame on a subscribed ref while the pane is in copy-mode.

**State / Branches**
- Input pre-flight: \`display-message -p -t <pane> '#{pane_in_mode}'\`; when it is \`1\`, \`send-keys -X -t <pane> cancel\`; when that succeeds, \`pane_mode_changed\` {\`in_copy_mode\`: false} is sent and the snapshot step runs. A failed mode read or cancel is ignored and the input goes ahead.
- Snapshot step: read \`display-message -p -t <pane> '#{mouse_any_flag} #{pane_in_mode} #{?pane_in_mode,#{scroll_position},0} #{pane_height} #{?pane_in_mode,#{copy_cursor_x},#{cursor_x}} #{?pane_in_mode,#{copy_cursor_y},#{cursor_y}}'\`.
- First field \`1\` (mouse tracking): nothing is captured and nothing is sent; the app redraws through its own output.
- Otherwise six integers are required, with mouse 0, mode 0 or 1, offset ≥ 0, height ≥ 1, x ≥ 0 and 0 ≤ y < height; anything else fails with \`tmux: invalid scroll viewport "<reply>"\`, which the server reports as \`error\` code \`internal\`, \`cannot capture scroll viewport\`.
- Valid: \`capture-pane -e -p -t <pane> -S <-offset> -E <height-1-offset>\`, trailing LFs removed, then \`ESC[<y+1>;<x+1>H\` appended.
- When the pane is no longer in copy-mode, \`pane_mode_changed\` {\`in_copy_mode\`: false} is sent; then a binary snapshot frame (kind 1) for the ref carries the bytes.

**Boundary Rules**
- The snapshot equals tmux's visible window at that moment: in copy-mode at its scroll position and copy cursor; outside it, the normal screen and cursor.
- Copy-mode entered with \`-e\` is left when a scroll reaches the bottom, so scrolling down past the bottom yields the normal screen.
- \`send-keys -X cancel\` on a pane that is in no mode is an error in tmux 3.7c (\`not in a mode\`, exit 1); the server only sends it after the mode read returned \`1\`.
- On the input pre-flight path of a pane without mouse tracking, \`pane_mode_changed\` with \`in_copy_mode\` false is sent twice before the snapshot (scratch-copy probe), although the frame's own contract says a state is never pushed twice.

**Expected Output / Refusal**
- A 40x10 pane holding 160 printed rows \`I14ROW000\`…\`I14ROW159\`: after \`delta\` −1 and then −3, each snapshot equals \`capture-pane -e -p -S -<scroll_position> -E <9-scroll_position>\` plus \`ESC[<copy_cursor_y+1>;<copy_cursor_x+1>H\`, read independently from tmux.
- The same pane five rows up in copy-mode: \`delta\` 100 leaves copy-mode and the snapshot equals the normal screen with the normal cursor; a text input \`x\` instead leaves copy-mode and the snapshot equals the normal screen.
- A bare shell scrolled by −1 and then sent text \`x\` receives \`pane_mode_changed\` with \`in_copy_mode\` false for the same ref.
- With a fake tmux whose \`#{mouse_any_flag}\` is 1, the snapshot step returns nothing and runs no tmux action after the read.
- Mode read on a fresh \`sh\`: not in mode; after \`copy-mode -e\`: in mode; leaving copy-mode from copy-mode sets \`#{pane_in_mode}\` to 0.

**Primary witness**: TestScrollWheelPushesExactCopyModeWindow, TestScrollWheelDownRestoresNormalScreen and TestInputExitCopyModePushesNormalScreen (scroll_visible_window_red_test.go); TestMouseTrackingSnapshotAfterScrollNeverCapturesViewport (scroll_visible_window_regression_test.go; it would skip on a build without the snapshot step, and in both runs it ran and passed); TestScrollWheelEntersCopyModeAndInputExitsIt (scroll_api_test.go); TestPaneInMode and TestExitCopyMode (scroll_test.go). All GREEN in both ledger runs. No case counts the \`pane_mode_changed\` frames or covers the invalid-viewport branch.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次成功的 \`scroll_wheel\`（见滚动契约）。
- 面板处于 copy-mode 时，针对已订阅引用的 \`input\` 帧。

**状态与分支**
- 输入前检查：\`display-message -p -t <pane> '#{pane_in_mode}'\`；为 \`1\` 时执行 \`send-keys -X -t <pane> cancel\`；成功后发送 \`pane_mode_changed\` {\`in_copy_mode\`: false} 并执行快照步骤。读取模式失败或取消失败都被忽略，输入照常进行。
- 快照步骤：读取 \`display-message -p -t <pane> '#{mouse_any_flag} #{pane_in_mode} #{?pane_in_mode,#{scroll_position},0} #{pane_height} #{?pane_in_mode,#{copy_cursor_x},#{cursor_x}} #{?pane_in_mode,#{copy_cursor_y},#{cursor_y}}'\`。
- 第一个字段为 \`1\`（鼠标跟踪）：不截取，也不发送任何内容；程序通过自己的输出重画。
- 否则要求六个整数，且鼠标为 0、模式为 0 或 1、偏移 ≥ 0、高度 ≥ 1、x ≥ 0、0 ≤ y < 高度；不满足时以 \`tmux: invalid scroll viewport "<reply>"\` 失败，服务器将其报告为 code 为 \`internal\` 的 \`error\`，\`cannot capture scroll viewport\`。
- 合法时：\`capture-pane -e -p -t <pane> -S <-offset> -E <height-1-offset>\`，去掉末尾换行，再追加 \`ESC[<y+1>;<x+1>H\`。
- 面板已不在 copy-mode 时，发送 \`pane_mode_changed\` {\`in_copy_mode\`: false}；随后以该引用的二进制快照帧（kind 1）发送这些字节。

**边界约束**
- 快照等于当时 tmux 的可见窗口：在 copy-mode 中按其滚动位置与 copy 光标；不在 copy-mode 时为正常屏幕与光标。
- 以 \`-e\` 进入的 copy-mode 在滚动到底部时自动退出，因此向下滚过底部得到正常屏幕。
- 在 tmux 3.7c 中，对不处于任何模式的面板执行 \`send-keys -X cancel\` 是错误（\`not in a mode\`，退出码 1）；服务器只在模式读取返回 \`1\` 之后才发送它。
- 在没有鼠标跟踪的面板的输入前检查路径上，快照之前会发送两次 \`in_copy_mode\` 为假的 \`pane_mode_changed\`（临时副本中的探针），尽管该帧自身的契约说同一状态绝不重复推送。

**预期输出与拒收条件**
- 一个保存了 160 行输出 \`I14ROW000\`…\`I14ROW159\` 的 40x10 面板：先 \`delta\` −1 再 −3，每份快照都等于独立从 tmux 读取的 \`capture-pane -e -p -S -<scroll_position> -E <9-scroll_position>\` 加 \`ESC[<copy_cursor_y+1>;<copy_cursor_x+1>H\`。
- 同一面板在 copy-mode 中上翻五行：\`delta\` 100 会退出 copy-mode，快照等于正常屏幕与正常光标；改为发送文本输入 \`x\` 时同样退出 copy-mode，快照等于正常屏幕。
- 对裸 shell 滚动 −1 后再发送文本 \`x\`，收到同一引用、\`in_copy_mode\` 为假的 \`pane_mode_changed\`。
- 伪 tmux 的 \`#{mouse_any_flag}\` 为 1 时，快照步骤什么也不返回，读取之后不再执行任何 tmux 动作。
- 新开的 \`sh\` 上读取模式：不在模式中；执行 \`copy-mode -e\` 后：在模式中；从 copy-mode 退出后 \`#{pane_in_mode}\` 为 0。

**主见证**：TestScrollWheelPushesExactCopyModeWindow、TestScrollWheelDownRestoresNormalScreen 与 TestInputExitCopyModePushesNormalScreen（scroll_visible_window_red_test.go）；TestMouseTrackingSnapshotAfterScrollNeverCapturesViewport（scroll_visible_window_regression_test.go；在缺少快照步骤的构建上会跳过，两次运行中它都实际执行并通过）；TestScrollWheelEntersCopyModeAndInputExitsIt（scroll_api_test.go）；TestPaneInMode 与 TestExitCopyMode（scroll_test.go）。两次账本运行均为绿。没有用例统计 \`pane_mode_changed\` 帧的数量，也没有用例覆盖非法视口分支。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
