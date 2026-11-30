import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-wrong-token-is-refused-and-every-bad-frame-gets-a-precise-error';
import t0 from '@repo/server/internal/api/api_test.go';
import t1 from '@repo/server/internal/api/create_agent_red_test.go';
import t2 from '@repo/server/internal/protocol/notifications_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-connection-must-present-the-pairing-token-before-any-other-frame.md',
  title: {
    en: 'A connection must authenticate with the pairing token before any other frame is executed; a wrong token gets a rejecting auth_ack and the connection is closed',
    zh: '连接必须先用配对令牌认证，其他帧才会被执行；令牌错误时收到拒绝的 auth_ack，连接随即关闭',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A text frame of type \`auth\` with payload \`{token, capabilities?}\` on a WebSocket connection to \`/ws\`.
- Any other client frame sent on a connection that has not yet been authenticated.

**State / Branches**
- Token accepted (the default validator compares it with the daemon's pairing token): the connection becomes authenticated, is counted as a live client, and gets \`auth_ack\` \`{ok:true, agent_launchers:[…]}\`.
- Capabilities in an accepted \`auth\` are read in request order, each distinct value once. \`notifications_v1\` is echoed in \`auth_ack.capabilities\` only when the daemon has a notification store, and then \`notification_state\` \`{host_id, stream_id, head_seq, retained_from_seq}\` is added. \`conversation_v1\` is echoed only when the structured-conversation socket directory is configured. Any other value is dropped without an error.
- Token refused: \`auth_ack\` \`{ok:false, reason:"invalid token"}\` is queued, then a close frame with status 1008 (policy violation) and reason \`unauthorized\`. The server stops reading the connection.
- A non-auth frame that decodes cleanly before authentication: \`error\` \`{code:"unauthorized", reason:"not authenticated"}\`. The frame is not executed and the connection stays open.
- A frame that fails to decode, sent before authentication, gets the codec error code (\`bad_frame\`, \`unsupported_type\`, \`invalid_field\` or \`unsupported_version\`), not \`unauthorized\`, because decoding runs before the auth gate. An \`auth\` with an empty token is one such frame: it gets \`invalid_field\` and no \`auth_ack\`.

**Boundary Rules**
- \`auth.token\` must be non-empty. \`capabilities\` holds at most 32 entries, each 1 to 64 characters from \`A-Z a-z 0-9 _ - .\`. A violation gets \`invalid_field\`, the connection stays unauthenticated, and no \`auth_ack\` is sent.
- No reply carries the token; the rejection reason is always the fixed string \`invalid token\`.
- An accepted \`auth_ack\` never carries \`reason\`. A rejected one always carries it and never carries \`notification_state\`. The codec refuses to emit either combination.
- \`auth_ack\` is queued before the negotiated capabilities take effect, so a live \`notification\` cannot reach the client ahead of it.
- A second successful \`auth\` on an already authenticated connection is not refused. At f41ed2682 it counts the connection a second time, and the count is never given back (defect row in the folded attachment).

**Expected Output / Refusal**
- Token \`wrong-token\` against \`test-token\`: the client reads \`auth_ack\` with \`ok:false\` and a non-empty \`reason\`, and its next read fails within 5 s because the connection is closed.
- Token \`test-token\` with \`capabilities:["notifications_v1"]\`: \`ok:true\`, exactly four \`agent_launchers\`, \`capabilities\` equal to \`["notifications_v1"]\`, and \`notification_state\` present.
- \`list\` with \`req_id\` 1 before any \`auth\`: \`error\` code \`unauthorized\`.

**Primary witness**: TestAuthBadToken and TestUnauthorizedBeforeAuth (api_test.go, a real WebSocket client against the API handler), with TestAuthGoodToken and TestAuthAckKeepsAgentLaunchersWithNotificationsCapability (create_agent_red_test.go) for the accepted branch. TestAuthCapabilitiesIntersectionShape (protocol notifications_test.go) only shows that an \`auth\` carrying a duplicated capability passes the codec. All are GREEN in both ledger runs. No test asserts the close status 1008, the \`conversation_v1\` branch, the 32-entry and 64-character limits, or the pre-auth codec ordering; those come from the code and from a probe run on a scratch copy of f41ed2682.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 在连到 \`/ws\` 的 WebSocket 连接上发送类型为 \`auth\` 的文本帧，负载为 \`{token, capabilities?}\`。
- 在尚未认证的连接上发送的任何其他客户端帧。

**状态与分支**
- 令牌被接受（默认校验器把它与守护进程的配对令牌比较）：连接变为已认证，计为一个在线客户端，并收到 \`auth_ack\` \`{ok:true, agent_launchers:[…]}\`。
- 被接受的 \`auth\` 中的能力按请求顺序读取，相同的值只算一次。只有守护进程有通知存储时，\`notifications_v1\` 才会回写到 \`auth_ack.capabilities\`，同时附上 \`notification_state\` \`{host_id, stream_id, head_seq, retained_from_seq}\`。只有配置了结构化会话的 socket 目录时，\`conversation_v1\` 才会回写。其他值被丢弃，不报错。
- 令牌被拒：先排队 \`auth_ack\` \`{ok:false, reason:"invalid token"}\`，再排队状态码 1008（违反策略）、reason 为 \`unauthorized\` 的关闭帧。服务器不再读取这条连接。
- 认证之前发来的、能正常解码的非认证帧：回复 \`error\` \`{code:"unauthorized", reason:"not authenticated"}\`。该帧不被执行，连接保持打开。
- 认证之前发来的、无法解码的帧得到编解码错误码（\`bad_frame\`、\`unsupported_type\`、\`invalid_field\` 或 \`unsupported_version\`），而不是 \`unauthorized\`，因为解码在认证门之前执行。令牌为空的 \`auth\` 就属于这种帧：它得到 \`invalid_field\`，不会收到 \`auth_ack\`。

**边界约束**
- \`auth.token\` 必须非空。\`capabilities\` 最多 32 项，每项 1 到 64 个字符，字符取自 \`A-Z a-z 0-9 _ - .\`。违反时回复 \`invalid_field\`，连接保持未认证，不发送 \`auth_ack\`。
- 任何回复都不携带令牌；拒绝原因始终是固定字符串 \`invalid token\`。
- 接受的 \`auth_ack\` 绝不带 \`reason\`；拒绝的 \`auth_ack\` 一定带 \`reason\`，且绝不带 \`notification_state\`。编解码器拒绝发出这两种组合。
- \`auth_ack\` 在协商出的能力生效之前就已排队，因此实时 \`notification\` 不会先于它到达客户端。
- 已认证的连接再次成功发送 \`auth\` 不会被拒绝。在 f41ed2682 上这会让该连接被重复计数，且这份计数永远不会归还（缺陷记录见折叠附件）。

**预期输出与拒收条件**
- 服务器令牌为 \`test-token\`、客户端用 \`wrong-token\`：客户端读到 \`ok:false\`、\`reason\` 非空的 \`auth_ack\`，下一次读取在 5 秒内失败，因为连接已关闭。
- 用 \`test-token\` 且 \`capabilities:["notifications_v1"]\`：\`ok:true\`，\`agent_launchers\` 恰好四项，\`capabilities\` 等于 \`["notifications_v1"]\`，并带有 \`notification_state\`。
- 在任何 \`auth\` 之前发送 \`req_id\` 为 1 的 \`list\`：收到 code 为 \`unauthorized\` 的 \`error\`。

**主见证**：TestAuthBadToken 与 TestUnauthorizedBeforeAuth（api_test.go，真实 WebSocket 客户端对接 API 处理器），接受分支由 TestAuthGoodToken 与 TestAuthAckKeepsAgentLaunchersWithNotificationsCapability（create_agent_red_test.go）见证。TestAuthCapabilitiesIntersectionShape（protocol 包 notifications_test.go）只说明带重复能力的 \`auth\` 能通过编解码。以上在两次账本运行中均为绿。没有测试断言关闭状态码 1008、\`conversation_v1\` 分支、32 项与 64 字符的上限，或认证前的编解码顺序；这些来自代码，以及在 f41ed2682 副本上运行的探针。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
