import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-bridge-upgrading-an-agent-replaces-its-process-inside-the-same-pane';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/a-managed-worker-is-replaced-in-its-own-pane-or-the-pane-is-left-visible.md',
  title: {
    en: 'A managed worker is replaced inside its own pane only after the old process has fully exited; otherwise the request fails and the pane is left in place',
    zh: '托管工作进程只有在旧进程彻底退出后才在原面板内被替换；否则请求失败，面板留在原处',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An in-place replacement with a socket, a pane id, a working directory, the old worker's IPC socket path and the new command as an argument list (used by the conversation-mode upgrade).
- Separately, remembering a pane's working directory: \`set-option -p -t <pane> @corral_cwd <cwd>\`.

**State / Branches**
- Pane id not starting with \`%\`, empty working directory or no arguments: \`invalid replacement target\`, no tmux call.
- \`display-message -p -t <pane> '#{pane_pid}|#{pane_dead}|#{remain-on-exit}'\` must give three fields, else \`pane identity unavailable\`; the pid must be an integer above 1 and \`pane_dead\` must be \`0\`, else \`managed worker is no longer running\`.
- Then \`@corral_cwd\` is set to the working directory and \`set-option -p -t <pane> remain-on-exit on\` is run.
- SIGTERM goes to the pane's pid; a pid that no longer exists is accepted, any other failure is \`stop worker: …\`.
- Every 50 ms, \`display-message -p -t <pane> '#{pane_pid}|#{pane_dead}'\`: a different pid or field count is \`pane changed during replacement\`; the wait ends when \`pane_dead\` is \`1\`, the pid no longer exists and the old IPC path no longer exists; after 8 s it fails with \`old worker did not exit; pane preserved\`; a cancelled request returns its context error.
- Then \`respawn-pane -t <pane> -c <cwd> <arguments single-quoted for /bin/sh>\`; on success a restore step is returned that sets \`remain-on-exit\` back to the value read at the start.

**Boundary Rules**
- No keystroke is injected and no other pane or session is touched.
- Waits are bounded: 8 s for the old process, plus 10 s per tmux call.
- After any failure that follows the \`remain-on-exit on\` step, the option stays \`on\`; only success returns the restore step.

**Expected Output / Refusal**
- No unit witness exists, so none of these outputs has been observed in a run at f41ed2682. A test could check, with a fake tmux: refusal of \`12\` as a pane id; refusal when \`pane_dead\` is \`1\`; the exact order \`set-option @corral_cwd\`, \`set-option remain-on-exit on\`, polling, \`respawn-pane\`; and the 8 s failure while the old pid stays alive.

**Primary witness**: none. No test in the bridge or API packages calls the in-place replacement or the saved-directory option (bounded search), and the upgrade handler that calls them has no test. This contract is a ring gap.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次原地替换，给出 socket、面板 id、工作目录、旧工作进程的 IPC socket 路径，以及以参数列表给出的新命令（由会话模式升级使用）。
- 另有记住面板工作目录的操作：\`set-option -p -t <pane> @corral_cwd <cwd>\`。

**状态与分支**
- 面板 id 不以 \`%\` 开头、工作目录为空或没有参数：\`invalid replacement target\`，不做 tmux 调用。
- \`display-message -p -t <pane> '#{pane_pid}|#{pane_dead}|#{remain-on-exit}'\` 必须得到三个字段，否则为 \`pane identity unavailable\`；pid 必须是大于 1 的整数且 \`pane_dead\` 为 \`0\`，否则为 \`managed worker is no longer running\`。
- 随后把 \`@corral_cwd\` 设为工作目录，并执行 \`set-option -p -t <pane> remain-on-exit on\`。
- 向面板的 pid 发送 SIGTERM；pid 已不存在可以接受，其他失败为 \`stop worker: …\`。
- 每 50 毫秒执行一次 \`display-message -p -t <pane> '#{pane_pid}|#{pane_dead}'\`：pid 变化或字段数不对为 \`pane changed during replacement\`；当 \`pane_dead\` 为 \`1\`、pid 已不存在且旧 IPC 路径已不存在时结束等待；8 秒后以 \`old worker did not exit; pane preserved\` 失败；请求被取消时返回其上下文错误。
- 然后执行 \`respawn-pane -t <pane> -c <cwd> <按 /bin/sh 单引号转义的参数>\`；成功时返回一个恢复步骤，把 \`remain-on-exit\` 设回开始时读到的值。

**边界约束**
- 不注入任何按键，不触碰其他面板或会话。
- 等待有上限：旧进程至多 8 秒，另加每次 tmux 调用 10 秒。
- 在 \`remain-on-exit on\` 之后的任何失败都会让该选项保持 \`on\`；只有成功才返回恢复步骤。

**预期输出与拒收条件**
- 没有单元见证，因此在 f41ed2682 上这些输出都没有在运行中被观察到。测试可以用伪 tmux 检查：以 \`12\` 作为面板 id 被拒收；\`pane_dead\` 为 \`1\` 时被拒收；严格的顺序 \`set-option @corral_cwd\`、\`set-option remain-on-exit on\`、轮询、\`respawn-pane\`；以及旧 pid 一直存活时 8 秒后失败。

**主见证**：无。bridge 与 api 包的测试中（有界检索）没有用例调用原地替换或保存目录选项，调用它们的升级处理也没有测试。本契约是一个环缺口。`,
  },
} satisfies L2;
