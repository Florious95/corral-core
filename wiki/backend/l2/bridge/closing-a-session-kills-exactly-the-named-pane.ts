import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-agents-a-phone-starts-an-agent-beside-a-session-and-closes-one-pane';
import t0 from '@repo/server/internal/bridge/kill_pane_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Closing a session runs a single kill-pane on the exact pane id and never addresses its window or session',
    zh: '关闭会话只对确切的面板 id 执行一次 kill-pane，绝不指向其窗口或会话',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A close of one pane, given its socket and its bare pane id (\`%N\`), as the close-session handler does.

**State / Branches**
- The bridge runs exactly one tmux process: \`tmux -S <socket> kill-pane -t <pane id>\` (or \`tmux -L default kill-pane -t <pane id>\` when the socket is empty).
- tmux succeeds: success, nothing else is run.
- tmux fails: the bridge error class is returned (a pane already gone is pane-not-found; a dead socket is server-unreachable; a hang past 10 s is timed-out).

**Boundary Rules**
- No existence pre-check, no \`kill-window\`, no \`kill-session\`: the only target is the pane id.
- The call is bounded by the default 10 s deadline.

**Expected Output / Refusal**
- With socket \`/tmp/tmux-test\` and pane \`%10\`, the tmux argv is exactly the five arguments \`-S\`, \`/tmp/tmux-test\`, \`kill-pane\`, \`-t\`, \`%10\`, and contains neither \`kill-window\` nor \`kill-session\`.

**Primary witness**: TestKillPaneRunsOnlyKillPaneForExactTarget (kill_pane_test.go, fake tmux that records its argv), GREEN in both ledger runs. Its argv comparison is case-insensitive, and no case covers the failure path at this layer.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 关闭一个面板，给出其 socket 与裸面板 id（\`%N\`），与关闭会话处理的调用方式相同。

**状态与分支**
- 桥接层恰好运行一个 tmux 进程：\`tmux -S <socket> kill-pane -t <pane id>\`（socket 为空时为 \`tmux -L default kill-pane -t <pane id>\`）。
- tmux 成功：返回成功，不再运行其他命令。
- tmux 失败：返回桥接错误分类（面板已不存在为面板不存在；socket 失效为服务器不可达；挂起超过 10 秒为超时）。

**边界约束**
- 没有存在性预检查，没有 \`kill-window\`，没有 \`kill-session\`：唯一的目标是面板 id。
- 调用以默认 10 秒期限为上限。

**预期输出与拒收条件**
- socket 为 \`/tmp/tmux-test\`、面板为 \`%10\` 时，tmux 的参数恰好是 \`-S\`、\`/tmp/tmux-test\`、\`kill-pane\`、\`-t\`、\`%10\` 这五个，既不含 \`kill-window\` 也不含 \`kill-session\`。

**主见证**：TestKillPaneRunsOnlyKillPaneForExactTarget（kill_pane_test.go，记录参数的伪 tmux），两次账本运行均为绿。它的参数比较不区分大小写，且这一层没有用例覆盖失败路径。`,
  },
  scripts: [t0],
} satisfies L2;
