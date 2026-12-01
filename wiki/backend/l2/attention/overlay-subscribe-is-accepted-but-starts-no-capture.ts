import parent from '@native/backend/l1/attention/the-tmux-session-tree-can-be-viewed-while-in-a-session';
import scenario from '@native/backend/e2e/e2e-attention-the-session-tree-opens-as-a-live-overlay-inside-a-session';
import t0 from '@repo/server/internal/api/overlay_test.go';
import t1 from '@repo/server/internal/api/wire_roundtrip_test.go';
import t2 from '@repo/server/internal/protocol/wire_roundtrip_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/overlay-subscribe-is-accepted-but-starts-no-capture.md',
  title: {
    en: 'A valid overlay_subscribe is accepted without an error but starts no capture: no overlay_frame is sent, no scratch session is created and no tmux client is attached',
    zh: '合法的 overlay_subscribe 被接受且不报错，但不启动任何抓屏：不发送 overlay_frame，不创建 scratch 会话，也不挂接 tmux 客户端',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. At f41ed2682 the overlay capture is archived; this contract states what the server does instead of the live tree view its parent describes.

**Trigger / Input**
- \`overlay_subscribe\` \`{socket, rows?, cols?}\` on an authenticated connection.
- \`overlay_unsubscribe\` \`{}\`.

**State / Branches**
- \`socket\` empty or only whitespace: \`error\` code \`invalid_field\` with a reason naming \`socket\` (\`overlay_subscribe socket must be non-empty\`).
- Any non-empty \`socket\`, for example \`/tmp/tmux-1000/default\` or the socket of an existing tmux server: accepted, logged at info level as an archived no-op, and nothing else happens. The connection is not counted as an overlay subscriber, no capture starts, no reply frame is sent.
- \`overlay_unsubscribe\`: accepted with no reply; it changes nothing, because no connection is ever marked as an overlay subscriber.
- An injected overlay capturer is never started: its client count and capture count stay 0.

**Boundary Rules**
- The tmux server named by \`socket\` gains no session named \`am-overlay\` and no attached client, and neither does any other tmux server.
- \`overlay_frame\` stays part of the wire vocabulary (\`seq\` at least 1, \`text\` not blank), but the server never sends one.
- No other frame type is affected; a valid \`overlay_subscribe\` never answers with \`invalid_field\` or \`bad_frame\`.

**Expected Output / Refusal**
- \`{"v":1,"type":"overlay_subscribe","payload":{"socket":""}}\`: \`invalid_field\`, reason contains \`socket\`.
- \`overlay_subscribe\` with \`test-sock\` and a counting capturer: within 400 ms no \`overlay_frame\` and no \`error\` arrive, and after 200 ms the capturer has 0 clients and 0 captures.
- \`overlay_subscribe\` with the socket of a real tmux server that has session \`ovp\`: after 400 ms \`list-sessions\` shows no \`am-overlay\` session and \`list-clients\` is empty. With two servers, subscribing to the first leaves both without clients.

**Primary witness**: the five cases of overlay_test.go (three of them on real tmux servers), TestWireRoundTripOverlaySubscribePathAccepted and TestWireRoundTripInvalidFieldDistinctFromBadFrame (api wire_roundtrip_test.go), and TestWireRoundTripOverlaySubscribeValidateNamesSocket (protocol wire_roundtrip_test.go), all GREEN in both ledger runs. Three overlay_test.go cases carry names from before the archive (TestOverlayLiveFirstFrameWithinProbeWindow, TestOverlayHonorsRequestedSocket, TestOverlayExcludesScratchSession) but assert the no-op behaviour stated here.`,
    zh: `细化 ${parent}，回答 ${scenario}。在 f41ed2682 上浮层抓屏已经归档；本契约陈述服务器实际的行为，而不是父级所描述的实时会话树视图。

**触发与输入**
- 已认证的连接上发送 \`overlay_subscribe\` \`{socket, rows?, cols?}\`。
- 发送 \`overlay_unsubscribe\` \`{}\`。

**状态与分支**
- \`socket\` 为空或只有空白：code 为 \`invalid_field\` 的 \`error\`，reason 写出 \`socket\`（\`overlay_subscribe socket must be non-empty\`）。
- 任何非空的 \`socket\`，例如 \`/tmp/tmux-1000/default\` 或一个现有 tmux 服务器的 socket：被接受，以信息级别记录为「已归档的空操作」，此外什么也不发生。该连接不被计为浮层订阅者，不启动抓屏，也不发送回复帧。
- \`overlay_unsubscribe\`：被接受，没有回复；它不改变任何东西，因为从来没有连接被标记为浮层订阅者。
- 注入的浮层抓屏器从不启动：它的客户端数与抓屏次数都保持为 0。

**边界约束**
- \`socket\` 所指的 tmux 服务器不会多出名为 \`am-overlay\` 的会话，也不会多出挂接的客户端，其他 tmux 服务器同样如此。
- \`overlay_frame\` 仍属于线协议词汇（\`seq\` 至少为 1，\`text\` 不能为空白），但服务器从不发送它。
- 其他帧类型不受影响；合法的 \`overlay_subscribe\` 绝不会得到 \`invalid_field\` 或 \`bad_frame\`。

**预期输出与拒收条件**
- \`{"v":1,"type":"overlay_subscribe","payload":{"socket":""}}\`：\`invalid_field\`，reason 中包含 \`socket\`。
- 以 \`test-sock\` 发送 \`overlay_subscribe\`，使用计数抓屏器：400 毫秒内既没有 \`overlay_frame\` 也没有 \`error\`；200 毫秒后抓屏器的客户端数与抓屏次数都是 0。
- 以一个含会话 \`ovp\` 的真实 tmux 服务器的 socket 发送 \`overlay_subscribe\`：400 毫秒后 \`list-sessions\` 中没有 \`am-overlay\` 会话，\`list-clients\` 为空。有两个服务器时，订阅第一个之后两者都没有客户端。

**主见证**：overlay_test.go 的五个用例（其中三个在真实 tmux 服务器上运行）、TestWireRoundTripOverlaySubscribePathAccepted 与 TestWireRoundTripInvalidFieldDistinctFromBadFrame（api 包 wire_roundtrip_test.go），以及 TestWireRoundTripOverlaySubscribeValidateNamesSocket（protocol 包 wire_roundtrip_test.go），两次账本运行中均为绿。overlay_test.go 中有三个用例沿用归档之前的名字（TestOverlayLiveFirstFrameWithinProbeWindow、TestOverlayHonorsRequestedSocket、TestOverlayExcludesScratchSession），但它们断言的是本契约所述的空操作行为。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
