import parent from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import scenario from '@native/backend/e2e/e2e-terminal-resizing-the-phone-redraws-the-cli-and-leaving-restores-the-pane';
import t0 from '@repo/server/internal/bridge/bridge_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A pane resize sets the window to window-size latest, skips resize-window when the pane already has the requested size, and returns the size tmux reads back',
    zh: '调整面板尺寸时把窗口设为 window-size latest；面板已是所请求尺寸时跳过 resize-window；返回 tmux 读回的尺寸',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A resize of one pane to \`cols\` x \`rows\` (from a subscribe or a resize frame).

**State / Branches**
- Step 1: \`display-message -p -t <pane> '#{window_id}'\`. A reply that does not start with \`@\` fails with \`tmux: could not resolve window for pane <pane>\`.
- Step 2: \`set-option -w -t <window> window-size latest\`.
- Step 3: read \`display-message -p -t <pane> '#{pane_width}x#{pane_height}'\`. If it parses and equals \`cols\` x \`rows\`, return it; no resize-window is run.
- A failed or unparsable read in step 3 is not treated as equality: continue.
- Step 4: \`resize-window -t <window> -x <cols> -y <rows>\`, then read the size again and return it.
- Any tmux failure returns the bridge error class and size 0 x 0; a size reply that is not \`<w>x<h>\` fails with \`tmux: parse pane size "<reply>": …\`.

**Boundary Rules**
- The returned size is what tmux reports after the change, never the request.
- The request is not clamped here; tmux applies its own limits.
- A same-size request runs no resize-window, so the program in the pane gets no extra resize signal.
- Whether the client then receives a fresh snapshot is decided above the bridge.

**Expected Output / Refusal**
- A real 80x24 pane resized to 120 x 30 reads back 120 x 30.
- With a fake tmux that answers \`@1\` for the window and \`120x30\` for the size: a resize to 120 x 30 logs no \`resize-window\`; a following resize to 100 x 20 logs exactly one.

**Primary witness**: TestResizeChangesActualSize and TestResizeSkipsWindowCommandWhenPaneAlreadyMatches (bridge_test.go), GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 把一个面板调整为 \`cols\` x \`rows\`（来自订阅或 resize 帧）。

**状态与分支**
- 第 1 步：\`display-message -p -t <pane> '#{window_id}'\`。回复不以 \`@\` 开头时以 \`tmux: could not resolve window for pane <pane>\` 失败。
- 第 2 步：\`set-option -w -t <window> window-size latest\`。
- 第 3 步：读取 \`display-message -p -t <pane> '#{pane_width}x#{pane_height}'\`。若能解析且等于 \`cols\` x \`rows\`，直接返回，不执行 resize-window。
- 第 3 步读取失败或无法解析，不当作相等：继续。
- 第 4 步：\`resize-window -t <window> -x <cols> -y <rows>\`，然后再次读取尺寸并返回。
- 任何 tmux 失败都返回桥接错误分类与尺寸 0 x 0；尺寸回复不是 \`<w>x<h>\` 时以 \`tmux: parse pane size "<reply>": …\` 失败。

**边界约束**
- 返回的尺寸是变更后 tmux 报告的值，绝不是请求值。
- 这里不对请求做截断；由 tmux 施加自身限制。
- 尺寸相同的请求不执行 resize-window，因此面板中的程序不会收到多余的尺寸变化信号。
- 客户端随后是否收到新快照由桥接层之上决定。

**预期输出与拒收条件**
- 一个真实的 80x24 面板调整为 120 x 30 后读回 120 x 30。
- 用一个对窗口回答 \`@1\`、对尺寸回答 \`120x30\` 的伪 tmux：调整为 120 x 30 时日志中没有 \`resize-window\`；随后调整为 100 x 20 时恰好有一次。

**主见证**：TestResizeChangesActualSize 与 TestResizeSkipsWindowCommandWhenPaneAlreadyMatches（bridge_test.go），两次账本运行均为绿。`,
  },
  scripts: [t0],
} satisfies L2;
