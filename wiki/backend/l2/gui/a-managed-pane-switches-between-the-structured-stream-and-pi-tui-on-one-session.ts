import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-hands-a-pi-pane-to-the-terminal-ui-and-back-on-the-same-session';
import t0 from '@repo/server/internal/guirpc/worker_test.go';
import t1 from '@repo/server/internal/guirpc/user_switch_guard_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A managed pane switches between the structured stream and Pi's own TUI on the same session, answers only after the new child runs, and never interrupts work without force",
    zh: '托管面板在同一会话上于结构化流与 Pi 自己的终端界面之间切换，新子进程运行后才答复，没有 force 绝不打断进行中的工作',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A socket command \`{"id":…,"type":"switch_mode","mode":"tui"|"rpc","force":bool}\` (the daemon forwards it from \`conversation_command\` after validation). The worker answers with a response \`{"type":"response","id","command":"switch_mode","success","data"?,"error"?}\` published live to every client.

**State / Branches**
- mode not "tui" or "rpc": "unknown mode". Another switch running: "切换正在进行".
- Target equals the current mode: for "rpc" the worker first confirms Pi with get_state (up to 15 s, else "Pi 就绪未确认：…"); then success with data \`{"mode":<target>}\`.
- To "tui": get_state within 15 s (else "Pi 初始化未确认：…"). If busy (a turn running, compaction running or queued input) and force is false: success false, data \`{"mode":<current>,"busy":true}\`, error "当前任务正在运行". With force: clear_queue and abort (3 s each), then wait up to 10 s for idle, else \`{"busy":true}\` with "当前任务未能在时限内停止". Then get_state within 3 s (else "读取会话失败：…").
- To "rpc" from "tui" without force: busy when Pi's current session file ends with a user or toolResult message, or with an assistant message whose stopReason is "toolUse"; then \`{"busy":true}\` with "当前任务正在运行". The current file is the newest *.jsonl in the session directory written since the TUI started whose header cwd equals the worker's cwd, else the recorded session file.
- No session id learned yet: "会话尚未建立，无法切换". Child start failure: "启动失败：…". New RPC child not confirmed by get_state within 15 s: "新 Pi 就绪未确认：…". No start within 10 s: "切换超时".
- During a switch, user input from clients and the console is refused with "会话正在切换，输入未提交"; the worker's own requests still reach Pi.
- While the TUI runs: any client command except switch_mode gets success false with "Pi 正在终端中运行，切回原生对话后再发送"; ready.mode is "tui"; the state file reads "tui"; \`{"type":"worker_mode","mode":"tui"}\` is published live.
- The TUI is \`pi --session-id <id>\` on the pane's tty in the worker's process group, after a terminal reset (alternate screen off, cursor shown, mouse and paste modes off, attributes reset, screen cleared); it is stopped with SIGTERM, then killed after 4 s. Quitting the TUI by itself ends the agent.
- Back to RPC: \`pi --mode rpc --session-id <id>\` on the session the TUI ended on; \`session_reset\` is published and retained, Pi's get_messages are replayed (user and assistant messages as message_start plus message_end, toolResult as tool_execution_end, system skipped), then \`{"type":"worker_mode","mode":"rpc"}\`; the pane prints "— resumed this session (N messages) —".

**Boundary Rules**
- Exactly one child reads the tty at a time; each child is reaped before the next starts. The answer comes only after the new child started.
- Timeouts: 3 s per ordinary request, 15 s for Pi startup, 10 s to settle an abort, 4 s to stop a child, 10 s for the whole hand-over.

**Expected Output / Refusal**
- switch to "tui": success true with data.mode "tui"; the stand-in TUI prints "TUI session=sess-1"; a prompt "p1" gets success false with id "p1"; a probe hello reads mode "tui".
- switch to "rpc": non-response records arrive as session_reset, message_start, message_end, message_start, message_end, worker_mode; the answer is success true with data.mode "rpc"; the TUI printed "TUI restored terminal" (stopped gracefully).
- Session-file busy rule over seven files: header only false; user true; tool use true; tool result true; final assistant false; final assistant followed by a model_change entry false; empty path false. The header of a file with a session entry reads id "x" and cwd "/w".
- With the switching flag set, a user prompt is refused and nothing reaches Pi, a worker get_state goes through, and after the flag clears a prompt reaches Pi.

**Primary witness**: TestSwitchHandsThePaneToPiTUIAndBackOnTheSameSession (real worker, TestFakePi and TestFakeTUI as stand-ins), TestSessionBusyReadsTheLastMessage and TestUserInputCannotRaceModeSwitchButInternalStateCan, all GREEN in both ledger runs. No case drives a busy switch, force, or a timeout.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- socket 命令 \`{"id":…,"type":"switch_mode","mode":"tui"|"rpc","force":bool}\`（守护进程校验后从 \`conversation_command\` 转发）。工作进程以 response \`{"type":"response","id","command":"switch_mode","success","data"?,"error"?}\` 答复，实时发布给所有客户端。

**状态与分支**
- mode 不是 "tui" 或 "rpc"："unknown mode"。已有切换在进行："切换正在进行"。
- 目标与当前模式相同：目标为 "rpc" 时工作进程先用 get_state 确认 Pi（最多 15 秒，否则 "Pi 就绪未确认：…"）；然后成功，data 为 \`{"mode":<目标>}\`。
- 切到 "tui"：15 秒内完成 get_state（否则 "Pi 初始化未确认：…"）。若忙碌（回合在运行、压缩在运行或有排队输入）且 force 为 false：success 为 false，data 为 \`{"mode":<当前>,"busy":true}\`，错误为 "当前任务正在运行"。带 force：依次 clear_queue 与 abort（各 3 秒），再最多等 10 秒直到空闲，否则返回 \`{"busy":true}\` 与 "当前任务未能在时限内停止"。之后 3 秒内完成 get_state（否则 "读取会话失败：…"）。
- 从 "tui" 切回 "rpc" 且不带 force：Pi 当前会话文件以用户或 toolResult 消息结尾，或以 stopReason 为 "toolUse" 的助手消息结尾时视为忙碌，返回 \`{"busy":true}\` 与 "当前任务正在运行"。当前文件是会话目录中自终端界面启动以来写入、且文件头 cwd 等于工作进程 cwd 的最新 *.jsonl，否则为已记录的会话文件。
- 尚未获知会话 id："会话尚未建立，无法切换"。子进程启动失败："启动失败：…"。新的 RPC 子进程 15 秒内未经 get_state 确认："新 Pi 就绪未确认：…"。10 秒内未启动："切换超时"。
- 切换期间，来自客户端与控制台的用户输入以 "会话正在切换，输入未提交" 拒绝；工作进程自己的请求仍能到达 Pi。
- 终端界面运行期间：除 switch_mode 外的任何客户端命令都得到 success 为 false 与 "Pi 正在终端中运行，切回原生对话后再发送"；ready.mode 为 "tui"；状态文件读出 "tui"；实时发布 \`{"type":"worker_mode","mode":"tui"}\`。
- 终端界面是在面板终端上、工作进程的进程组内运行的 \`pi --session-id <id>\`，启动前先重置终端（退出备用屏幕、显示光标、关闭鼠标与粘贴模式、重置属性、清屏）；停止时先发 SIGTERM，4 秒后强杀。用户自己退出终端界面即结束该代理。
- 切回 RPC：在终端界面结束时所处的会话上运行 \`pi --mode rpc --session-id <id>\`；发布并保留 \`session_reset\`，重放 Pi 的 get_messages（用户与助手消息各为 message_start 加 message_end，toolResult 为 tool_execution_end，跳过 system），再发布 \`{"type":"worker_mode","mode":"rpc"}\`；面板打印 "— resumed this session (N messages) —"。

**边界约束**
- 任一时刻只有一个子进程读取终端；每个子进程都在下一个启动前被回收。只有新子进程启动后才答复。
- 超时：普通请求 3 秒，Pi 启动 15 秒，中止后等待空闲 10 秒，停止子进程 4 秒，整个交接 10 秒。

**预期输出与拒收条件**
- 切到 "tui"：success 为 true，data.mode 为 "tui"；替身终端界面打印 "TUI session=sess-1"；提示 "p1" 得到 success 为 false、id 为 "p1"；探测 hello 读到 mode 为 "tui"。
- 切到 "rpc"：非 response 记录依次为 session_reset、message_start、message_end、message_start、message_end、worker_mode；答复为 success 为 true、data.mode 为 "rpc"；终端界面打印了 "TUI restored terminal"（被优雅停止）。
- 七个会话文件上的忙碌判定：只有文件头为 false；用户消息为 true；工具调用为 true；工具结果为 true；最终助手消息为 false；最终助手消息后跟 model_change 条目为 false；空路径为 false。含 session 条目的文件头读出 id 为 "x"、cwd 为 "/w"。
- 置位切换标记时，用户提示被拒绝且没有任何内容到达 Pi，工作进程的 get_state 可以通过；标记清除后提示到达 Pi。

**主见证**：TestSwitchHandsThePaneToPiTUIAndBackOnTheSameSession（真实工作进程，以 TestFakePi 与 TestFakeTUI 为替身）、TestSessionBusyReadsTheLastMessage 与 TestUserInputCannotRaceModeSwitchButInternalStateCan，两次账本运行中均为绿。没有用例驱动忙碌时的切换、force 或超时。`,
  },
  scripts: [t0, t1],
} satisfies L2;
