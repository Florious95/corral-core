import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursoracp/rpc_test.go';
import t1 from '@repo/server/internal/cursoracp/stream_test.go';
import t2 from '@repo/server/internal/cursoracp/codec_test.go';
import t3 from '@repo/server/acceptance/cursor_gui/cursoracp_codec_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-native-acp-frame-is-one-strict-json-rpc-object-per-line.md',
  title: {
    en: 'A native ACP frame is one strict JSON-RPC 2.0 object per line, bounded in size, and anything ambiguous is refused rather than skipped',
    zh: '原生 ACP 每行一帧，是有大小上限的严格 JSON-RPC 2.0 对象，任何有歧义的输入被拒收而不是跳过',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: this package is imported by the Cursor provider and its tests; no daemon route reaches it at f41ed2682.

**Trigger / Input**
- Bytes read from a native ACP stdout (one decoder per stream), a single object given to Decode, a message given to Encode or written through a codec.

**State / Branches**
- Framing: a record ends at LF; one CR before the LF is dropped; reads may be fragmented anywhere, including inside a UTF-8 sequence. EOF before any byte of a record is io.EOF; EOF inside a record is the truncated-frame error; an empty line is invalid, never EOF.
- Size: a record above the limit (excluding the LF and optional CR) fails with "cursor ACP: native record exceeds 32 MiB". A codec limit of 0 means 32 MiB; a limit below 1 or above 32 MiB, a nil reader or a nil writer refuses construction.
- Large records: above 4 MiB a record is spooled to a file in a private directory and the file is removed on every path; a decoder's spool directory must be absolute, a real directory, not a symlink and without group or other permission bits, else "cursor ACP: spool directory must be private and absolute".
- Envelope (all failures are the invalid-message error): one JSON object, valid UTF-8, no trailing content; top-level keys only jsonrpc, id, method, params, result, error; jsonrpc exactly "2.0"; no duplicate key at any depth, escaped aliases included; nesting deeper than 128 refused; more than 65536 keys or 1 MiB of key bytes refused.
- id: a string of 1..128 bytes, or a canonical 64-bit integer (no fraction, exponent, -0 or overflow); null only on an error response. A request has a non-empty method and a non-null id; a notification has a method and no id; a method-bearing message carries no result or error, and params, if present, is an object or an array. A response has an id, exactly one of result and error, and no params; an error object has an integer code, a non-null string message, an optional data, and no other key.
- Encode refuses invalid UTF-8 in method, id, params, result or the error's message and data, defaults jsonrpc to "2.0", re-validates its own output and adds no newline.

**Boundary Rules**
- id 0 and \`result: null\` keep their presence; unknown fields inside params or result are kept byte for byte.
- All decoders share a native-data budget of 64 MiB, charged at 2 bytes per source byte, with at most 2 spooled records retained at once; exhausting it fails with "cursor ACP: native decode budget exhausted". Closing a record releases its share and is idempotent.
- Writes: each frame is written whole with a trailing LF, concurrent writes never interleave, short writes are continued, a write that makes no progress fails with io.ErrShortWrite, and a frame above the codec limit fails before writing.
- An RPC error's string is "cursor ACP: native RPC error (code N)" and never includes the native message or data.

**Expected Output / Refusal**
- Accepted and re-encodable: \`{"jsonrpc":"2.0","id":0,"result":null}\`, a string id "0", id -1 with a method, a notification with params [], \`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}\`.
- Refused (33 inputs), among them: \`[]\`, \`{}\`, jsonrpc "1.0", "Method" beside "method", an extra top-level key, an extra error key, id null with result, id null with a method, ids true, 0.1, 1e0, -0, 9223372036854775808, "" and a 129-byte string, result together with error, params null, error null, a string or fractional error code, a missing error message, a duplicated id, \`{"a":1,"\\u0061":2}\`, a trailing second object, NaN, a 0xFF byte, 130 levels of nesting.
- A 128-byte frame with a 128-byte limit is read with LF and with CRLF; one more byte fails as too large. A 100-byte line with a 64-byte limit and a 32-byte spool threshold fails as too large and leaves no spool file.
- With a budget of 4096 bytes and one large slot, a second large record fails with backpressure while the first is held; after it closes the budget returns to zero.
- Twenty concurrent writes through a writer that takes 3 bytes per call produce exactly twenty decodable lines; a writer that takes 0 bytes fails with io.ErrShortWrite.
- A spool directory with mode 0755 is refused.

**Primary witness**: TestRejectMalformedMessages, TestMessageRoundTrip, TestEnvelopeRetainsUnknownFields, TestRPCErrorDoesNotDiscloseData, TestCodecExactBoundaryAndCRLF, TestCodecConcurrentShortWrites, TestCodecConstructionAndEncodeRejectsInvalidUTF8, the four decoder cases and FuzzDecodeDoesNotPanic (seed corpus only), all GREEN in both ledger runs. The acceptance cases TestCodecNDJSONFragmentsCRLFUTF8AndZeroID, TestCodecLongFrameAndShortWriter and TestCodecRejectsInvalidFramesAndSentinelBoundaries check the same rules through the public API only.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：本包只被 Cursor 提供者及其测试导入；在 f41ed2682 上没有任何守护进程路由能到达它。

**触发与输入**
- 从原生 ACP stdout 读取的字节（每个流一个解码器）、交给 Decode 的单个对象、交给 Encode 或经编解码器写出的消息。

**状态与分支**
- 分帧：记录以 LF 结束；LF 前的一个 CR 被去掉；读取可以在任意位置分片，包括 UTF-8 序列内部。记录的第一个字节之前遇到 EOF 为 io.EOF；记录中途遇到 EOF 为截断帧错误；空行是非法输入，绝不是 EOF。
- 大小：超过上限的记录（不计 LF 与可选的 CR）以 "cursor ACP: native record exceeds 32 MiB" 失败。编解码器上限为 0 表示 32 MiB；上限小于 1 或大于 32 MiB、读取端为空或写入端为空，都拒绝构造。
- 大记录：超过 4 MiB 的记录写入私有目录中的临时文件，任何路径结束时都删除该文件；解码器的临时目录必须是绝对路径、真实目录、不是符号链接且没有组或其他用户权限位，否则为 "cursor ACP: spool directory must be private and absolute"。
- 信封（失败一律为非法消息错误）：一个 JSON 对象、合法 UTF-8、没有尾随内容；顶层键只能是 jsonrpc、id、method、params、result、error；jsonrpc 恰为 "2.0"；任何层级都不得有重复键，包括转义别名；嵌套深度超过 128 拒收；键数超过 65536 或键字节超过 1 MiB 拒收。
- id：1..128 字节的字符串，或规范的 64 位整数（不得有小数、指数、-0 或溢出）；null 只能出现在错误响应上。请求有非空 method 与非 null 的 id；通知有 method 而没有 id；带 method 的消息不得带 result 或 error，params 若出现必须是对象或数组。响应有 id、result 与 error 恰有其一、不带 params；错误对象有整数 code、非 null 的字符串 message、可选的 data，且没有其他键。
- Encode 拒收 method、id、params、result 或错误 message、data 中的非法 UTF-8，jsonrpc 缺省时补为 "2.0"，对自己的输出重新校验，且不加换行。

**边界约束**
- id 为 0 与 \`result: null\` 保留其存在性；params 或 result 内部的未知字段逐字节保留。
- 所有解码器共享 64 MiB 的原生数据预算，按每个源字节 2 字节计费，同时最多保留 2 个落盘的大记录；耗尽时以 "cursor ACP: native decode budget exhausted" 失败。关闭记录会释放其份额，且可重复调用。
- 写出：每帧整体写出并带一个尾随 LF，并发写入从不交错，短写会继续写完，毫无进展的写入以 io.ErrShortWrite 失败，超过编解码器上限的帧在写出前失败。
- RPC 错误的字符串为 "cursor ACP: native RPC error (code N)"，从不包含原生 message 或 data。

**预期输出与拒收条件**
- 接受且可重新编码：\`{"jsonrpc":"2.0","id":0,"result":null}\`、字符串 id "0"、带 method 的 id -1、params 为 [] 的通知、\`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}\`。
- 拒收（33 个输入），其中包括：\`[]\`、\`{}\`、jsonrpc "1.0"、与 "method" 并存的 "Method"、多余的顶层键、多余的错误键、id 为 null 却带 result、id 为 null 却带 method、id 为 true、0.1、1e0、-0、9223372036854775808、"" 与 129 字节的字符串、result 与 error 并存、params 为 null、error 为 null、字符串或小数的错误码、缺少错误 message、重复的 id、\`{"a":1,"\\u0061":2}\`、尾随的第二个对象、NaN、0xFF 字节、130 层嵌套。
- 上限为 128 字节时，128 字节的帧无论以 LF 还是 CRLF 结尾都能读出；多一个字节则以过大失败。上限 64 字节、落盘阈值 32 字节时，100 字节的行以过大失败且不留下临时文件。
- 预算为 4096 字节、只有一个大记录槽位时，第一个大记录未关闭前第二个以回压失败；关闭后预算回到零。
- 二十个并发写入经过每次只收 3 字节的写入端，恰好产生二十行可解码的帧；每次收 0 字节的写入端以 io.ErrShortWrite 失败。
- 权限为 0755 的临时目录被拒绝。

**主见证**：TestRejectMalformedMessages、TestMessageRoundTrip、TestEnvelopeRetainsUnknownFields、TestRPCErrorDoesNotDiscloseData、TestCodecExactBoundaryAndCRLF、TestCodecConcurrentShortWrites、TestCodecConstructionAndEncodeRejectsInvalidUTF8、四个解码器用例与 FuzzDecodeDoesNotPanic（仅种子语料），两次账本运行中均为绿。验收用例 TestCodecNDJSONFragmentsCRLFUTF8AndZeroID、TestCodecLongFrameAndShortWriter 与 TestCodecRejectsInvalidFramesAndSentinelBoundaries 只通过公开接口检查同样的规则。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
