import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/guirpc/worker_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-worker-strips-what-the-phone-never-renders-and-cancels-pi-dialogs.md',
  title: {
    en: "The worker thins each Pi record to what the phone renders, rate-limits tool snapshots, and answers Pi's dialog requests with a cancellation",
    zh: '工作进程把每条 Pi 记录瘦身到手机会渲染的内容，限制工具快照的频率，并以取消答复 Pi 的对话框请求',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

This contract covers what each record contains and which records never exist for clients; which records a reconnecting client receives is the replay contract.

**Trigger / Input**
- Each JSON line Pi writes on stdout while the structured child runs.

**State / Branches**
- Dropped entirely: \`message_start\` and \`message_end\` whose \`message.role\` is "system" or "toolResult"; \`turn_start\` and \`turn_end\`; \`extension_ui_request\` whose \`method\` is not confirm, select, input, editor or notify (status, widget and title chrome); responses whose \`id\` starts with "worker:" (answers to the worker's own requests).
- \`message_update\`: the \`usage\` field is removed.
- \`agent_end\`: only \`type\` and \`willRetry\` are kept.
- \`response\` to \`get_commands\`: \`data.commands[]\` keeps only name, description and source. To \`get_state\`: \`data\` keeps model (id, name, provider, reasoning), thinkingLevel, isStreaming, isCompacting, sessionName, messageCount and pendingMessageCount. To \`get_available_models\`: \`data.models[]\` keeps id, name, provider, reasoning. To \`set_model\`: \`data\` is that one model summary. A record that fails to parse is passed unchanged; a failed response keeps its error.
- \`tool_execution_update\`: per \`toolCallId\`, at most one is published every 150 ms; within the window only the newest snapshot is kept and published when the window ends; the \`tool_execution_end\` of that call discards a waiting snapshot.
- \`extension_ui_request\` with method confirm, select, input or editor: the worker writes \`{"type":"extension_ui_response","id":<id>,"cancelled":true}\` to Pi at once and still publishes the request; notify is published.
- Any other record type is published unchanged.
- Run state: \`agent_start\` sets running (state file "working"), \`agent_settled\` clears it and compaction (state file "idle"); \`compaction_start\`/\`compaction_end\` toggle compacting; \`queue_update\` sets the queued count to the length of steering plus followUp.

**Boundary Rules**
- No dialog is ever left waiting and none is approved on the user's behalf; no command lets a client answer one.
- The 150 ms window is per tool call, not global.

**Expected Output / Refusal**
- Over the pinned Pi 1.0.0 tool turn, the live stream contains a text_delta \`message_update\` without "usage", an \`agent_settled\`, an \`agent_end\` without "messages", and a get_commands response without "sourceInfo".
- The pinned available-models response projects exactly to \`{"id":"a","type":"response","command":"get_available_models","success":true,"data":{"models":[{"id":"probe-reasoner","name":"Probe Reasoner","provider":"probe","reasoning":true},{"id":"probe-plain","name":"Probe Plain","provider":"probe"}]}}\`; a set_model response drops baseUrl and cost; a failed set_model with error "No API key for provider" is unchanged.
- \`{"type":"extension_ui_request","id":"d1","method":"confirm","title":"Allow?"}\` makes the worker write a line containing \`"cancelled":true\` and \`"id":"d1"\` to Pi.
- Snapshots "a", "ab", "abc" within one window reach a live client as "a" at once and "abc" when the window ends; "abcd" arriving less than 150 ms later is held and then discarded by the end record, so the client sees "a,abc,tool_execution_end" (the case also accepts "a,abc,abcd,tool_execution_end", for a pause that outlasts the window).

**Primary witness**: TestLiveStreamCarriesDeltasWithoutUsage, TestModelResponsesAreSlimmed, TestDialogRequestsAreCancelledNeverLeftWaiting, TestToolUpdatesAreRateLimitedAndSupersededByEnd and TestReplayIsCompactedProjectionOfRealPiTurn, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

本契约只管每条记录包含什么、哪些记录对客户端根本不存在；重新接入的客户端收到哪些记录由重放契约负责。

**触发与输入**
- 结构化子进程运行期间，Pi 在 stdout 上写出的每一行 JSON。

**状态与分支**
- 整条丢弃：\`message.role\` 为 "system" 或 "toolResult" 的 \`message_start\` 与 \`message_end\`；\`turn_start\` 与 \`turn_end\`；\`method\` 不是 confirm、select、input、editor 或 notify 的 \`extension_ui_request\`（状态栏、小部件与标题装饰）；\`id\` 以 "worker:" 开头的 response（对工作进程自身请求的答复）。
- \`message_update\`：删除 \`usage\` 字段。
- \`agent_end\`：只保留 \`type\` 与 \`willRetry\`。
- 对 \`get_commands\` 的 response：\`data.commands[]\` 只保留 name、description 与 source。对 \`get_state\`：\`data\` 保留 model（id、name、provider、reasoning）、thinkingLevel、isStreaming、isCompacting、sessionName、messageCount 与 pendingMessageCount。对 \`get_available_models\`：\`data.models[]\` 保留 id、name、provider、reasoning。对 \`set_model\`：\`data\` 是那一个模型摘要。解析失败的记录原样通过；失败的 response 保留其错误。
- \`tool_execution_update\`：每个 \`toolCallId\` 每 150 毫秒最多发布一条；窗口内只保留最新快照，窗口结束时发布；该调用的 \`tool_execution_end\` 丢弃正在等待的快照。
- method 为 confirm、select、input 或 editor 的 \`extension_ui_request\`：工作进程立即向 Pi 写入 \`{"type":"extension_ui_response","id":<id>,"cancelled":true}\`，请求本身仍会发布；notify 照常发布。
- 其他任何类型的记录原样发布。
- 运行状态：\`agent_start\` 置为运行中（状态文件 "working"），\`agent_settled\` 清除运行与压缩标记（状态文件 "idle"）；\`compaction_start\`/\`compaction_end\` 切换压缩标记；\`queue_update\` 把排队数设为 steering 与 followUp 的长度之和。

**边界约束**
- 任何对话框都不会被悬挂，也不会代替用户批准；客户端没有任何命令可以回答对话框。
- 150 毫秒窗口按工具调用计算，不是全局的。

**预期输出与拒收条件**
- 在固定的 Pi 1.0.0 工具回合上，实时流包含不含 "usage" 的 text_delta 类 \`message_update\`、一条 \`agent_settled\`、不含 "messages" 的 \`agent_end\`，以及不含 "sourceInfo" 的 get_commands response。
- 固定的可用模型 response 精确投影为 \`{"id":"a","type":"response","command":"get_available_models","success":true,"data":{"models":[{"id":"probe-reasoner","name":"Probe Reasoner","provider":"probe","reasoning":true},{"id":"probe-plain","name":"Probe Plain","provider":"probe"}]}}\`；set_model response 去掉 baseUrl 与 cost；错误为 "No API key for provider" 的失败 set_model 原样保留。
- \`{"type":"extension_ui_request","id":"d1","method":"confirm","title":"Allow?"}\` 使工作进程向 Pi 写入一行同时含 \`"cancelled":true\` 与 \`"id":"d1"\` 的内容。
- 同一窗口内的快照 "a"、"ab"、"abc" 到达实时客户端时，"a" 立即发出，"abc" 在窗口结束时发出；不到 150 毫秒后到达的 "abcd" 被暂存，随后被结束记录丢弃，客户端看到 "a,abc,tool_execution_end"（停顿超过一个窗口时用例也接受 "a,abc,abcd,tool_execution_end"）。

**主见证**：TestLiveStreamCarriesDeltasWithoutUsage、TestModelResponsesAreSlimmed、TestDialogRequestsAreCancelledNeverLeftWaiting、TestToolUpdatesAreRateLimitedAndSupersededByEnd 与 TestReplayIsCompactedProjectionOfRealPiTurn，两次账本运行中均为绿。`,
  },
  scripts: [t0],
} satisfies L2;
