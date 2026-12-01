import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-agents-a-phone-starts-an-agent-beside-a-session-and-closes-one-pane';
import t0 from '@repo/server/internal/bridge/create_window_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A new agent window is created detached in the anchor session and working directory, and its name is locked against automatic renaming',
    zh: '新的 agent 窗口以后台方式创建在锚点会话与工作目录中，其名称被锁定，不会被自动改名',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A window creation with a socket, a session name, a working directory, a window name and a command given as an argument list (the launcher's argv).

**State / Branches**
- Session or working directory empty after trimming spaces, empty name, or no command arguments: \`tmux: invalid create-window arguments\`, and no tmux call is made.
- Each command argument is single-quoted for \`/bin/sh\` (a \`'\` inside becomes \`'\\''\`) and the quoted arguments are joined by spaces into one command string.
- The target is the session name with \`:\` appended when it does not already end in one.
- \`new-window -d -P -F '#{pane_id}' -t <session>: -c <cwd> -n <name> <command>\`. A reply that is not \`%\` followed by at least one character fails with \`tmux: create-window returned invalid pane id\`.
- Then, in order: \`set-option -w -t <pane> automatic-rename off\`, \`set-option -w -t <pane> allow-rename off\`, \`select-pane -t <pane> -T <name>\`. The first failure is returned.
- Success returns the new pane id.

**Boundary Rules**
- The window is created detached (\`-d\`), so the session's current window does not change.
- Each tmux call is bounded by 10 s.
- Nothing is cleaned up after \`new-window\` succeeded: if a later option call fails the error is returned and the new window stays.

**Expected Output / Refusal**
- In session \`0\` with a scratch working directory, name \`named child\` and command \`sh -c "sleep 30"\`: the result starts with \`%\`, and tmux reports \`#{window_name}|#{pane_title}|#{automatic-rename}|#{allow-rename}\` as \`named child|named child|0|0\` for that pane.

**Primary witness**: TestCreateWindowPinsNameAndDisablesAutomaticRename (create_window_test.go, real tmux), GREEN in both ledger runs. No case covers the argument refusal, the invalid-pane-id reply or a failing option call.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次窗口创建，给出 socket、会话名、工作目录、窗口名，以及以参数列表给出的命令（启动器的 argv）。

**状态与分支**
- 会话或工作目录去掉空格后为空、名称为空、或没有命令参数：\`tmux: invalid create-window arguments\`，不做任何 tmux 调用。
- 每个命令参数按 \`/bin/sh\` 单引号转义（其中的 \`'\` 变成 \`'\\''\`），转义后的参数以空格连接成一个命令串。
- 目标为会话名；不以 \`:\` 结尾时补上 \`:\`。
- \`new-window -d -P -F '#{pane_id}' -t <session>: -c <cwd> -n <name> <command>\`。回复不是 \`%\` 后跟至少一个字符时，以 \`tmux: create-window returned invalid pane id\` 失败。
- 然后依次执行：\`set-option -w -t <pane> automatic-rename off\`、\`set-option -w -t <pane> allow-rename off\`、\`select-pane -t <pane> -T <name>\`。返回第一个失败。
- 成功时返回新面板 id。

**边界约束**
- 窗口以后台方式创建（\`-d\`），会话当前窗口不变。
- 每次 tmux 调用以 10 秒为上限。
- \`new-window\` 成功后不做任何清理：之后的选项调用失败时返回错误，新窗口保留。

**预期输出与拒收条件**
- 在会话 \`0\` 中，以临时工作目录、名称 \`named child\`、命令 \`sh -c "sleep 30"\` 创建：结果以 \`%\` 开头，tmux 对该面板报告 \`#{window_name}|#{pane_title}|#{automatic-rename}|#{allow-rename}\` 为 \`named child|named child|0|0\`。

**主见证**：TestCreateWindowPinsNameAndDisablesAutomaticRename（create_window_test.go，真实 tmux），两次账本运行均为绿。没有用例覆盖参数拒收、无效面板 id 回复或选项调用失败。`,
  },
  scripts: [t0],
} satisfies L2;
