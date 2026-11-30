import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-wrong-token-is-refused-and-every-bad-frame-gets-a-precise-error';
import t0 from '@repo/server/internal/protocol/binary_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-binary-mirror-frame-carries-magic-version-kind-and-session-ref.md',
  title: {
    en: 'A binary mirror frame is magic RA, version 1, a kind of 1 to 3, a 1-to-255-byte session ref and raw terminal bytes, and is rejected before any byte is trusted if any part is wrong',
    zh: '二进制镜像帧依次是魔数 RA、版本 1、取值 1 到 3 的种类、1 到 255 字节的会话引用和原始终端字节，任何一部分不对都会在信任任何字节之前被拒绝',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Encoding: a binary payload \`{kind, ref, data, req_id, from_line, line_count}\` handed to the binary encoder.
- Decoding: one complete WebSocket binary message handed to the binary decoder.

**State / Branches**
- Layout: byte 0 to 1 \`R\` \`A\`; byte 2 version \`1\`; byte 3 kind; byte 4 ref length; then the ref; then the payload.
- Kind \`1\` snapshot and kind \`2\` delta: the payload is the raw terminal bytes, unchanged; \`req_id\`, \`from_line\` and \`line_count\` are not on the wire (a non-zero \`req_id\` given to the encoder is ignored, and the decoder returns 0).
- Kind \`3\` scrollback: the payload starts with a 12-byte header, \`req_id\` (4 bytes, big-endian, unsigned), \`from_line\` (4 bytes, big-endian, signed) and \`line_count\` (4 bytes, big-endian, unsigned), followed by the terminal bytes.
- Decode refusals, in order: fewer than 5 bytes → truncated; bytes 0 to 1 not \`RA\` → bad magic; version byte not 1 → unsupported version; kind not 1, 2 or 3 → unknown kind; fewer bytes than the declared ref length → truncated; ref length 0 → invalid ref; for kind 3, fewer than 12 header bytes → truncated, \`req_id\` 0 or \`line_count\` 0 → invalid field.
- Encode refusals: kind outside 1 to 3 → unknown kind; empty ref → invalid ref; ref longer than 255 bytes → ref too long; data longer than 1 MiB (1048576 bytes) → invalid field; kind 3 with \`req_id\` 0 or \`line_count\` 0 → invalid field.

**Boundary Rules**
- The magic and the version are checked before any other byte is read.
- The 1 MiB cap applies only when encoding. The decoder accepts any payload size; the server never decodes client binary messages, because it refuses them outright.
- A negative \`from_line\` survives the round trip as the same signed value.
- Terminal bytes are never JSON-escaped and are carried byte for byte.

**Expected Output / Refusal**
- Delta, ref \`ab\`, data \`XY\` encodes to exactly \`52 41 01 02 02 61 62 58 59\` (\`R A 1 2 2 a b X Y\`).
- Scrollback, ref \`s1\`, \`req_id\` 5, \`from_line\` -100, \`line_count\` 50, data \`page\` encodes to \`R A 1 3 2 s 1\`, then \`00 00 00 05\`, \`ff ff ff 9c\`, \`00 00 00 32\`, then \`page\`, and decodes back to -100 and 50.
- \`R A\` alone → truncated; \`X Y 1 2 1 s x\` → bad magic; version 9 → unsupported version; kind 9 → unknown kind; ref length 5 with 3 bytes left → truncated; ref length 0 → invalid ref.
- A ref of 256 bytes, 1048577 bytes of data, kind 99, or a scrollback payload with \`req_id\` 0 or \`line_count\` 0 cannot be encoded.

**Primary witness**: TestBinaryWireLayout, TestBinaryScrollbackHeaderLayout, TestBinaryRedPaths, TestBinaryEncodeRedPaths, TestBinaryRoundTrip and TestScrollbackConvergedRange (binary_test.go), all GREEN in both ledger runs. This TestScrollbackConvergedRange is the protocol-package case; the api-package case with the same name is FLAKY and is not cited here.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 编码：把二进制负载 \`{kind, ref, data, req_id, from_line, line_count}\` 交给二进制编码器。
- 解码：把一条完整的 WebSocket 二进制消息交给二进制解码器。

**状态与分支**
- 布局：第 0 至 1 字节为 \`R\` \`A\`；第 2 字节为版本 \`1\`；第 3 字节为种类；第 4 字节为引用长度；随后是引用；再后是负载。
- 种类 \`1\` 快照与种类 \`2\` 增量：负载就是原始终端字节，不做改动；\`req_id\`、\`from_line\`、\`line_count\` 不上线（交给编码器的非零 \`req_id\` 被忽略，解码器返回 0）。
- 种类 \`3\` 历史页：负载以 12 字节的头开始，依次是 \`req_id\`（4 字节，大端，无符号）、\`from_line\`（4 字节，大端，有符号）、\`line_count\`（4 字节，大端，无符号），之后是终端字节。
- 解码拒收，依次为：不足 5 字节 → 截断；第 0 至 1 字节不是 \`RA\` → 魔数错误；版本字节不是 1 → 版本不支持；种类不是 1、2、3 → 未知种类；剩余字节少于声明的引用长度 → 截断；引用长度为 0 → 引用非法；种类 3 时头不足 12 字节 → 截断，\`req_id\` 为 0 或 \`line_count\` 为 0 → 字段非法。
- 编码拒收：种类不在 1 到 3 → 未知种类；引用为空 → 引用非法；引用超过 255 字节 → 引用过长；数据超过 1 MiB（1048576 字节）→ 字段非法；种类 3 且 \`req_id\` 为 0 或 \`line_count\` 为 0 → 字段非法。

**边界约束**
- 先检查魔数和版本，再读取其他字节。
- 1 MiB 上限只在编码时生效。解码器接受任意大小的负载；服务器从不解码客户端发来的二进制消息，因为它直接拒收这类消息。
- 负数 \`from_line\` 往返后仍是同一个有符号值。
- 终端字节从不做 JSON 转义，逐字节原样承载。

**预期输出与拒收条件**
- 增量帧，引用 \`ab\`，数据 \`XY\`，编码结果恰好是 \`52 41 01 02 02 61 62 58 59\`（\`R A 1 2 2 a b X Y\`）。
- 历史页，引用 \`s1\`，\`req_id\` 5，\`from_line\` -100，\`line_count\` 50，数据 \`page\`，编码为 \`R A 1 3 2 s 1\`，接着 \`00 00 00 05\`、\`ff ff ff 9c\`、\`00 00 00 32\`，再接 \`page\`；解码后仍是 -100 与 50。
- 只有 \`R A\` → 截断；\`X Y 1 2 1 s x\` → 魔数错误；版本 9 → 版本不支持；种类 9 → 未知种类；引用长度 5 但只剩 3 字节 → 截断；引用长度 0 → 引用非法。
- 256 字节的引用、1048577 字节的数据、种类 99，或 \`req_id\` 为 0、\`line_count\` 为 0 的历史页负载，都无法编码。

**主见证**：binary_test.go 中的 TestBinaryWireLayout、TestBinaryScrollbackHeaderLayout、TestBinaryRedPaths、TestBinaryEncodeRedPaths、TestBinaryRoundTrip 与 TestScrollbackConvergedRange，两次账本运行中均为绿。这里的 TestScrollbackConvergedRange 是 protocol 包中的用例；api 包中同名用例为 FLAKY，这里不引用。`,
  },
  scripts: [t0],
} satisfies L2;
