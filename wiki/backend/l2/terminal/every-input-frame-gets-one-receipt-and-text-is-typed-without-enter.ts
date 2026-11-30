import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/api/api_tmux_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/every-input-frame-gets-one-receipt-and-text-is-typed-without-enter.md',
  title: {
    en: 'Every input frame gets exactly one input_ack; input for an unsubscribed ref is refused first, typed text goes into the pane without Enter, and an empty frame is the Enter',
    zh: '每个输入帧恰好得到一个 input_ack；对未订阅 ref 的输入最先被拒，键入文本进入面板时不带回车，空帧才是回车',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated connection sends \`input\` with \`req_id\` ≥ 1, a non-empty \`ref\`, and at most one of: \`text\` (optionally with \`attachment_path\`), \`keys\`, \`bytes\`.
- The connection's own subscription table; subscriptions are never shared between connections.
- The text limit: \`--max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\`, default \`1048576\`.

**State / Branches** (checked in this order)
1. Frame invalid (\`req_id\` 0, empty ref, more than one group, a key outside the closed set): \`error\` code \`invalid_field\` with the field text as reason; no \`input_ack\`, nothing typed.
2. No live subscription for the ref on this connection, whether the ref is listed, unknown, or was unsubscribed or ended earlier: \`input_ack\` \`ok\` false, \`reason\` \`not_subscribed\`. No catalog lookup and no tmux command happen.
3. Subscribed, but the catalog no longer resolves the ref: \`ok\` false, \`session_not_found\`.
4. The pane is in copy mode: it is left first (copy-mode contract), then delivery continues.
5. \`keys\` non-empty: each named key (\`esc\`, \`ctrl_c\`, \`tab\`, \`up\`, \`down\`, \`left\`, \`right\`, \`backspace\`) is pressed once, in order, with no Enter and no size gate.
6. \`bytes\` non-empty: the raw-input path (raw-input contract, with its own size gate).
7. \`text\` longer than the limit: \`ok\` false, \`too_large\`; nothing typed.
8. \`attachment_path\` non-empty: the image submit path (preview contract).
9. \`text\` non-empty: typed into the pane as literal text, with no Enter; it stays in the CLI's input box as a draft.
10. Everything empty: one bare Enter.
- Delivery failure in 5, 9 or 10: the pane is gone → \`session_not_found\`; any other tmux refusal (dead server, timeout) → \`inject_failed\`.

**Boundary Rules**
- Exactly one \`input_ack\` per valid frame, carrying its \`req_id\`; \`ok\` true carries no reason; \`ok\` false carries one of \`not_subscribed\`, \`session_not_found\`, \`too_large\`, \`inject_failed\` (the protocol also defines \`internal\`, which this handler never sends). A refusal never arrives as an \`error\` frame.
- \`ok\` true means the bytes entered the pane, not that the program consumed them.
- The ack may reach the client before or after the delta that echoes the input.
- Typed text and named keys never carry a trailing Enter; only an empty frame submits.

**Expected Output / Refusal**
- Subscribed \`cat\` pane, text "hello", \`req_id\` 42: \`input_ack\` 42, \`ok\` true.
- Keys \`["esc"]\`, \`req_id\` 44: \`input_ack\` 44 \`ok\` true, and the mirror shows "^[" with no Enter.
- Subscribed \`bash\` pane, text "echo NOENTER_MARK_059": the draft appears in the mirror but no output line holding only the marker; then empty text \`req_id\` 2: \`input_ack\` 2 \`ok\` true and a line break followed by "NOENTER_MARK_059".
- No subscribe, text "x", \`req_id\` 3: \`ok\` false, \`not_subscribed\`; no subscribe, keys \`["esc"]\`, \`req_id\` 7: the same.
- Keys \`["tab"]\` on "no-such-ref", \`req_id\` 8: \`ok\` false, \`not_subscribed\` (not \`session_not_found\`).

**Primary witness**: TestInputAlwaysAcks, TestInputKeysInjectsNamedKey, TestPassthroughNoEnter, TestInputUnsubscribedNotAckedWithReason, TestInputKeysUnsubscribedFailsWithReason and TestInputKeysUnknownRefMatchesTextPrecedence (real tmux, real WebSocket), GREEN in both ledger runs. The text \`too_large\`, \`inject_failed\` and subscribed-but-unresolvable branches have no witness in this suite. The tmux shapes of keys and text belong to the bridge's named-key contract.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接发送 \`input\`，带 \`req_id\` ≥ 1、非空 \`ref\`，以及至多一组：\`text\`（可附 \`attachment_path\`）、\`keys\`、\`bytes\`。
- 该连接自己的订阅表；订阅从不在连接之间共享。
- 文本上限：\`--max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\`，默认 \`1048576\`。

**状态与分支**（按此顺序判断）
1. 帧非法（\`req_id\` 为 0、ref 为空、多于一组、闭集外的键）：\`error\`，code \`invalid_field\`，以字段说明为 reason；不回 \`input_ack\`，什么也不打。
2. 本连接上该 ref 没有活订阅——无论它在目录中、未知、还是曾经订阅后已退订或已结束：\`input_ack\` \`ok\` 为 false，\`reason\` \`not_subscribed\`。不查目录，不执行任何 tmux 命令。
3. 已订阅，但目录已解析不到该 ref：\`ok\` false，\`session_not_found\`。
4. 面板处于 copy-mode：先退出（见 copy-mode 契约），再继续投递。
5. \`keys\` 非空：每个具名键（\`esc\`、\`ctrl_c\`、\`tab\`、\`up\`、\`down\`、\`left\`、\`right\`、\`backspace\`）按顺序各按一次，不带回车，没有大小门槛。
6. \`bytes\` 非空：走原始输入路径（见原始输入契约，自带大小门槛）。
7. \`text\` 超过上限：\`ok\` false，\`too_large\`；什么也不打。
8. \`attachment_path\` 非空：走图片提交路径（见预贴契约）。
9. \`text\` 非空：作为字面文本打进面板，不带回车；它作为草稿留在 CLI 输入框中。
10. 全部为空：一次裸回车。
- 第 5、9、10 步投递失败：面板已不存在 → \`session_not_found\`；其他任何 tmux 拒绝（服务器挂掉、超时）→ \`inject_failed\`。

**边界约束**
- 每个合法帧恰好一个 \`input_ack\`，带其 \`req_id\`；\`ok\` 为 true 时不带 reason；\`ok\` 为 false 时带 \`not_subscribed\`、\`session_not_found\`、\`too_large\`、\`inject_failed\` 之一（协议还定义了 \`internal\`，本处理器从不发送）。拒绝从不以 \`error\` 帧形式出现。
- \`ok\` 为 true 表示字节已进面板，不表示程序已处理。
- 回执可能先于或晚于回显该输入的增量到达客户端。
- 键入文本与具名键绝不附带结尾回车；只有空帧才提交。

**预期输出与拒收条件**
- 已订阅的 \`cat\` 面板，文本 "hello"、\`req_id\` 42：\`input_ack\` 42，\`ok\` true。
- 键 \`["esc"]\`、\`req_id\` 44：\`input_ack\` 44 \`ok\` true，镜像显示 "^["，没有回车。
- 已订阅的 \`bash\` 面板，文本 "echo NOENTER_MARK_059"：镜像中出现草稿，但没有只含标记的输出行；随后空文本 \`req_id\` 2：\`input_ack\` 2 \`ok\` true，镜像中出现换行后跟 "NOENTER_MARK_059"。
- 未订阅，文本 "x"、\`req_id\` 3：\`ok\` false，\`not_subscribed\`；未订阅，键 \`["esc"]\`、\`req_id\` 7：同样。
- 对 "no-such-ref" 发键 \`["tab"]\`、\`req_id\` 8：\`ok\` false，\`not_subscribed\`（不是 \`session_not_found\`）。

**主见证**：TestInputAlwaysAcks、TestInputKeysInjectsNamedKey、TestPassthroughNoEnter、TestInputUnsubscribedNotAckedWithReason、TestInputKeysUnsubscribedFailsWithReason 与 TestInputKeysUnknownRefMatchesTextPrecedence（真实 tmux、真实 WebSocket），两次账本运行均为绿。文本 \`too_large\`、\`inject_failed\` 与已订阅但无法解析这几条分支在本测试集中没有见证。键与文本的 tmux 形状属于桥接层的具名键契约。`,
  },
  scripts: [t0],
} satisfies L2;
