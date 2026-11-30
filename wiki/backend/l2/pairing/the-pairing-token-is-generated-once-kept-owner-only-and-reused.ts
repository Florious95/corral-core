import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/pairing/token_test.go';
import t1 from '@repo/server/cmd/agentmirrord/main_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-pairing-token-is-generated-once-kept-owner-only-and-reused.md',
  title: {
    en: 'Without an explicit token the daemon generates a 26-character token once, stores it owner-only in its state directory and reuses it; an explicit token wins and is never stored',
    zh: '未显式给出令牌时，守护进程只生成一次 26 字符的令牌，以仅属主可读的方式存入状态目录并复用；显式令牌优先且从不落盘',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A daemon start, after the single-instance lock is taken.
- The explicit token from \`-token\` / \`AGENTMIRROR_TOKEN\` (empty means none).
- The token file \`token\` in the state directory (\`-state-dir\` / \`AGENTMIRROR_STATE_DIR\`, else \`agentmirror\` under the user configuration directory).

**State / Branches**
- Explicit token present: it is used verbatim; the file is neither read nor written; log \`pairing token source=explicit\`.
- No explicit token, file present with content that is not blank: the content with surrounding whitespace trimmed is the token.
- No explicit token, file absent or blank: 16 bytes from the system's cryptographic random source are encoded as unpadded base32, written to \`token.tmp\` with mode \`0600\` and renamed to \`token\`; the directory is created with mode \`0700\` when missing.
- Both automatic branches log \`pairing token source=auto\` with the directory as \`path\`.
- The file exists but cannot be read, or the directory, the temporary file or the rename fails: an error (\`pairing: read token file\`, \`pairing: create token dir\`, \`pairing: write token file\`, \`pairing: finalize token file\`); the daemon logs \`failed to resolve pairing token\` and exits 1. It never starts with an empty token.

**Boundary Rules**
- A generated token is exactly 26 characters from \`A\`–\`Z\` and \`2\`–\`7\`; two generations differ.
- A later automatic start reuses the stored token even after explicit-token runs, because an explicit token never overwrites the file.
- No error text and no log line contains the token; the startup log names only the source, \`explicit\` or \`auto\`.
- Revocation: stop the daemon, delete the token file, start again, and a new token is generated, so every phone holding the old one fails authentication. Deleting the file does not revoke an explicit token.

**Expected Output / Refusal**
- First automatic resolution in an empty directory: a non-empty token, and a \`token\` file of mode \`0600\` whose content equals it; a second resolution returns the same token; the log never contains it.
- Explicit \`explicit-token-abc\` after a generated token: \`explicit-token-abc\` is returned and the file still holds the generated token.
- Store directory \`/dev/null/x/not-a-dir\`: an error, an empty result, and no error text containing the token.
- Source label: empty explicit token gives \`auto\`, any other gives \`explicit\`.

**Primary witness**: TestEnsureTokenGeneratesPersistsReuses, TestEnsureTokenExplicitWins, TestGenerateTokenShape and TestErrorsNeverContainToken in the pairing package; TestResolveTokenExplicit, TestResolveTokenAutoGeneratesPersistsReuses, TestResolveTokenFailureIsFatal and TestTokenSource at the daemon entry point; all GREEN in both ledger runs.

**Evidence outside the native graph**: the revocation journey (delete, restart, old token refused) is walked by no driver at f41ed2682.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次守护进程启动，发生在获取单实例锁之后。
- 来自 \`-token\` / \`AGENTMIRROR_TOKEN\` 的显式令牌（为空即没有）。
- 状态目录（\`-state-dir\` / \`AGENTMIRROR_STATE_DIR\`，否则取用户配置目录下的 \`agentmirror\`）中的令牌文件 \`token\`。

**状态与分支**
- 有显式令牌：原样使用，既不读也不写文件；日志 \`pairing token source=explicit\`。
- 无显式令牌、文件存在且内容非空白：去掉首尾空白后的内容即为令牌。
- 无显式令牌、文件不存在或内容空白：从系统密码学随机源取 16 字节，编码为无填充 base32，以 \`0600\` 权限写入 \`token.tmp\` 后改名为 \`token\`；目录不存在时以 \`0700\` 权限创建。
- 两个自动分支都记录 \`pairing token source=auto\`，并以目录作为 \`path\`。
- 文件存在但无法读取，或创建目录、写临时文件、改名失败：返回错误（\`pairing: read token file\`、\`pairing: create token dir\`、\`pairing: write token file\`、\`pairing: finalize token file\`）；守护进程记录 \`failed to resolve pairing token\` 并以 1 退出。绝不带空令牌启动。

**边界约束**
- 生成的令牌恰好 26 个字符，取自 \`A\`–\`Z\` 与 \`2\`–\`7\`；两次生成结果不同。
- 由于显式令牌从不覆盖文件，即使中间有过显式令牌运行，之后的自动启动仍复用已保存的令牌。
- 任何错误文本和日志行都不含令牌；启动日志只写来源 \`explicit\` 或 \`auto\`。
- 吊销：停止守护进程、删除令牌文件、再次启动，即生成新令牌，所有持旧令牌的手机认证失败。删除文件不能吊销显式令牌。

**预期输出与拒收条件**
- 空目录中第一次自动解析：得到非空令牌，并出现权限为 \`0600\`、内容与之相同的 \`token\` 文件；第二次解析返回同一令牌；日志中从不出现它。
- 已有生成令牌时显式给出 \`explicit-token-abc\`：返回 \`explicit-token-abc\`，文件仍保存原生成令牌。
- 存放目录为 \`/dev/null/x/not-a-dir\`：返回错误与空结果，错误文本不含令牌。
- 来源标签：显式令牌为空得到 \`auto\`，否则得到 \`explicit\`。

**主见证**：配对包中的 TestEnsureTokenGeneratesPersistsReuses、TestEnsureTokenExplicitWins、TestGenerateTokenShape 与 TestErrorsNeverContainToken；守护进程入口的 TestResolveTokenExplicit、TestResolveTokenAutoGeneratesPersistsReuses、TestResolveTokenFailureIsFatal 与 TestTokenSource；两次账本运行中均为绿。

**原生图谱之外的证据**：吊销旅程（删除、重启、旧令牌被拒）在 f41ed2682 上没有任何驱动走过。`,
  },
  scripts: [t0, t1],
} satisfies L2;
