import parent from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import scenario from '@native/backend/e2e/e2e-input-typing-keys-raw-bytes-and-images-reach-the-agent-with-a-receipt';
import t0 from '@repo/server/internal/bridge/raw_bytes_test.go';
import t1 from '@repo/server/internal/api/raw_bytes_api_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/raw-bytes-keep-every-escape-sequence-in-one-tmux-write.md',
  title: {
    en: 'Raw input bytes that contain ESC go to tmux in one hex write; other raw bytes are split into literal runs and control-byte runs, in order, with no Enter',
    zh: '含 ESC 的原始输入字节以一次十六进制写入交给 tmux；其他原始字节按字面量段与控制字节段依序拆分，不追加回车',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An \`input\` frame on a subscribed ref whose \`bytes\` field (standard base64 in JSON) is non-empty.
- The bridge's raw-byte primitives: atomic (one hex write) and split (runs).

**State / Branches**
- More bytes than the server cap: \`input_ack\` with \`ok\` false and reason \`too_large\`; nothing is injected.
- The bytes contain 0x1b anywhere: one \`send-keys -t <pane> -H -- <hex…>\` carrying every byte as two lowercase hex digits, printable bytes included.
- No 0x1b: the bytes are cut into runs of the same kind. A run of C0 bytes (0x00–0x1F) or DEL (0x7F) goes as one \`send-keys -t <pane> -H -- <hex…>\`; a run of any other bytes, UTF-8 lead and continuation bytes (0x80–0xFF) included, goes as one \`send-keys -t <pane> -l -- <run>\`. Runs are sent in input order; the first failing call stops the rest.
- Both primitives run the exact pane existence check first; given an empty payload they do nothing more.
- Acknowledgement: success → \`ok\` true; pane gone → \`session_not_found\`; any other tmux failure → \`inject_failed\`.

**Boundary Rules**
- The cap is the same as for text (\`--max-input-bytes\`, default \`1048576\`) and the comparison is "longer than", so a payload of exactly the cap is accepted.
- No Enter is ever appended; no byte is dropped or reordered.
- Hex arguments have no \`0x\` prefix.
- A frame carrying \`bytes\` together with \`text\`, \`attachment_path\` or \`keys\` never gets here: frame validation refuses it.

**Expected Output / Refusal**
- Atomic \`\\x1b[<0;24;9M\` → exactly \`send-keys -t %0 -H -- 1b 5b 3c 30 3b 32 34 3b 39 4d\`.
- Split \`ab 03 cd 1b [A\` → five calls in order: \`-l -- ab\`, \`-H -- 03\`, \`-l -- cd\`, \`-H -- 1b\`, \`-l -- [A\`. Split \`你 03 好\` → \`-l -- 你\`, \`-H -- 03\`, \`-l -- 好\`.
- Split \`ESC [ A\` into a \`cat\` pane → the stream shows \`^[[A\`.
- On the wire: \`ESC [ A\` into \`cat\` → \`input_ack\` \`ok\` for its \`req_id\` and \`^[[A\` in the mirror; \`X ESC Y\` → \`X^[Y\` in the mirror, in order; desktop wheel \`\\x1b[<64;1;1M\` → exactly one tmux \`send-keys\` call ending in \`-H -- 1b 5b 3c 36 34 3b 31 3b 31 4d\` and an acknowledged \`input_ack\`; with the cap lowered to 16, a 17-byte payload → \`ok\` false, \`too_large\`.

**Primary witness**: TestRawBytesAtomicSgrStaysOneTmuxInvocation, TestMixedInputBoundedTmuxInvocations, TestRawBytesChineseStaysOnLiteralFlag and TestRawBytesControlByteReachesPty (raw_bytes_test.go); TestRawBytesControlByteReachesPtyAPI, TestMixedInputOrderOnWire, TestDesktopSgrWheelInputIsOneAtomicSendKeys and TestRawBytesTooLargeRejected (raw_bytes_api_test.go). All GREEN in both ledger runs. TestTextPathStillAcksBesideRawBytes in the API file (formerly TestPassthroughCompatTextStillAcks, which checked only the mirror) checks that a text frame beside the raw-byte path reaches the mirror and is acknowledged.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 针对已订阅引用的 \`input\` 帧，其 \`bytes\` 字段（JSON 中为标准 base64）非空。
- 桥接层的两个裸字节原语：原子写入（一次十六进制写入）与拆分写入（按段）。

**状态与分支**
- 字节数超过服务器上限：\`input_ack\` 的 \`ok\` 为假，reason 为 \`too_large\`；不注入任何内容。
- 字节中任意位置含 0x1b：一次 \`send-keys -t <pane> -H -- <hex…>\`，把每个字节写成两位小写十六进制，可打印字节也一样。
- 不含 0x1b：字节被切成同类连续段。C0（0x00–0x1F）或 DEL（0x7F）组成的段以一次 \`send-keys -t <pane> -H -- <hex…>\` 发送；其他字节组成的段（包括 UTF-8 首字节与后续字节 0x80–0xFF）以一次 \`send-keys -t <pane> -l -- <run>\` 发送。各段按输入顺序发送；第一个失败的调用终止其余部分。
- 两个原语都先执行精确的面板存在性检查；载荷为空时不再做任何事。
- 回执：成功 → \`ok\` 为真；面板不存在 → \`session_not_found\`；其他任何 tmux 失败 → \`inject_failed\`。

**边界约束**
- 上限与文本相同（\`--max-input-bytes\`，默认 \`1048576\`），比较方式为"长于"，因此恰好等于上限的载荷被接受。
- 绝不追加回车；不丢弃、不重排任何字节。
- 十六进制参数不带 \`0x\` 前缀。
- 同时携带 \`bytes\` 与 \`text\`、\`attachment_path\` 或 \`keys\` 的帧到不了这里：帧校验会拒收它。

**预期输出与拒收条件**
- 原子写入 \`\\x1b[<0;24;9M\` → 恰好 \`send-keys -t %0 -H -- 1b 5b 3c 30 3b 32 34 3b 39 4d\`。
- 拆分写入 \`ab 03 cd 1b [A\` → 按顺序五次调用：\`-l -- ab\`、\`-H -- 03\`、\`-l -- cd\`、\`-H -- 1b\`、\`-l -- [A\`。拆分写入 \`你 03 好\` → \`-l -- 你\`、\`-H -- 03\`、\`-l -- 好\`。
- 把 \`ESC [ A\` 拆分写入 \`cat\` 面板 → 流中出现 \`^[[A\`。
- 线上：向 \`cat\` 发送 \`ESC [ A\` → 该 \`req_id\` 的 \`input_ack\` 为 \`ok\`，镜像中出现 \`^[[A\`；\`X ESC Y\` → 镜像中按顺序出现 \`X^[Y\`；桌面滚轮 \`\\x1b[<64;1;1M\` → 恰好一次 tmux \`send-keys\` 调用，以 \`-H -- 1b 5b 3c 36 34 3b 31 3b 31 4d\` 结尾，且 \`input_ack\` 成功；上限降为 16 时，17 字节载荷 → \`ok\` 为假、\`too_large\`。

**主见证**：TestRawBytesAtomicSgrStaysOneTmuxInvocation、TestMixedInputBoundedTmuxInvocations、TestRawBytesChineseStaysOnLiteralFlag 与 TestRawBytesControlByteReachesPty（raw_bytes_test.go）；TestRawBytesControlByteReachesPtyAPI、TestMixedInputOrderOnWire、TestDesktopSgrWheelInputIsOneAtomicSendKeys 与 TestRawBytesTooLargeRejected（raw_bytes_api_test.go）。两次账本运行均为绿。API 文件中的 TestTextPathStillAcksBesideRawBytes（原名 TestPassthroughCompatTextStillAcks，当时只检查镜像）检查与裸字节路径并存的文本帧到达镜像并得到回执。`,
  },
  scripts: [t0, t1],
} satisfies L2;
