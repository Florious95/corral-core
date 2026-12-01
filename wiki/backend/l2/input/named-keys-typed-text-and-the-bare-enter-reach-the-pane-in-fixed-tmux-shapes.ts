import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/bridge/bridge_test.go';
import t1 from '@repo/server/internal/bridge/raw_bytes_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/named-keys-typed-text-and-the-bare-enter-reach-the-pane-in-fixed-tmux-shapes.md',
  title: {
    en: 'The pane bridge sends named keys, typed literals and whole messages in fixed tmux shapes, and appends Enter only to a whole message',
    zh: '面板桥接以固定的 tmux 形状发送具名键、逐字键入的字面量与整条消息，只在整条消息后追加回车',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Three bridge primitives on one pane: named keys (a list of wire key names), typed literals (a list of strings), and a whole message (one string).
- How an \`input\` frame is routed onto them and acknowledged (subscription check, size gate, \`input_ack\` reasons) is the WebSocket input routing contract, not this one. There, under the 2026-11-30 ruling, a non-empty \`text\` is a whole message and an empty frame is a whole message with an empty string (the bare Enter). At f41ed2682 the route still sends non-empty \`text\` as one typed literal; typed literals serve only that overturned key-by-key route.

**State / Branches**
- Named keys: each name is mapped \`esc\`→\`Escape\`, \`ctrl_c\`→\`C-c\`, \`tab\`→\`Tab\`, \`up\`→\`Up\`, \`down\`→\`Down\`, \`left\`→\`Left\`, \`right\`→\`Right\`, \`backspace\`→\`BSpace\`. A name outside the map fails with \`tmux: unknown named key: "<name>"\` before any tmux command runs, including the existence check. Otherwise the existence check runs, then all keys go in one \`send-keys -t <pane> -- <names…>\`.
- Typed literals: the existence check runs, then one \`send-keys -t <pane> -l -- <literal>\` per literal, in order; the first failure stops the rest.
- Whole message: the existence check runs; CR bytes are removed; a message containing LF goes through \`load-buffer -b tb-<pid>-<seq> -\` (message on stdin) and \`paste-buffer -b <buf> -t <pane> -d -p\` (bracketed paste, buffer deleted); any other message, the empty one included, goes as \`send-keys -t <pane> -l -- <message>\`; then exactly one \`send-keys -t <pane> Enter\`.

**Boundary Rules**
- Named keys and typed literals never append Enter; a whole message appends exactly one.
- Typed literals keep CR bytes; only the whole message strips them.
- Buffer names are unique per daemon process (process id plus a counter).
- Failure classes (pane gone, server unreachable, timeout) are the bridge error contract's.

**Expected Output / Refusal**
- Keys \`esc ctrl_c tab up down left right\` → exactly \`send-keys -t %0 -- Escape C-c Tab Up Down Left Right\`; key \`backspace\` → \`send-keys -t %0 -- BSpace\`.
- Typed literals \`l\`, \`s\` → \`send-keys -t %0 -l -- l\` then \`send-keys -t %0 -l -- s\`, and no Enter; typed \`h\`, \`i\` followed by keys \`esc\`, \`ctrl_c\` → \`…-l -- h\`, \`…-l -- i\`, \`send-keys -t %0 -- Escape C-c\`.
- On a live \`bash\` pane the seven keys from \`esc\` to \`right\` are accepted and a following whole message \`echo KEYS_LIVE_99\` reaches the screen; typed \`e\`, \`c\`, \`h\`, \`o\` followed by an empty whole message put \`echo\` on the screen.
- A two-line whole message \`MULTI_A_1\` / \`MULTI_B_2\` lands both lines in a \`cat\` pane; a single-line whole message appears in the incremental stream.
- At f41ed2682 the phone's input path calls the whole-message primitive only with the empty message, so its paste branch, which is the ruled way a message with line breaks enters the pane, is exercised by these cases alone.

**Primary witness**: TestSendKeysArgvExactShape, TestBackspaceKeyMapsToBSpace, TestSendKeysAcceptedOnLivePane, TestTypeKeysArgvExactShape, TestTypeKeysAcceptedOnLivePane, TestInjectMultiline and TestInjectEchoAppearsInStream (bridge_test.go), and TestPassthroughCompatTextAndKeys (raw_bytes_test.go), all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一个面板上的三个桥接原语：具名键（线上键名列表）、逐字键入的字面量（字符串列表）、整条消息（一个字符串）。
- \`input\` 帧如何映射到这些原语并得到回执（订阅检查、大小门槛、\`input_ack\` 原因）属于 WebSocket 输入路由契约，不在本契约内。按 2026-11-30 的裁定，在那里非空 \`text\` 是一整条消息，空帧是内容为空串的整条消息（裸回车）。在 f41ed2682 上，路由仍把非空 \`text\` 作为一个逐字键入的字面量发送；逐字键入只服务于这条已被推翻的逐键路由。

**状态与分支**
- 具名键：每个名称映射为 \`esc\`→\`Escape\`、\`ctrl_c\`→\`C-c\`、\`tab\`→\`Tab\`、\`up\`→\`Up\`、\`down\`→\`Down\`、\`left\`→\`Left\`、\`right\`→\`Right\`、\`backspace\`→\`BSpace\`。映射表之外的名称在运行任何 tmux 命令（包括存在性检查）之前以 \`tmux: unknown named key: "<name>"\` 失败。否则先执行存在性检查，再把所有键放进一次 \`send-keys -t <pane> -- <names…>\`。
- 逐字键入：先执行存在性检查，然后对每个字面量依次执行一次 \`send-keys -t <pane> -l -- <literal>\`；第一个失败终止其余部分。
- 整条消息：先执行存在性检查；删除 CR 字节；含 LF 的消息经 \`load-buffer -b tb-<pid>-<seq> -\`（消息从标准输入读入）与 \`paste-buffer -b <buf> -t <pane> -d -p\`（括号粘贴，粘贴后删除缓冲）送入；其他消息（包括空消息）以 \`send-keys -t <pane> -l -- <message>\` 送入；最后恰好一次 \`send-keys -t <pane> Enter\`。

**边界约束**
- 具名键与逐字键入绝不追加回车；整条消息恰好追加一次。
- 逐字键入保留 CR 字节；只有整条消息会删除它们。
- 缓冲名在每个守护进程内唯一（进程 id 加计数器）。
- 失败分类（面板不存在、服务器不可达、超时）见桥接错误契约。

**预期输出与拒收条件**
- 键 \`esc ctrl_c tab up down left right\` → 恰好 \`send-keys -t %0 -- Escape C-c Tab Up Down Left Right\`；键 \`backspace\` → \`send-keys -t %0 -- BSpace\`。
- 逐字键入 \`l\`、\`s\` → \`send-keys -t %0 -l -- l\`，然后 \`send-keys -t %0 -l -- s\`，没有回车；键入 \`h\`、\`i\` 后再发键 \`esc\`、\`ctrl_c\` → \`…-l -- h\`、\`…-l -- i\`、\`send-keys -t %0 -- Escape C-c\`。
- 在存活的 \`bash\` 面板上，从 \`esc\` 到 \`right\` 的七个键均被接受，随后的整条消息 \`echo KEYS_LIVE_99\` 到达屏幕；逐字键入 \`e\`、\`c\`、\`h\`、\`o\` 后再发一条空的整条消息，屏幕上出现 \`echo\`。
- 两行的整条消息 \`MULTI_A_1\` / \`MULTI_B_2\` 的两行都落在 \`cat\` 面板中；单行的整条消息出现在增量流中。
- 在 f41ed2682 上，手机输入路径只以空消息调用整条消息原语，因此它的粘贴分支（即裁定中含换行的消息进入面板的方式）只由这些用例覆盖。

**主见证**：TestSendKeysArgvExactShape、TestBackspaceKeyMapsToBSpace、TestSendKeysAcceptedOnLivePane、TestTypeKeysArgvExactShape、TestTypeKeysAcceptedOnLivePane、TestInjectMultiline 与 TestInjectEchoAppearsInStream（bridge_test.go），以及 TestPassthroughCompatTextAndKeys（raw_bytes_test.go），两次账本运行均为绿。`,
  },
  scripts: [t0, t1],
} satisfies L2;
