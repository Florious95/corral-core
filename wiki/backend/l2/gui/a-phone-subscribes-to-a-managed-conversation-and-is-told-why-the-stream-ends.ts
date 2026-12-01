import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/api/conversation_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-phone-subscribes-to-a-managed-conversation-and-is-told-why-the-stream-ends.md',
  title: {
    en: 'A phone subscribes to a managed conversation over its existing connection, receives the worker records unchanged, and is told why the stream ends',
    zh: '手机在现有连接上订阅托管对话，原样收到工作进程的记录，并被告知流结束的原因',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

This contract covers subscribing and how a stream ends; filtering of conversation_command on the same connection is the command contract.

**Trigger / Input**
- The auth frame lists \`conversation_v1\` in \`capabilities\`. The daemon echoes it in \`auth_ack.capabilities\` only when it has a GUI directory; without one the capability is not echoed.
- Client frames \`conversation_subscribe {ref, stream?, after_seq?}\` and \`conversation_unsubscribe {ref}\` on the same authenticated /ws connection.

**State / Branches**
- Any conversation frame (\`conversation_create\`, \`conversation_subscribe\`, \`conversation_unsubscribe\`, \`conversation_command\`) on a connection that did not negotiate the capability: \`error\` with code \`unsupported_type\`.
- The ref has no managed worker socket in the GUI directory (the path exists and is a Unix socket) and no in-place upgrade is running for it: \`conversation_closed {ref, reason:"unavailable"}\` at once.
- The connection already holds 8 subscriptions: \`conversation_closed {reason:"lost"}\`.
- Otherwise the daemon dials the worker socket, writes one hello line \`{"type":"hello","stream":…,"after_seq":…}\`, reads the worker's ready line and sends \`conversation_ready {ref, stream, head_seq, reset, history_truncated, running, server_time_ms, mode}\`, then every worker line \`{"seq":N,"ts":T,"event":{…}}\` as \`conversation_event {ref, seq, ts, event}\`.
- A worker line that does not start with \`{"seq":\` ends the relay.
- The stream ends after ready: if the worker socket still exists (or an upgrade is running) the reason is \`lost\` (resubscribe with \`after_seq\`); if the socket is gone it is \`exited\`. A dial, hello or ready failure is reported as \`exited\`.
- Subscribing again to the same ref replaces the previous relay; \`conversation_unsubscribe\` and closing the connection stop relays without any \`conversation_closed\`.

**Boundary Rules**
- At most 8 subscriptions per connection; dial timeout 3 s; hello write deadline 5 s; one worker line may be up to 32 MiB plus 1024 bytes.
- The event bytes are spliced, never re-encoded: the payload is \`{"ref":<ref>,\` followed by the worker line without its opening brace.
- No second socket or route: the frames ride the terminal mirror's connection and leave its paths untouched.

**Expected Output / Refusal**
- A fake worker holding two records: subscribing with stream "s1" and after_seq 0 yields ready with stream "s1", head_seq 2 and reset false; the worker receives hello with stream "s1"; then an event with seq 1, ts 10 and event exactly \`{"type":"agent_start"}\`, then seq 2.
- The worker closes the connection while its socket stays: \`conversation_closed\` with \`lost\`. After resubscribing, the socket file is removed and the connection closed: \`exited\`.
- A plain terminal pane with no worker: \`unavailable\`.
- A daemon without a GUI directory: auth_ack lacks \`conversation_v1\`, and a subscribe gets \`error\` code \`unsupported_type\`.

**Primary witness**: TestConversationSubscribeRelaysReplayAndCommands, TestConversationSubscribeToTerminalPaneIsUnavailable and TestConversationCapabilityRequiresGUIDir, all GREEN in both ledger runs (a real WebSocket server and a fake worker on a real Unix socket). No case reaches the 8-subscription limit or a dial failure.`,
    zh: `细化 ${parent}，回答 ${scenario}。

本契约只管订阅与流如何结束；同一连接上 conversation_command 的过滤由命令契约负责。

**触发与输入**
- 认证帧的 \`capabilities\` 中列出 \`conversation_v1\`。守护进程只有在拥有 GUI 目录时才在 \`auth_ack.capabilities\` 中回显它；没有 GUI 目录时不回显。
- 在同一条已认证的 /ws 连接上，客户端发送 \`conversation_subscribe {ref, stream?, after_seq?}\` 与 \`conversation_unsubscribe {ref}\`。

**状态与分支**
- 未协商该能力的连接上出现任何对话帧（\`conversation_create\`、\`conversation_subscribe\`、\`conversation_unsubscribe\`、\`conversation_command\`）：回复 \`error\`，代码 \`unsupported_type\`。
- GUI 目录中没有该 ref 的托管工作进程 socket（路径存在且是 Unix socket），也没有针对它的原地升级在进行：立即回复 \`conversation_closed {ref, reason:"unavailable"}\`。
- 该连接已有 8 个订阅：回复 \`conversation_closed {reason:"lost"}\`。
- 否则守护进程拨号到工作进程 socket，写一行 hello \`{"type":"hello","stream":…,"after_seq":…}\`，读取工作进程的 ready 行并发送 \`conversation_ready {ref, stream, head_seq, reset, history_truncated, running, server_time_ms, mode}\`，之后把工作进程的每一行 \`{"seq":N,"ts":T,"event":{…}}\` 作为 \`conversation_event {ref, seq, ts, event}\` 发出。
- 工作进程的某一行不以 \`{"seq":\` 开头时，转发结束。
- ready 之后流结束：工作进程 socket 仍存在（或升级在进行）时原因为 \`lost\`（应带 \`after_seq\` 重订）；socket 已消失时为 \`exited\`。拨号、写 hello 或读 ready 失败报告为 \`exited\`。
- 对同一 ref 再次订阅会替换之前的转发；\`conversation_unsubscribe\` 与关闭连接都会停止转发，且不发送任何 \`conversation_closed\`。

**边界约束**
- 每条连接最多 8 个订阅；拨号超时 3 秒；hello 写入期限 5 秒；工作进程的一行最长 32 MiB 加 1024 字节。
- 事件字节直接拼接、从不重新编码：载荷是 \`{"ref":<ref>,\` 加上去掉开头花括号的工作进程行。
- 不开第二个 socket 或路由：这些帧走终端镜像的同一条连接，不改动镜像路径。

**预期输出与拒收条件**
- 假工作进程持有两条记录：以流标识 "s1"、after_seq 0 订阅，得到流标识 "s1"、head_seq 2、reset 为 false 的 ready；工作进程收到流标识为 "s1" 的 hello；随后是 seq 1、ts 10、事件恰为 \`{"type":"agent_start"}\` 的记录，再是 seq 2。
- 工作进程关闭连接而 socket 仍在：\`conversation_closed\` 原因为 \`lost\`。重新订阅后删除 socket 文件并关闭连接：原因为 \`exited\`。
- 没有工作进程的普通终端面板：\`unavailable\`。
- 没有 GUI 目录的守护进程：auth_ack 中没有 \`conversation_v1\`，订阅得到代码为 \`unsupported_type\` 的 \`error\`。

**主见证**：TestConversationSubscribeRelaysReplayAndCommands、TestConversationSubscribeToTerminalPaneIsUnavailable 与 TestConversationCapabilityRequiresGUIDir，两次账本运行中均为绿（真实 WebSocket 服务器，加一个挂在真实 Unix socket 上的假工作进程）。没有用例触及 8 个订阅的上限或拨号失败。`,
  },
  scripts: [t0],
} satisfies L2;
