import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/api/api_tmux_test.go';
import t1 from '@repo/server/internal/api/input_leaves_desk_copy_mode_test.go';
import t2 from '@repo/server/internal/api/whole_message_input_test.go';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/every-input-frame-gets-one-ack-and-a-sent-message-enters-the-pane-whole.md',
  title: {
    en: 'Every input frame gets exactly one input_ack, input for an unsubscribed ref is refused first, and a sent message enters the pane whole and is submitted with one Enter',
    zh: '每个输入帧恰好得到一个 input_ack；对未订阅 ref 的输入最先被拒；发送的消息整条进入面板，并以一次回车提交',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated connection sends \`input\` with \`req_id\` ≥ 1, a non-empty \`ref\`, and at most one of: \`text\` (optionally with \`attachment_path\`), \`keys\`, \`bytes\`. A sent message is one \`text\` frame holding the whole message, its line breaks included.
- The connection's own subscription table; subscriptions are never shared between connections.
- The text limit: \`--max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\`, default \`1048576\`.

**State / Branches** (checked in this order)
1. Frame invalid (\`req_id\` 0, empty ref, more than one group, a key outside the closed set): \`error\` code \`invalid_field\` with the field text as reason; no \`input_ack\`, nothing typed.
2. No live subscription for the ref on this connection, whether the ref is listed, unknown, or was unsubscribed or ended earlier: \`input_ack\` \`ok\` false, \`reason\` \`not_subscribed\`. No catalog lookup and no tmux command happen.
3. Subscribed, but the catalog no longer resolves the ref: \`ok\` false, \`session_not_found\`.
4. The pane reports \`#{pane_in_mode}\` 1 (copy mode entered at the desk; the server itself enters no mode): \`send-keys -X -t <pane> cancel\`; when that succeeds, exactly one \`pane_mode_changed\` {\`in_copy_mode\`: false} and a binary snapshot (kind 1) of the normal screen with the normal cursor are sent, then delivery continues. A failed mode read or cancel is ignored and the input goes ahead.
5. \`keys\` non-empty: each named key (\`esc\`, \`ctrl_c\`, \`tab\`, \`up\`, \`down\`, \`left\`, \`right\`, \`backspace\`) is pressed once, in order, with no Enter and no size gate.
6. \`bytes\` non-empty: the raw-input path (raw-input contract, with its own size gate).
7. \`text\` longer than the limit: \`ok\` false, \`too_large\`; nothing typed.
8. \`attachment_path\` non-empty: the image submit path (preview contract).
9. \`text\` non-empty: the bridge's whole-message delivery. CR bytes are removed; a message holding a line break goes in as one bracketed paste, so each line break stays a line break inside the agent's input; any other message goes in as one literal; then exactly one Enter submits it. At f41ed2682 this branch instead types the text as one \`send-keys -l\` literal with no Enter and leaves it as a draft, which is the drift that keeps this contract tentative.
10. Everything empty: one bare Enter.
- Delivery failure in 5, 9 or 10: the pane is gone → \`session_not_found\`; any other tmux refusal (dead server, timeout) → \`inject_failed\`.

**Boundary Rules**
- Exactly one \`input_ack\` per valid frame, carrying its \`req_id\`; \`ok\` true carries no reason; \`ok\` false carries one of \`not_subscribed\`, \`session_not_found\`, \`too_large\`, \`inject_failed\` (the protocol also defines \`internal\`, which this handler never sends). A refusal never arrives as an \`error\` frame.
- \`ok\` true means the bytes entered the pane, not that the program consumed them.
- The ack may reach the client before or after the delta that echoes the input.
- A sent message is submitted exactly once: one Enter after the whole message and none inside it. Its line breaks never submit it early. Named keys never carry an Enter.
- No input puts a pane into copy mode; branch 4 only leaves a mode the pane was already in.

**Expected Output / Refusal**
- Subscribed \`cat\` pane, text "hello", \`req_id\` 42: \`input_ack\` 42, \`ok\` true.
- Keys \`["esc"]\`, \`req_id\` 44: \`input_ack\` 44 \`ok\` true, and the mirror shows "^[" with no Enter.
- Subscribed \`bash\` pane, one text frame "echo NOENTER_MARK_059": \`input_ack\` \`ok\` true and an output line holding only the marker, with no further frame. At f41ed2682 the marker stays a draft until an empty frame follows.
- A pane whose program turns bracketed paste on and records every byte it receives, three text frames in turn: "one line" → exactly "one line" then one CR; "MULTI_A_1" CR LF "MULTI_B_2" → exactly ESC \`[200~\`, "MULTI_A_1", CR, "MULTI_B_2", ESC \`[201~\`, then one CR (the message's own CR removed; tmux writes the line break as CR inside the paste); an empty text → one CR. Each frame gets \`input_ack\` \`ok\` true.
- Text limit lowered to 16, a 17-byte text: \`ok\` false, \`too_large\`, and the pane receives nothing; a following text "Z" arrives alone as "Z" then one CR.
- No subscribe, text "x", \`req_id\` 3: \`ok\` false, \`not_subscribed\`; no subscribe, keys \`["esc"]\`, \`req_id\` 7: the same.
- Keys \`["tab"]\` on "no-such-ref", \`req_id\` 8: \`ok\` false, \`not_subscribed\` (not \`session_not_found\`).
- A 40x10 pane put into copy mode five rows up by a tmux command, then text "x": the pane leaves copy mode, exactly one \`pane_mode_changed\` {\`in_copy_mode\`: false} is sent, the snapshot before the ack equals the normal screen with the normal cursor, and the ack is \`ok\` true.

**Primary witness**: TestInputAlwaysAcks, TestInputKeysInjectsNamedKey, TestInputUnsubscribedNotAckedWithReason, TestInputKeysUnsubscribedFailsWithReason and TestInputKeysUnknownRefMatchesTextPrecedence (api_tmux_test.go, real tmux, real WebSocket), GREEN in both ledger runs. Branches 9 and 10 and the text \`too_large\` branch: TestWholeMessageTextRunsOnceFromOneFrame, TestWholeMessageBytesReachThePaneExactly and TestWholeMessageTooLargeTypesNothing (whole_message_input_test.go, real tmux, a byte-recording pane). Branch 4: TestInputExitCopyModePushesNormalScreen (input_leaves_desk_copy_mode_test.go), which now also requires exactly one \`pane_mode_changed\`. These four are RED at f41ed2682 (the text stays an unsubmitted draft, and branch 4 sends \`pane_mode_changed\` false twice) and GREEN once the backend route change is applied; the contract stays tentative until that change lands. TestPassthroughNoEnter, which asserted the unsubmitted draft, is retired; the first two whole-message cases replace it. The \`inject_failed\` and subscribed-but-unresolvable branches have no witness in these files.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接发送 \`input\`，带 \`req_id\` ≥ 1、非空 \`ref\`，以及至多一组：\`text\`（可附 \`attachment_path\`）、\`keys\`、\`bytes\`。一条发送的消息就是一个装着整条消息（含其中换行）的 \`text\` 帧。
- 该连接自己的订阅表；订阅从不在连接之间共享。
- 文本上限：\`--max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\`，默认 \`1048576\`。

**状态与分支**（按此顺序判断）
1. 帧非法（\`req_id\` 为 0、ref 为空、多于一组、闭集外的键）：\`error\`，code \`invalid_field\`，以字段说明为 reason；不回 \`input_ack\`，什么也不打。
2. 本连接上该 ref 没有活订阅——无论它在目录中、未知、还是曾经订阅后已退订或已结束：\`input_ack\` \`ok\` 为 false，\`reason\` \`not_subscribed\`。不查目录，不执行任何 tmux 命令。
3. 已订阅，但目录已解析不到该 ref：\`ok\` false，\`session_not_found\`。
4. 面板报告 \`#{pane_in_mode}\` 为 1（复制模式由桌面端进入；服务端自己不进入任何模式）：执行 \`send-keys -X -t <pane> cancel\`；成功时恰好发送一个 \`pane_mode_changed\` {\`in_copy_mode\`: false} 与一份正常屏幕及正常光标位置的二进制快照（kind 1），然后继续投递。读模式或退出失败都被忽略，输入照常进行。
5. \`keys\` 非空：每个具名键（\`esc\`、\`ctrl_c\`、\`tab\`、\`up\`、\`down\`、\`left\`、\`right\`、\`backspace\`）按顺序各按一次，不带回车，没有大小门槛。
6. \`bytes\` 非空：走原始输入路径（见原始输入契约，自带大小门槛）。
7. \`text\` 超过上限：\`ok\` false，\`too_large\`；什么也不打。
8. \`attachment_path\` 非空：走图片提交路径（见预贴契约）。
9. \`text\` 非空：走桥接层的整条消息投递。删除 CR 字节；含换行的消息以一次括号粘贴送入，每个换行在 agent 的输入中仍是换行；其他消息作为一个字面量送入；最后恰好一次回车提交。在 f41ed2682 上，这一分支却把文本作为一次 \`send-keys -l\` 字面量键入、不带回车，留作草稿；这一漂移使本契约保持 tentative。
10. 全部为空：一次裸回车。
- 第 5、9、10 步投递失败：面板已不存在 → \`session_not_found\`；其他任何 tmux 拒绝（服务器挂掉、超时）→ \`inject_failed\`。

**边界约束**
- 每个合法帧恰好一个 \`input_ack\`，带其 \`req_id\`；\`ok\` 为 true 时不带 reason；\`ok\` 为 false 时带 \`not_subscribed\`、\`session_not_found\`、\`too_large\`、\`inject_failed\` 之一（协议还定义了 \`internal\`，本处理器从不发送）。拒绝从不以 \`error\` 帧形式出现。
- \`ok\` 为 true 表示字节已进面板，不表示程序已处理。
- 回执可能先于或晚于回显该输入的增量到达客户端。
- 一条发送的消息恰好提交一次：整条消息之后一次回车，消息内部没有回车。消息里的换行绝不提前提交。具名键绝不附带回车。
- 任何输入都不让面板进入复制模式；第 4 步只退出面板原本已处于的模式。

**预期输出与拒收条件**
- 已订阅的 \`cat\` 面板，文本 "hello"、\`req_id\` 42：\`input_ack\` 42，\`ok\` true。
- 键 \`["esc"]\`、\`req_id\` 44：\`input_ack\` 44 \`ok\` true，镜像显示 "^["，没有回车。
- 已订阅的 \`bash\` 面板，一个文本帧 "echo NOENTER_MARK_059"：\`input_ack\` \`ok\` true，并出现只含标记的输出行，无需后续帧。在 f41ed2682 上，标记一直是草稿，直到再来一个空帧。
- 一个面板，其程序打开括号粘贴并记录收到的每个字节，依次发送三个文本帧："one line" → 恰好 "one line" 加一个 CR；"MULTI_A_1" CR LF "MULTI_B_2" → 恰好 ESC \`[200~\`、"MULTI_A_1"、CR、"MULTI_B_2"、ESC \`[201~\`，再加一个 CR（消息自带的 CR 被删除；tmux 在粘贴内把换行写成 CR）；空文本 → 一个 CR。每帧都得到 \`ok\` true 的 \`input_ack\`。
- 文本上限降为 16，发送 17 字节的文本：\`ok\` false，\`too_large\`，面板什么也收不到；随后的文本 "Z" 单独到达，为 "Z" 加一个 CR。
- 未订阅，文本 "x"、\`req_id\` 3：\`ok\` false，\`not_subscribed\`；未订阅，键 \`["esc"]\`、\`req_id\` 7：同样。
- 对 "no-such-ref" 发键 \`["tab"]\`、\`req_id\` 8：\`ok\` false，\`not_subscribed\`（不是 \`session_not_found\`）。
- 一个 40x10 面板被 tmux 命令置于复制模式并上翻五行，随后文本 "x"：面板退出复制模式，恰好发送一个 \`pane_mode_changed\` {\`in_copy_mode\`: false}，回执之前的快照等于正常屏幕及正常光标，回执 \`ok\` 为 true。

**主见证**：TestInputAlwaysAcks、TestInputKeysInjectsNamedKey、TestInputUnsubscribedNotAckedWithReason、TestInputKeysUnsubscribedFailsWithReason 与 TestInputKeysUnknownRefMatchesTextPrecedence（api_tmux_test.go，真实 tmux、真实 WebSocket），两次账本运行均为绿。第 9、10 步与文本 \`too_large\` 分支：TestWholeMessageTextRunsOnceFromOneFrame、TestWholeMessageBytesReachThePaneExactly 与 TestWholeMessageTooLargeTypesNothing（whole_message_input_test.go，真实 tmux、记录字节的面板）。第 4 步：TestInputExitCopyModePushesNormalScreen（input_leaves_desk_copy_mode_test.go），现在还要求恰好一个 \`pane_mode_changed\`。这四个用例在 f41ed2682 上为红（文本一直是未提交的草稿；第 4 步发送两次 \`pane_mode_changed\` false），套用后端的路由改动后为绿；在该改动落地之前本契约保持 tentative。断言未提交草稿的 TestPassthroughNoEnter 已退役，由前两个整条消息用例取代。\`inject_failed\` 与已订阅但无法解析这两条分支在这些文件中没有见证。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
