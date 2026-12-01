import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/pairing/host_id_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The host identity is a 26-character base32 value created once in the state directory, survives token rotation, and a malformed stored value stops the start',
    zh: '主机身份是在状态目录中只创建一次的 26 字符 base32 值，令牌轮换后不变，已保存值格式错误时启动失败',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A daemon start, after the pairing token is resolved.
- The file \`host_id\` in the state directory.

**State / Branches**
- File present with a valid value (after trimming whitespace): that value is the host identity.
- File absent or blank: 16 random bytes are encoded as unpadded base32, written to \`host_id.tmp\`, set to mode \`0600\` explicitly and renamed to \`host_id\`; the directory is created with mode \`0700\` when missing.
- File present with an invalid value: the error \`pairing: invalid host id file\`; nothing is regenerated, the daemon logs \`failed to resolve host identity\` and exits 1.
- Saving a value that is not valid is refused with \`pairing: invalid host id\`.

**Boundary Rules**
- Valid means exactly 26 characters, each in \`A\`–\`Z\` or \`2\`–\`7\`, decoding to exactly 16 bytes.
- The token file is never read or changed here, so rewriting the token keeps the identity.
- The identity is public: it appears in the pairing code, in whoami and identify answers and in the DNS-SD advertisement, never in place of the token.

**Expected Output / Refusal**
- First resolution in an empty directory: a valid identity and a \`host_id\` file of mode \`0600\`.
- After the token file is rewritten with \`replacement-token\`: the same identity.
- A \`host_id\` file holding \`not-an-id\`: an error.

**Primary witness**: TestHostIDPersistsAcrossTokenRotation and TestHostIDRejectsMalformedPersistedValue, GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次守护进程启动，发生在配对令牌解析之后。
- 状态目录中的文件 \`host_id\`。

**状态与分支**
- 文件存在且值有效（去掉首尾空白后）：该值即主机身份。
- 文件不存在或内容空白：取 16 个随机字节编码为无填充 base32，写入 \`host_id.tmp\`，显式设为 \`0600\` 权限后改名为 \`host_id\`；目录不存在时以 \`0700\` 权限创建。
- 文件存在但值无效：返回错误 \`pairing: invalid host id file\`；不会重新生成，守护进程记录 \`failed to resolve host identity\` 并以 1 退出。
- 保存无效值被拒绝，错误为 \`pairing: invalid host id\`。

**边界约束**
- 有效指恰好 26 个字符、每个字符在 \`A\`–\`Z\` 或 \`2\`–\`7\` 之内、解码后恰好 16 字节。
- 这里从不读取或修改令牌文件，所以重写令牌不会改变身份。
- 身份是公开的：出现在配对码、身份查询与身份证明的答复以及 DNS-SD 通告中，从不代替令牌。

**预期输出与拒收条件**
- 空目录中第一次解析：得到有效身份，并出现权限为 \`0600\` 的 \`host_id\` 文件。
- 令牌文件被重写为 \`replacement-token\` 之后：身份不变。
- \`host_id\` 文件内容为 \`not-an-id\`：返回错误。

**主见证**：TestHostIDPersistsAcrossTokenRotation 与 TestHostIDRejectsMalformedPersistedValue，两次账本运行中均为绿。`,
  },
  scripts: [t0],
} satisfies L2;
