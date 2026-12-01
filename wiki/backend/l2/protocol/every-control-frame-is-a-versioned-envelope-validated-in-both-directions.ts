import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-wrong-token-is-refused-and-every-bad-frame-gets-a-precise-error';
import t0 from '@repo/server/internal/protocol/json_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/every-control-frame-is-a-versioned-envelope-validated-in-both-directions.md',
  title: {
    en: 'Every control frame is one JSON envelope with v equal to 1, a known type and a payload that is validated before it is sent and after it is received',
    zh: '每个控制帧都是一个 JSON 信封：v 等于 1、type 已知、负载在发送前和接收后都经过校验',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Encoding: a typed control-frame value handed to the frame encoder.
- Decoding: one complete WebSocket text message handed to the frame decoder.

**State / Branches**
- Encode: the payload is validated first. An invalid payload is refused and nothing is produced. A valid one becomes \`{"v":1,"type":"<type>","payload":{…}}\`, where \`type\` is derived from the value, never supplied separately.
- Decode, in order: not JSON, or a \`payload\` that is not an object of the declared type → malformed payload; \`v\` absent or 0 → missing version; \`v\` not 1 → unsupported version; \`type\` empty → invalid field; \`type\` unknown → unknown type; otherwise the payload is decoded into the type and validated, and a failed validation is an invalid field.
- \`payload\` omitted: decoded as the zero value and then validated, so \`{"v":1,"type":"auth"}\` fails (empty token) while \`{"v":1,"type":"list_delta","payload":{"seq":1}}\` decodes to an empty delta.
- \`pane_mode_changed\` can be encoded (server to client) but is absent from the decode table, so a client sending it gets unknown type. \`upload_resp\` is an HTTP body, not a frame, and also decodes as unknown type.

**Boundary Rules**
- Unknown fields in the envelope or in the payload are ignored; an unknown \`type\` is always an error.
- The decoder returns either a frame or an error, never both and never neither; a returned frame has already passed validation.
- Each failure wraps one sentinel, so callers classify it by error identity: malformed payload, missing version, unsupported version, unknown type, invalid field.
- Per-type rules this contract pins: \`auth.token\` non-empty; an \`auth_ack\` carries \`reason\` exactly when \`ok\` is false; an \`error\` code is in the closed set of seven. The rules of the terminal, catalog, agent and notification frames are stated in their own contracts.
- Named keys form a closed set of eight: \`esc\`, \`ctrl_c\`, \`tab\`, \`up\`, \`down\`, \`left\`, \`right\`, \`backspace\`; any other key fails validation in both directions.

**Expected Output / Refusal**
- \`List{req_id:1}\` encodes to text containing \`"v":1\` and \`"type":"list"\`.
- Every frame of the round-trip table (auth, auth_ack, list, listing, list_delta, subscribe, unsubscribe, input, input_ack, scrollback, resize, error, level2_*, overlay_*) decodes back equal, field for field.
- \`{"type":"list","payload":{"req_id":1}}\` → missing version; \`{"v":2,…}\` → unsupported version; \`{"v":1,"type":"nope",…}\` → unknown type; \`{"v":1,"type":"",…}\` → invalid field; \`{"v":1,\` → malformed payload; \`{"v":1,"type":"auth","payload":"notanobject"}\` → malformed payload.
- \`{"v":1,"type":"list","future_header":42,"payload":{"req_id":3,"future_payload":true}}\` decodes to \`List{req_id:3}\`.
- Encoding \`Auth{}\`, \`List{}\`, an \`auth_ack\` rejected without reason or accepted with one, or an \`error\` with code \`boom\` is refused.

**Primary witness**: TestUnmarshalRedPaths, TestMarshalValidatesFirst, TestControlFramesRoundTrip, TestMarshalEnvelopeShape, TestUnmarshalIgnoresUnknownFields, TestUnmarshalWithNoPayload, TestUploadRespIsNotAFrame, TestPaneModeChangedIsServerToClientOnly and TestPaneModeChangedMarshal (json_test.go), all GREEN in both ledger runs. The same file also holds frame-specific cases (session axes, scroll wheel, attach preview, input exclusivity) that other contracts cite.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 编码：把一个带类型的控制帧值交给帧编码器。
- 解码：把一条完整的 WebSocket 文本消息交给帧解码器。

**状态与分支**
- 编码：先校验负载。非法负载被拒绝，不产生任何输出。合法负载变成 \`{"v":1,"type":"<type>","payload":{…}}\`，其中 \`type\` 由值本身推导，不单独提供。
- 解码依次检查：不是 JSON，或 \`payload\` 不是声明类型的对象 → 负载格式错误；没有 \`v\` 或 \`v\` 为 0 → 缺少版本；\`v\` 不等于 1 → 版本不支持；\`type\` 为空 → 字段非法；\`type\` 未知 → 未知类型；否则把负载解码为该类型并校验，校验失败为字段非法。
- 省略 \`payload\`：按零值解码后再校验，所以 \`{"v":1,"type":"auth"}\` 失败（令牌为空），而 \`{"v":1,"type":"list_delta","payload":{"seq":1}}\` 解码为一个空增量。
- \`pane_mode_changed\` 可以编码（服务器发往客户端），但不在解码表中，所以客户端发送它会得到未知类型。\`upload_resp\` 是 HTTP 响应体而不是帧，解码时同样是未知类型。

**边界约束**
- 信封和负载中的未知字段被忽略；未知的 \`type\` 一律是错误。
- 解码器要么返回帧，要么返回错误，既不会两者都返回，也不会两者都不返回；返回的帧已经通过校验。
- 每种失败都包装一个哨兵错误，调用方按错误身份分类：负载格式错误、缺少版本、版本不支持、未知类型、字段非法。
- 本契约固定的逐类型规则：\`auth.token\` 非空；\`auth_ack\` 仅在 \`ok\` 为 false 时带 \`reason\`；\`error\` 的 code 属于七个值的闭集。终端、目录、agent 与通知类帧的规则写在各自的契约里。
- 命名键是八个值的闭集：\`esc\`、\`ctrl_c\`、\`tab\`、\`up\`、\`down\`、\`left\`、\`right\`、\`backspace\`；其他键在两个方向上都校验失败。

**预期输出与拒收条件**
- \`List{req_id:1}\` 编码后的文本包含 \`"v":1\` 与 \`"type":"list"\`。
- 往返表中的每种帧（auth、auth_ack、list、listing、list_delta、subscribe、unsubscribe、input、input_ack、scrollback、resize、error、level2_*、overlay_*）解码后与原值逐字段相等。
- \`{"type":"list","payload":{"req_id":1}}\` → 缺少版本；\`{"v":2,…}\` → 版本不支持；\`{"v":1,"type":"nope",…}\` → 未知类型；\`{"v":1,"type":"",…}\` → 字段非法；\`{"v":1,\` → 负载格式错误；\`{"v":1,"type":"auth","payload":"notanobject"}\` → 负载格式错误。
- \`{"v":1,"type":"list","future_header":42,"payload":{"req_id":3,"future_payload":true}}\` 解码为 \`List{req_id:3}\`。
- 编码 \`Auth{}\`、\`List{}\`、没有 reason 的拒绝 \`auth_ack\`、带 reason 的接受 \`auth_ack\`，或 code 为 \`boom\` 的 \`error\`，都会被拒绝。

**主见证**：json_test.go 中的 TestUnmarshalRedPaths、TestMarshalValidatesFirst、TestControlFramesRoundTrip、TestMarshalEnvelopeShape、TestUnmarshalIgnoresUnknownFields、TestUnmarshalWithNoPayload、TestUploadRespIsNotAFrame、TestPaneModeChangedIsServerToClientOnly 与 TestPaneModeChangedMarshal，两次账本运行中均为绿。同一文件还包含被其他契约引用的逐帧用例（会话四轴、滚轮、预贴图片、输入互斥）。`,
  },
  scripts: [t0],
} satisfies L2;
