import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/guirpc/worker_test.go';
import t1 from '@repo/server/internal/api/conversation_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A managed Pi worker runs Pi inside its own pane, serves a private socket and state file, keeps the pane a readable console, removes its files on exit, and the listing marks the pane as a Pi conversation',
    zh: '托管的 Pi 工作进程在自己的面板里运行 Pi，提供私有 socket 与状态文件，面板保持为可读的控制台，退出时删除自己的文件，列表把该面板标为 Pi 对话',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

This contract covers the worker process, its files, its console and the listing; what records a client receives is the replay and record-thinning contracts.

**Trigger / Input**
- \`agentmirrord gui-worker <private-dir> <name> [<pi-session-id>]\`, run inside a tmux pane: \`TMUX\` must start with an absolute socket path followed by a comma and \`TMUX_PANE\` must start with "%", else the worker fails with "GUI worker requires a tmux pane".
- Socket clients write a first line \`{"type":"hello",…}\`; a probe hello \`{"type":"hello","probe":true}\` asks only for the ready line.
- Lines typed into the pane's console.

**State / Branches**
- Files: the private directory is created with mode 0700; the socket is \`<dir>/<16 hex>.sock\` and the state file \`<dir>/<16 hex>.state\`, where the 16 hex digits are the start of the SHA-256 of the ref "<socket path with symlinks resolved>" + U+001F + "<pane id>". A stale socket at that path is removed first; the socket gets mode 0600.
- The child is \`pi --mode rpc --name <name>\`, or \`pi --mode rpc --session-id <id>\` when a session id is given; the socket accepts clients only after the first child started.
- The state file holds "idle" or "working" (written through a ".tmp" file and a rename), and "tui" while Pi's own TUI runs.
- A hello must arrive within 5 s and be valid JSON with type "hello", else the connection closes. A probe gets ready and is closed. Any later client line that is not valid JSON closes that connection; valid lines go to Pi's stdin as one line each.
- The pane prints a readable transcript, never JSON: "› <text>" for a user message, assistant text deltas, "⏵ <tool>", "✓ <tool>" or "✗ <tool> failed", and "Request failed: <error>".
- Console lines: plain text becomes \`{"type":"prompt","message":…}\`, with \`"streamingBehavior":"steer"\` while a turn runs; "/compact" becomes compact; "/new" and "/clear" become new_session; "/help" prints help. A bracketed paste between ESC[200~ and ESC[201~ is joined with newlines into one prompt, text typed after the paste end joins it until Enter, and a paste reaching 1 MiB is submitted as is.
- A line on Pi's stdout that is not valid JSON stops the worker. On exit (context cancelled, pane input at EOF, Pi exiting) the child group is terminated and the socket and state file are removed.
- Listing: a pane whose ref has the managed socket (or an in-place upgrade in progress) is listed with \`provider:"pi"\` and \`conversation:true\`; when the state file reads "working" or "idle", \`activity\` is that value and \`health\` is "normal"; any other content leaves the probe's activity.

**Boundary Rules**
- The daemon's GUI directory is \`<state>/gui\` when that path plus "/0123456789abcdef.sock" stays under 100 bytes, else \`<tmp>/corral-gui-<12 hex of SHA-256 of the state directory>\`.
- Readiness means the socket answers a probe hello with a ready line (polled every 50 ms with a 200 ms dial and a 1 s read), not merely that tmux created the pane.

**Expected Output / Refusal**
- With a fake Pi, the worker becomes ready within 5 s; the socket is available and the activity reads "idle"; a hello returns a ready with a non-empty stream; the prompt "ping" yields, in order, response, agent_start, the user message_start, the assistant message_start, a text_delta message_update, the assistant message_end and agent_settled; the pane transcript contains "pong"; after cancellation the socket and the state file no longer exist.
- Console lines "plain", then a paste of "first", "", "  indented", "last" with " and typed" after its end, then a one-line paste "single" produce exactly three prompts: "plain", "first\\n\\n  indented\\nlast and typed", "single".
- With a fake worker socket and a state file reading "working", the listing shows that session with conversation true, provider "pi", activity "working" and health "normal".

**Primary witness**: TestWorkerServesSocketAndCleansUp and TestBracketedPasteIsOnePrompt (worker loop and console, with TestFakePi as the stand-in Pi), and TestListingMarksManagedConversationPanes, all GREEN in both ledger runs. No case exercises the tmux-pane precondition, the 5 s hello timeout or the stdout JSON failure.`,
    zh: `细化 ${parent}，回答 ${scenario}。

本契约只管工作进程本身、其文件、控制台与列表标记；客户端收到哪些记录由重放契约与记录瘦身契约负责。

**触发与输入**
- 在 tmux 面板内运行 \`agentmirrord gui-worker <私有目录> <名称> [<pi 会话 id>]\`：\`TMUX\` 必须以绝对 socket 路径加逗号开头，\`TMUX_PANE\` 必须以 "%" 开头，否则工作进程以 "GUI worker requires a tmux pane" 失败。
- socket 客户端的第一行是 \`{"type":"hello",…}\`；探测用的 \`{"type":"hello","probe":true}\` 只要 ready 行。
- 在面板控制台中输入的行。

**状态与分支**
- 文件：私有目录以 0700 权限创建；socket 为 \`<目录>/<16 位十六进制>.sock\`，状态文件为 \`<目录>/<16 位十六进制>.state\`，这 16 位是 ref（"解析符号链接后的 socket 路径" + U+001F + "面板 id"）的 SHA-256 的开头。该路径上残留的旧 socket 先被删除；socket 权限设为 0600。
- 子进程为 \`pi --mode rpc --name <名称>\`，给出会话 id 时为 \`pi --mode rpc --session-id <id>\`；socket 只在第一个子进程启动后才接受客户端。
- 状态文件内容为 "idle" 或 "working"（先写 ".tmp" 文件再改名），Pi 自己的终端界面运行期间为 "tui"。
- hello 必须在 5 秒内到达，且是 type 为 "hello" 的合法 JSON，否则关闭连接。探测得到 ready 后被关闭。之后客户端的任何一行不是合法 JSON 都会关闭该连接；合法的行逐行写入 Pi 的 stdin。
- 面板打印可读的对话记录，从不显示 JSON：用户消息为 "› <文本>"，助手文本增量，"⏵ <工具>"，"✓ <工具>" 或 "✗ <工具> failed"，以及 "Request failed: <错误>"。
- 控制台输入：普通文本变成 \`{"type":"prompt","message":…}\`，回合运行期间附加 \`"streamingBehavior":"steer"\`；"/compact" 变成 compact；"/new" 与 "/clear" 变成 new_session；"/help" 打印帮助。位于 ESC[200~ 与 ESC[201~ 之间的括号粘贴用换行合并为一条提示，粘贴结束后接着输入的文字并入该提示直到回车，粘贴达到 1 MiB 时原样提交。
- Pi 的 stdout 出现非法 JSON 行时工作进程停止。退出时（上下文取消、面板输入到达 EOF、Pi 退出）终止子进程组，并删除 socket 与状态文件。
- 列表：ref 拥有托管 socket（或原地升级正在进行）的面板以 \`provider:"pi"\` 与 \`conversation:true\` 列出；状态文件读出 "working" 或 "idle" 时，\`activity\` 取该值且 \`health\` 为 "normal"；其他内容则保留探测得到的活动状态。

**边界约束**
- 守护进程的 GUI 目录在 \`<状态目录>/gui\` 加上 "/0123456789abcdef.sock" 不足 100 字节时取该路径，否则取 \`<临时目录>/corral-gui-<状态目录 SHA-256 的前 12 位十六进制>\`。
- 就绪的含义是 socket 对探测 hello 回复了 ready 行（每 50 毫秒轮询一次，拨号 200 毫秒、读取 1 秒），而不只是 tmux 建好了面板。

**预期输出与拒收条件**
- 使用假 Pi 时，工作进程在 5 秒内就绪；socket 可用，活动状态读出 "idle"；hello 返回流标识非空的 ready；提示 "ping" 依次产生 response、agent_start、用户的 message_start、助手的 message_start、text_delta 类 message_update、助手的 message_end 与 agent_settled；面板记录中含 "pong"；取消后 socket 与状态文件都不存在。
- 控制台依次输入 "plain"、一段由 "first"、""、"  indented"、"last" 组成且结束标记后跟 " and typed" 的粘贴、再一段单行粘贴 "single"，恰好产生三条提示："plain"、"first\\n\\n  indented\\nlast and typed"、"single"。
- 给出假工作进程 socket 且状态文件读出 "working" 时，列表中该会话的 conversation 为 true、provider 为 "pi"、activity 为 "working"、health 为 "normal"。

**主见证**：TestWorkerServesSocketAndCleansUp 与 TestBracketedPasteIsOnePrompt（工作进程循环与控制台，以 TestFakePi 充当 Pi），以及 TestListingMarksManagedConversationPanes，两次账本运行中均为绿。没有用例覆盖 tmux 面板前置条件、5 秒的 hello 超时或 stdout 非法 JSON 导致的停止。`,
  },
  scripts: [t0, t1],
} satisfies L2;
