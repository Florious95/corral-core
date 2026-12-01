import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/guirpc/issue89_new_session_test.go';
import t1 from '@repo/server/internal/guirpc/worker_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Only a new_session response that proves a non-cancelled change retires the old transcript, clears the run state and publishes session_reset',
    zh: '只有证明会话确实切换且未被取消的 new_session 响应，才会废弃旧对话记录、清除运行状态并发布 session_reset',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A Pi record \`{"type":"response","command":"new_session","success":…,"data":…}\`, produced by "/new" or "/clear" in the pane console or by a forwarded \`new_session\` command.

**State / Branches**
- \`success\` is true and \`data.cancelled\` is present and exactly false: the response is published (live only), then running, compacting and the queued count are cleared, waiting tool snapshots and the tool rate-limit state are dropped, history is emptied, the truncation point moves to the current seq, \`{"type":"session_reset"}\` is published and retained, and if a turn was running the state file becomes "idle".
- Every other shape publishes only the response and changes nothing else: \`data.cancelled\` true, \`data\` missing, \`data\` null, \`data\` an object without \`cancelled\`, \`cancelled\` null, or \`success\` false.

**Boundary Rules**
- RPC success alone never retires the old transcript; the native change must be proven by \`cancelled:false\`.
- The response keeps its native \`id\`; it is never retained in history.
- A client resuming with an after_seq from before the reset falls below the truncation point and must reset.

**Expected Output / Refusal**
- With one retained user \`message_start\` and a live client: the confirmed shape delivers exactly "response" then "session_reset", and the history afterwards holds the single record \`session_reset\`; each of the six other shapes delivers only "response", and the history still holds the \`message_start\`.
- After \`agent_start\`, \`compaction_start\`, a \`queue_update\` with one steering and one followUp entry, and a tool update, the worker is busy; the confirmed response makes it idle with ready.running false, the last activity callback false and no tool rate-limit entries; a cancelled or data-less response leaves it busy and running.
- After the full fixture turn and a confirmed new_session, a hello with the previous stream and head_seq minus 3 gets reset true and a replay of exactly one \`session_reset\` record.

**Primary witness**: TestIssue89NewSessionRequiresNativeChangeEvidence (7 subcases), TestIssue89ConfirmedNewSessionResetsLiveState (3 subcases) and TestNewSessionResetsHistory, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- Pi 的记录 \`{"type":"response","command":"new_session","success":…,"data":…}\`，由面板控制台中的 "/new" 或 "/clear"，或由转发来的 \`new_session\` 命令产生。

**状态与分支**
- \`success\` 为 true 且 \`data.cancelled\` 存在并恰为 false：先发布该 response（只实时发布），然后清除运行、压缩标记与排队数，丢弃等待中的工具快照与工具限流状态，清空历史，截断点移到当前 seq，发布并保留 \`{"type":"session_reset"}\`；若此前有回合在运行，状态文件变为 "idle"。
- 其他任何形状都只发布 response，其余不变：\`data.cancelled\` 为 true、缺少 \`data\`、\`data\` 为 null、\`data\` 是不含 \`cancelled\` 的对象、\`cancelled\` 为 null，或 \`success\` 为 false。

**边界约束**
- 仅凭 RPC 成功绝不废弃旧对话记录；必须由 \`cancelled:false\` 证明原生确实切换了会话。
- response 保留原生的 \`id\`；它从不进入历史。
- 以重置之前的 after_seq 续接的客户端会落在截断点之下，必须重置。

**预期输出与拒收条件**
- 历史中保留一条用户 \`message_start\` 且有一个实时客户端时：确认形状恰好投递 "response" 与 "session_reset"，之后历史只有 \`session_reset\` 一条；其余六种形状都只投递 "response"，历史中仍是那条 \`message_start\`。
- 依次摄入 \`agent_start\`、\`compaction_start\`、含一条 steering 与一条 followUp 的 \`queue_update\` 以及一条工具更新后，工作进程处于忙碌；确认的响应使其空闲、ready.running 为 false、最后一次活动回调为 false 且工具限流表为空；被取消或不带 data 的响应使其保持忙碌与运行中。
- 摄入完整样本回合并收到确认的 new_session 后，以之前的流标识与 head_seq 减 3 发 hello，得到 reset 为 true，重放恰为一条 \`session_reset\` 记录。

**主见证**：TestIssue89NewSessionRequiresNativeChangeEvidence（7 个子用例）、TestIssue89ConfirmedNewSessionResetsLiveState（3 个子用例）与 TestNewSessionResetsHistory，两次账本运行中均为绿。`,
  },
  scripts: [t0, t1],
} satisfies L2;
