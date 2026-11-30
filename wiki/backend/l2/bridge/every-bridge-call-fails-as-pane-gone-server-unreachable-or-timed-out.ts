import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/bridge/bridge_test.go';
import t1 from '@repo/server/internal/bridge/inject_attachment_test.go';
import t2 from '@repo/server/internal/bridge/scroll_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Every tmux call of the pane bridge either succeeds or fails as pane gone, server unreachable, timed out, or a tmux error carrying its own text',
    zh: '面板桥接的每一次 tmux 调用要么成功，要么以"面板不存在""服务器不可达""超时"或携带 tmux 原文的错误失败',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Any operation on one pane (screen or history capture, typed text, named keys, raw bytes, image paste, scroll, resize, subscribe, kill) runs \`tmux -S <socket> <args…>\`, or \`tmux -L default <args…>\` when the socket is empty, under a per-call deadline of 10 s unless the caller set another.
- Every injecting operation (whole message, typed keys, named keys, raw bytes, image paste, preview paste, scroll) first runs \`list-panes -t <pane> -F '#{pane_id}'\` against the bare pane id (\`%N\`).

**State / Branches**
- The deadline passes before tmux exits: \`tmux: command timed out\`. This is decided before stderr is read, so a hung tmux that prints nothing still times out.
- stderr contains \`can't find pane\`, \`can't find session\` or \`can't find window\`: \`tmux: pane not found\`.
- stderr contains \`no server running\`, \`error connecting\`, \`Connection refused\` or \`No such file or directory\`: \`tmux: server unreachable\`.
- Any other failure: an error \`tmux failed: <stderr, trimmed>\`, never swallowed.
- The existence check returns anything other than exactly one id equal to the target: pane-not-found, with the target and the count in the message (\`target "%3" resolves to 0 panes\`).
- A named key outside the closed set: \`tmux: unknown named key\`, returned before any tmux process starts.

**Boundary Rules**
- The timeout class wins over any stderr text.
- A killed pane on a live server is pane-not-found; a socket path with no server behind it is server-unreachable. The two classes stay distinct.
- The existence check addresses the bare pane id, so a target never widens to every pane of a window.
- This note covers the failure side only; the argv of a successful call is fixed by the input, scroll and stream contracts.

**Expected Output / Refusal**
- Screen capture of a pane killed on a live server: pane-not-found. Screen capture through a socket file that does not exist: server-unreachable.
- Whole message, named keys, typed keys, image injection and scroll on a killed pane: pane-not-found, and nothing reaches any pane.
- A fake tmux that loops forever, called with a 100 ms deadline: timed-out.
- The six recognised stderr texts above map to their class (for example \`error connecting to /x/sock (Connection refused)\` is server-unreachable).
- Named keys \`esc\`, \`home\`: unknown-named-key while the fake tmux (which would exit 42) is never run.

**Primary witness**: TestClassifyTmuxErrors, TestRunTmuxTimeout, TestDeadSocketIsErrServerUnreachable, TestSnapshotDeadPaneIsErrPaneNotFound, TestInjectDeadPaneFails, TestSendKeysDeadPaneFails, TestTypeKeysDeadPaneFails and TestSendKeysUnknownKeyRejects (bridge_test.go), TestInjectWithAttachmentDeadPaneFails (inject_attachment_test.go) and TestInjectScrollDeadPane (scroll_test.go), all GREEN in both ledger runs. No case reaches the generic \`tmux failed:\` branch or the existence check resolving to more than one pane.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 对一个面板的任何操作（屏幕或历史截取、键入文本、具名键、裸字节、图片粘贴、滚动、调整尺寸、订阅、关闭）都执行 \`tmux -S <socket> <参数…>\`；socket 为空时执行 \`tmux -L default <参数…>\`；每次调用的期限默认为 10 秒，调用方可另行设定。
- 每个注入类操作（整条消息、逐字键入、具名键、裸字节、图片粘贴、预贴、滚动）都先用裸面板 id（\`%N\`）执行 \`list-panes -t <pane> -F '#{pane_id}'\`。

**状态与分支**
- tmux 退出前期限已到：\`tmux: command timed out\`。这一判断先于读取 stderr，因此什么也不输出的挂起 tmux 仍判为超时。
- stderr 含 \`can't find pane\`、\`can't find session\` 或 \`can't find window\`：\`tmux: pane not found\`。
- stderr 含 \`no server running\`、\`error connecting\`、\`Connection refused\` 或 \`No such file or directory\`：\`tmux: server unreachable\`。
- 其他任何失败：错误 \`tmux failed: <去掉首尾空白的 stderr>\`，绝不吞掉。
- 存在性检查的结果不是恰好一个且等于目标的 id：判为面板不存在，消息中带目标与数量（\`target "%3" resolves to 0 panes\`）。
- 闭集之外的具名键：在启动任何 tmux 进程之前返回 \`tmux: unknown named key\`。

**边界约束**
- 超时类优先于任何 stderr 文本。
- 存活服务器上被杀掉的面板判为面板不存在；背后没有服务器的 socket 路径判为服务器不可达。两类始终区分。
- 存在性检查使用裸面板 id，目标绝不会扩大为窗口中的所有面板。
- 本笔记只覆盖失败一侧；成功调用的参数形状由输入、滚动与流式契约规定。

**预期输出与拒收条件**
- 在存活服务器上截取已被杀掉的面板：面板不存在。通过不存在的 socket 文件截取：服务器不可达。
- 对已被杀掉的面板做整条消息、具名键、逐字键入、图片注入与滚动：面板不存在，且没有任何内容到达任何面板。
- 一个无限循环的伪 tmux，以 100 毫秒期限调用：超时。
- 上述六种可识别的 stderr 文本各自映射到对应类别（例如 \`error connecting to /x/sock (Connection refused)\` 为服务器不可达）。
- 具名键 \`esc\`、\`home\`：返回未知具名键，而那个会以 42 退出的伪 tmux 从未被执行。

**主见证**：TestClassifyTmuxErrors、TestRunTmuxTimeout、TestDeadSocketIsErrServerUnreachable、TestSnapshotDeadPaneIsErrPaneNotFound、TestInjectDeadPaneFails、TestSendKeysDeadPaneFails、TestTypeKeysDeadPaneFails 与 TestSendKeysUnknownKeyRejects（bridge_test.go），TestInjectWithAttachmentDeadPaneFails（inject_attachment_test.go）以及 TestInjectScrollDeadPane（scroll_test.go），两次账本运行均为绿。没有用例走到通用的 \`tmux failed:\` 分支，也没有用例让存在性检查解析出多于一个面板。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
