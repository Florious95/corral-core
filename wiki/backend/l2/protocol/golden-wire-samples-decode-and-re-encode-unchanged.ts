import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-wrong-token-is-refused-and-every-bad-frame-gets-a-precise-error';
import t0 from '@repo/server/internal/protocol/golden_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/golden-wire-samples-decode-and-re-encode-unchanged.md',
  title: {
    en: 'The shared golden wire samples decode to their exact frames and re-encode unchanged, except the two listing samples, which are checked on decode only',
    zh: '共用的线上金样本解码为确切的帧并原样重编码，两份列表样本除外，它们只检查解码',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The 15 JSON samples under the protocol package's \`testdata/\` directory: \`auth.json\`, \`auth_ack_ok.json\`, \`auth_ack_reject.json\`, \`list.json\`, \`listing.json\`, \`list_delta.json\`, \`subscribe.json\`, \`unsubscribe.json\`, \`input.json\`, \`input_keys.json\`, \`input_ack_ok.json\`, \`input_ack_fail.json\`, \`scrollback.json\`, \`resize.json\`, \`error.json\`.
- The 3 binary samples \`snapshot.bin\`, \`delta.bin\` and \`scrollback.bin\`, each with a \`.bin.txt\` byte annotation.

**State / Branches**
- JSON sample: decoded with the frame decoder; the result must equal the expected frame field for field. It is then re-encoded, and the re-encoded JSON must equal the sample as a JSON value (so formatting and key order do not count).
- \`listing.json\` and \`list_delta.json\`: decode is checked as above, re-encode is not, because the current encoder adds the newer session fields that these samples predate.
- Binary sample: decoded; kind, ref, \`req_id\` and data must equal the expected payload, and the re-encoded bytes must equal the sample byte for byte.

**Boundary Rules**
- Expected values: \`auth\` token \`tok-abc-123\`; \`auth_ack_reject\` reason \`bad token\`; \`list\` req_id 7; \`listing\` req_id 7, seq 42, workspaces \`/proj/a\` (2 sessions) and \`/proj/b\` (1); \`input\` text \`/model opus\`; \`input_keys\` keys \`esc\`, \`ctrl_c\`, \`tab\`; \`input_ack_fail\` reason \`inject_failed\`; \`scrollback\` from_line -300, count 100; \`resize\` 48 rows, 120 columns; \`error\` code \`session_not_found\`, reason \`session s1 vanished\`.
- Binary expected values: snapshot ref \`s1\`, data \`ESC[31m\` + \`red screen\` + \`ESC[0m\` + a newline (ESC is byte 0x1b); delta ref \`s1\`, data \`append\`; scrollback ref \`s1\`, req_id 5, from_line -100, line_count 50, data \`history page one\`.
- Only frame types that existed when the samples were frozen have samples; later frame types are covered by round-trip unit cases, not by golden samples.

**Expected Output / Refusal**
- Every sample decodes without error into its expected value.
- Every JSON sample other than the two listing samples re-encodes to an equal JSON value; every binary sample re-encodes to identical bytes.
- Any codec change that alters one of these wire shapes makes the golden test fail.

**Primary witness**: TestJSONGoldenFixtures and TestBinaryGoldenFixtures (golden_test.go), GREEN in both ledger runs. TestBackspaceKeyIsInClosedSet in the same file checks that \`backspace\` is a valid key and encodes as \`"keys":["backspace"]\`; it belongs to the key-set rule of the envelope contract.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- protocol 包 \`testdata/\` 目录下的 15 个 JSON 样本：\`auth.json\`、\`auth_ack_ok.json\`、\`auth_ack_reject.json\`、\`list.json\`、\`listing.json\`、\`list_delta.json\`、\`subscribe.json\`、\`unsubscribe.json\`、\`input.json\`、\`input_keys.json\`、\`input_ack_ok.json\`、\`input_ack_fail.json\`、\`scrollback.json\`、\`resize.json\`、\`error.json\`。
- 3 个二进制样本 \`snapshot.bin\`、\`delta.bin\`、\`scrollback.bin\`，各配一份 \`.bin.txt\` 字节注解。

**状态与分支**
- JSON 样本：用帧解码器解码，结果必须与期望帧逐字段相等；再重新编码，重编码的 JSON 必须与样本在 JSON 值上相等（格式和键的顺序不计）。
- \`listing.json\` 与 \`list_delta.json\`：按上述方式检查解码，不检查重编码，因为当前编码器会加上这两份样本之后才出现的会话字段。
- 二进制样本：解码后，种类、引用、\`req_id\` 与数据必须等于期望负载，重编码的字节必须与样本逐字节相同。

**边界约束**
- 期望值：\`auth\` 令牌 \`tok-abc-123\`；\`auth_ack_reject\` 原因 \`bad token\`；\`list\` 的 req_id 为 7；\`listing\` 的 req_id 为 7、seq 为 42，工作区 \`/proj/a\`（2 个会话）与 \`/proj/b\`（1 个）；\`input\` 文本 \`/model opus\`；\`input_keys\` 键为 \`esc\`、\`ctrl_c\`、\`tab\`；\`input_ack_fail\` 原因 \`inject_failed\`；\`scrollback\` 的 from_line 为 -300、count 为 100；\`resize\` 48 行 120 列；\`error\` 的 code 为 \`session_not_found\`、原因 \`session s1 vanished\`。
- 二进制期望值：快照引用 \`s1\`，数据为 \`ESC[31m\` + \`red screen\` + \`ESC[0m\` + 一个换行（ESC 即字节 0x1b）；增量引用 \`s1\`，数据 \`append\`；历史页引用 \`s1\`，req_id 5，from_line -100，line_count 50，数据 \`history page one\`。
- 只有样本冻结时已经存在的帧类型才有样本；之后新增的帧类型由往返单测覆盖，没有金样本。

**预期输出与拒收条件**
- 每个样本都能无错误地解码为期望值。
- 除两份列表样本外，每个 JSON 样本重编码后与原样本 JSON 值相等；每个二进制样本重编码后字节完全相同。
- 任何改变这些线上形状的编解码改动都会让金样本测试失败。

**主见证**：golden_test.go 中的 TestJSONGoldenFixtures 与 TestBinaryGoldenFixtures，两次账本运行中均为绿。同一文件中的 TestBackspaceKeyIsInClosedSet 检查 \`backspace\` 是合法键并编码为 \`"keys":["backspace"]\`，它属于信封契约中的命名键规则。`,
  },
  scripts: [t0],
} satisfies L2;
