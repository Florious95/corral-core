import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-wrong-token-is-refused-and-every-bad-frame-gets-a-precise-error';
import t0 from '@repo/server/internal/api/api_test.go';
import t1 from '@repo/server/internal/api/wire_roundtrip_test.go';
import t2 from '@repo/server/internal/protocol/wire_roundtrip_test.go';
import t3 from '@repo/server/internal/protocol/json_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-refused-frame-is-answered-with-one-code-from-a-closed-set.md',
  title: {
    en: 'A frame the server refuses is answered with one error frame whose code comes from a closed set of seven; only a version mismatch also closes the connection',
    zh: '服务器拒收的帧只用一个错误帧答复，错误码来自七个值的闭集；只有版本不符还会断开连接',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A WebSocket message from the client that the server cannot accept: a text message that fails decoding, a binary message, a decodable frame whose type only the server may send, or a frame that needs a capability the connection did not negotiate.

**State / Branches**
- Text that is not valid JSON, or whose payload does not fit the declared type: \`error\` \`{code:"bad_frame", reason:"malformed frame"}\`.
- Envelope without \`v\`, or with \`v\` 0: \`bad_frame\` with the same reason. This is not treated as a version mismatch.
- \`v\` present but not 1: \`error\` \`{code:"unsupported_version", reason:"unsupported protocol version"}\`, then a close frame with status 1002 (protocol error) and reason \`unsupported version\`.
- Unknown \`type\`, which includes \`pane_mode_changed\` and \`upload_resp\` sent by a client: \`error\` \`{code:"unsupported_type", reason:"unknown frame type"}\`.
- Known type whose payload fails validation (missing \`req_id\`, empty ref, value outside a closed set, empty socket): \`error\` code \`invalid_field\`. The reason is the validation message with its \`protocol: invalid or missing required field: \` prefix removed, so it names the field, for example \`overlay_subscribe socket must be non-empty\`.
- A binary message from the client: \`error\` \`{code:"bad_frame", reason:"binary frames are server-to-client only"}\`. The connection stays open.
- An authenticated client sends a decodable frame that only the server sends (\`auth_ack\`, \`listing\`, \`list_delta\`, \`input_ack\`, \`error\`, \`create_agent_result\`, \`close_session_result\`, \`presence_update\`, \`level2_frame\`, \`level2_heartbeat\`, \`overlay_frame\`, \`notification\`, \`notifications_page\`, and the server-side conversation frames \`conversation_created\`, \`conversation_ready\`, \`conversation_event\`, \`conversation_closed\`): \`error\` \`{code:"unsupported_type", reason:"frame type is not client-to-server"}\`.
- \`notifications_sync\` on a connection that did not negotiate \`notifications_v1\`: \`unsupported_type\` with reason \`notifications capability not negotiated\`. The same rule, with \`conversation capability not negotiated\`, applies to the conversation frames without \`conversation_v1\`.

**Boundary Rules**
- The code set is closed: \`unauthorized\`, \`bad_frame\`, \`invalid_field\`, \`unsupported_version\`, \`unsupported_type\`, \`session_not_found\`, \`internal\`. The codec refuses to emit an \`error\` frame with any other code; \`reason\` is optional.
- One refused frame produces exactly one \`error\` frame and no side effect. The frame is not partly executed.
- Only \`unsupported_version\` ends the connection. After every other refusal the server keeps reading.

**Expected Output / Refusal**
- \`{"v":1,"type":"bogus","payload":{}}\` after auth: code \`unsupported_type\`.
- \`{"v":1,"type"\` (truncated): code \`bad_frame\`, never \`invalid_field\`.
- \`overlay_subscribe\` with \`socket:""\`: code \`invalid_field\`, reason contains \`socket\`.
- An \`error\` frame with code \`boom\` cannot be marshaled; an \`error\` frame with code \`invalid_field\` validates.

**Primary witness**: TestWireRoundTripInvalidFieldDistinctFromBadFrame (api wire_roundtrip_test.go, real WebSocket client) and TestUnknownFrameType (api_test.go), with the codec-level cases TestWireRoundTripErrorCodeInvalidFieldAccepted and TestWireRoundTripOverlaySubscribeValidateNamesSocket (protocol wire_roundtrip_test.go) and the "error unknown code" row of TestMarshalValidatesFirst (json_test.go). All are GREEN in both ledger runs. No test drives the version-mismatch close, the binary-from-client refusal, the server-only-type refusal or the capability gates; those branches come from the code and from a probe run on a scratch copy of f41ed2682.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 客户端发来服务器无法接受的 WebSocket 消息：无法解码的文本消息、二进制消息、只能由服务器发送的类型的可解码帧，或需要本连接未协商的能力的帧。

**状态与分支**
- 不是合法 JSON 的文本，或负载与声明类型不符：\`error\` \`{code:"bad_frame", reason:"malformed frame"}\`。
- 信封没有 \`v\`，或 \`v\` 为 0：同样回复 \`bad_frame\`，原因相同。这不算版本不符。
- 有 \`v\` 但不等于 1：回复 \`error\` \`{code:"unsupported_version", reason:"unsupported protocol version"}\`，随后发送状态码 1002（协议错误）、reason 为 \`unsupported version\` 的关闭帧。
- 未知 \`type\`（包括客户端发来的 \`pane_mode_changed\` 与 \`upload_resp\`）：\`error\` \`{code:"unsupported_type", reason:"unknown frame type"}\`。
- 已知类型但负载校验失败（缺 \`req_id\`、引用为空、取值不在闭集内、socket 为空）：code 为 \`invalid_field\` 的 \`error\`。reason 是去掉前缀 \`protocol: invalid or missing required field: \` 后的校验信息，因此会写出字段名，例如 \`overlay_subscribe socket must be non-empty\`。
- 客户端发来二进制消息：\`error\` \`{code:"bad_frame", reason:"binary frames are server-to-client only"}\`，连接保持打开。
- 已认证的客户端发来只能由服务器发送的可解码帧（\`auth_ack\`、\`listing\`、\`list_delta\`、\`input_ack\`、\`error\`、\`create_agent_result\`、\`close_session_result\`、\`presence_update\`、\`level2_frame\`、\`level2_heartbeat\`、\`overlay_frame\`、\`notification\`、\`notifications_page\`，以及服务器侧的会话对话帧 \`conversation_created\`、\`conversation_ready\`、\`conversation_event\`、\`conversation_closed\`）：\`error\` \`{code:"unsupported_type", reason:"frame type is not client-to-server"}\`。
- 未协商 \`notifications_v1\` 的连接发送 \`notifications_sync\`：回复 \`unsupported_type\`，reason 为 \`notifications capability not negotiated\`。未协商 \`conversation_v1\` 时发送会话对话类帧适用同一规则，reason 为 \`conversation capability not negotiated\`。

**边界约束**
- 错误码是闭集：\`unauthorized\`、\`bad_frame\`、\`invalid_field\`、\`unsupported_version\`、\`unsupported_type\`、\`session_not_found\`、\`internal\`。编解码器拒绝发出其他 code 的 \`error\` 帧；\`reason\` 可省略。
- 每个被拒的帧恰好产生一个 \`error\` 帧，没有任何副作用，也不会被执行一半。
- 只有 \`unsupported_version\` 会结束连接；其他拒绝之后服务器继续读取。

**预期输出与拒收条件**
- 认证后发送 \`{"v":1,"type":"bogus","payload":{}}\`：code 为 \`unsupported_type\`。
- 截断的 \`{"v":1,"type"\`：code 为 \`bad_frame\`，绝不是 \`invalid_field\`。
- \`socket:""\` 的 \`overlay_subscribe\`：code 为 \`invalid_field\`，reason 中包含 \`socket\`。
- code 为 \`boom\` 的 \`error\` 帧无法编码；code 为 \`invalid_field\` 的 \`error\` 帧能通过校验。

**主见证**：TestWireRoundTripInvalidFieldDistinctFromBadFrame（api 包 wire_roundtrip_test.go，真实 WebSocket 客户端）与 TestUnknownFrameType（api_test.go），加上编解码层的 TestWireRoundTripErrorCodeInvalidFieldAccepted、TestWireRoundTripOverlaySubscribeValidateNamesSocket（protocol 包 wire_roundtrip_test.go）以及 TestMarshalValidatesFirst 中的 "error unknown code" 一行（json_test.go），在两次账本运行中均为绿。没有测试驱动版本不符的断开、客户端二进制消息的拒绝、服务器专用类型的拒绝或能力门；这些分支来自代码，以及在 f41ed2682 副本上运行的探针。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
