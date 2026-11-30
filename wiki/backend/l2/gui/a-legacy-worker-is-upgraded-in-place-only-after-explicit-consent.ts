import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-hands-a-pi-pane-to-the-terminal-ui-and-back-on-the-same-session';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/a-legacy-worker-is-upgraded-in-place-only-after-explicit-consent.md',
  title: {
    en: 'A switch request for a legacy worker is never forwarded to Pi; switching to the TUI first upgrades the worker in place, and only after explicit consent',
    zh: '针对旧版工作进程的切换请求绝不转发给 Pi；切到终端界面必须先原地升级工作进程，且只在明确同意后执行',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Tentative: no case at f41ed2682 drives a legacy switch or an in-place upgrade, so nothing below has run.

**Trigger / Input**
- \`conversation_command\` with a validated \`switch_mode {mode, force}\` on an attached subscription whose worker's ready line carried no mode (a worker that predates switching).

**State / Branches**
- mode "rpc": success with data \`{"mode":"rpc"}\`; the worker is not contacted.
- mode "tui" and force false: success false, data \`{"mode":"rpc","upgrade_required":true}\`, error "此会话的工作进程是旧版本，切换前需原地升级，请确认是否中断未完成任务".
- force true while an upgrade of the same ref runs: "此会话正在升级，请等待模式确认后重试".
- force true: an upgrade transaction owned by the daemon, bounded at 40 s, that survives the client disconnecting:
  - the ref is no longer in the catalog: "会话已不存在，未升级工作进程"; the old worker cannot be reached with a hello: "升级失败（连接旧进程）：…";
  - if that worker now reports mode "rpc" or "tui", the request is forwarded as \`switch_mode {mode, force:true}\` and its answer returned; any other non-empty mode: "工作进程模式不受支持，未转发切换命令";
  - otherwise clear_queue ("升级失败（停止队列）：…"), abort ("升级失败（停止任务）：…"), then get_state, which must report isStreaming, isCompacting and pendingMessageCount ("旧进程未报告完整状态，未置换") and show no work (else data \`{"busy":true}\` with "旧进程仍在运行任务，未置换");
  - get_session_stats must give a valid sessionId and a sessionFile ("旧进程没有可恢复的持久会话身份，未置换"); the session file must exist unless totalMessages is 0 ("旧会话记录尚未持久化，未置换");
  - the pane's process is replaced, keeping pane, ref, socket path and working directory, by \`<daemon executable> gui-worker <GUI dir> <window name> <session id>\` ("升级失败（原地置换）：…"); the new worker must answer within 5 s ("升级失败（新进程就绪，原面板已保留）：…") and be reachable ("升级失败（连接新进程）：…"); its get_session_stats sessionId must equal the old one ("新进程会话身份未对齐，未切换模式"); then \`switch_mode {mode, force:true}\` is sent and its answer returned.
- While the transaction runs: new subscriptions for the ref wait for it; commands get "会话正在原地升级，结果未确认，请稍后重试"; the listing still marks the pane as a conversation; a dropped stream reports \`lost\`, not \`exited\`.

**Boundary Rules**
- A valid Pi session id is 1..128 characters of A–Z, a–z, 0–9, "-", "_" and ".", not starting or ending with "-", "_" or ".".
- Control requests carry ids "upgrade-<unix nanoseconds>-<n>"; only a response with that id counts. A failed response with an empty error becomes "工作进程未确认命令"; a worker that closes first gives "工作进程退出，结果未确认".
- No new pane, ref or socket is created; tasks are interrupted only under force.

**Expected Output / Refusal**
- One \`conversation_event\` without seq whose event is \`{"type":"response","id":<id>,"command":"switch_mode","success":…,"data"?:…,"error"?:…}\`.

**Evidence outside the native graph**: none; the pane replacement step belongs to the bridge's managed-worker replacement contract, which also has no witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

待定：在 f41ed2682 上没有任何用例驱动旧版切换或原地升级，以下内容都未经运行。

**触发与输入**
- 在已接上的订阅上发送经校验的 \`switch_mode {mode, force}\` 类 \`conversation_command\`，而该工作进程的 ready 行不带 mode（早于切换功能的工作进程）。

**状态与分支**
- mode 为 "rpc"：成功，data 为 \`{"mode":"rpc"}\`；不联系工作进程。
- mode 为 "tui" 且 force 为 false：success 为 false，data 为 \`{"mode":"rpc","upgrade_required":true}\`，错误为 "此会话的工作进程是旧版本，切换前需原地升级，请确认是否中断未完成任务"。
- force 为 true 而同一 ref 的升级正在进行："此会话正在升级，请等待模式确认后重试"。
- force 为 true：由守护进程拥有、上限 40 秒、客户端断开也不中断的升级事务：
  - ref 已不在目录中："会话已不存在，未升级工作进程"；无法用 hello 连上旧工作进程："升级失败（连接旧进程）：…"；
  - 若该工作进程此刻报告 mode 为 "rpc" 或 "tui"，请求以 \`switch_mode {mode, force:true}\` 转发并返回其答复；其他非空模式："工作进程模式不受支持，未转发切换命令"；
  - 否则依次 clear_queue（"升级失败（停止队列）：…"）、abort（"升级失败（停止任务）：…"），再 get_state，其中必须报告 isStreaming、isCompacting 与 pendingMessageCount（"旧进程未报告完整状态，未置换"），且显示没有工作（否则 data 为 \`{"busy":true}\`，错误 "旧进程仍在运行任务，未置换"）；
  - get_session_stats 必须给出合法的 sessionId 与 sessionFile（"旧进程没有可恢复的持久会话身份，未置换"）；会话文件必须存在，除非 totalMessages 为 0（"旧会话记录尚未持久化，未置换"）；
  - 面板中的进程被置换为 \`<守护进程可执行文件> gui-worker <GUI 目录> <窗口名> <会话 id>\`，面板、ref、socket 路径与工作目录都不变（"升级失败（原地置换）：…"）；新工作进程必须在 5 秒内应答（"升级失败（新进程就绪，原面板已保留）：…"）且可以连上（"升级失败（连接新进程）：…"）；它的 get_session_stats 中 sessionId 必须与旧的一致（"新进程会话身份未对齐，未切换模式"）；然后发送 \`switch_mode {mode, force:true}\` 并返回其答复。
- 事务进行期间：该 ref 的新订阅等待事务结束；命令得到 "会话正在原地升级，结果未确认，请稍后重试"；列表仍把该面板标为对话；流中断时报告 \`lost\` 而不是 \`exited\`。

**边界约束**
- 合法的 Pi 会话 id 为 1..128 个由 A–Z、a–z、0–9、"-"、"_" 与 "." 组成的字符，且不以 "-"、"_" 或 "." 开头或结尾。
- 控制请求的 id 为 "upgrade-<Unix 纳秒>-<序号>"；只认带该 id 的 response。失败且错误为空的 response 变为 "工作进程未确认命令"；工作进程先关闭连接则为 "工作进程退出，结果未确认"。
- 不新建面板、ref 或 socket；只有在 force 下才中断任务。

**预期输出与拒收条件**
- 一条不带 seq 的 \`conversation_event\`，事件为 \`{"type":"response","id":<id>,"command":"switch_mode","success":…,"data"?:…,"error"?:…}\`。

**原生图谱之外的证据**：无；面板置换这一步属于桥接层的托管进程置换契约，它同样没有见证。`,
  },
} satisfies L2;
