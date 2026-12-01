import parent from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import scenario from '@native/backend/e2e/e2e-upload-an-image-posted-with-the-token-lands-on-the-host';
import t0 from '@repo/server/internal/api/api_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'POST /upload is served only to a request with exactly one Authorization header carrying Bearer and the pairing token; any other request gets a JSON 401 that echoes no credential and stores nothing',
    zh: 'POST /upload 只服务带恰好一个 Authorization 头、内容为 Bearer 加配对令牌的请求；其他请求得到不回显任何凭据、不保存任何文件的 JSON 401',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An HTTP request to \`/upload\` on the daemon's port, with its method and its \`Authorization\` header values.
- The pairing token the daemon resolved at start; the same token authenticates \`/ws\`.

**State / Branches**
- Method other than POST: 405 with header \`Allow: POST\` and the plain-text body \`method not allowed\`; the credential is not looked at.
- No \`Authorization\` header: 401, reason \`missing bearer token\`.
- More than one \`Authorization\` header, or a value that is not exactly two whitespace-separated words whose first is \`Bearer\` in any letter case and whose second is non-empty: 401, reason \`invalid authorization header\`.
- Well-formed header whose token differs from the pairing token: 401, reason \`invalid bearer token\`.
- Matching token: the request proceeds to the size, quota and storage rules of this area.

**Boundary Rules**
- Every 401 has \`Content-Type: application/json\`, \`WWW-Authenticate: Bearer\` and the body \`{"code":"unauthorized","reason":"<reason>"}\`.
- The comparison takes constant time with respect to the token.
- No answer, success or refusal, contains the configured token or the presented credential; the reasons are fixed strings.
- The credential is checked before the body is read, so a refused request writes nothing to the upload directory.

**Expected Output / Refusal**
- Pairing token \`test-token\`, one multipart file part: no header gives 401 with code \`unauthorized\` and a non-empty reason, and the directory stays empty; \`Bearer wrong-token\` gives the same; \`Bearer test-token\` gives 200 and exactly one stored file.
- No answer body in those three cases contains \`test-token\` or \`wrong-token\`.

**Primary witness**: TestUploadAuthentication (subtests missing credential, wrong credential, valid credential), GREEN in both ledger runs.

**Evidence outside the native graph**: the 405 branch, the duplicate-header branch and the case-insensitive scheme have no test; the white-box journey in the scenario always sends a valid token.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 发往守护进程端口 \`/upload\` 的 HTTP 请求，含其方法与 \`Authorization\` 头的取值。
- 守护进程启动时解析得到的配对令牌；同一令牌也用于 \`/ws\` 认证。

**状态与分支**
- 方法不是 POST：405，带头 \`Allow: POST\`，明文答复 \`method not allowed\`；不检查凭据。
- 没有 \`Authorization\` 头：401，原因 \`missing bearer token\`。
- 有多个 \`Authorization\` 头，或取值不是恰好两个以空白分隔的词（第一个是任意大小写的 \`Bearer\`、第二个非空）：401，原因 \`invalid authorization header\`。
- 格式正确但令牌与配对令牌不同：401，原因 \`invalid bearer token\`。
- 令牌匹配：请求进入本域的大小、总量与落盘规则。

**边界约束**
- 每个 401 都带 \`Content-Type: application/json\`、\`WWW-Authenticate: Bearer\`，答复为 \`{"code":"unauthorized","reason":"<reason>"}\`。
- 比较的耗时与令牌内容无关。
- 无论成功还是拒绝，任何答复都不含配置的令牌或请求出示的凭据；原因都是固定字符串。
- 凭据在读取请求体之前检查，因此被拒绝的请求不会向上传目录写入任何东西。

**预期输出与拒收条件**
- 配对令牌 \`test-token\`、一个 multipart 文件段：不带头得到 401，代码 \`unauthorized\`、原因非空，目录保持为空；\`Bearer wrong-token\` 结果相同；\`Bearer test-token\` 得到 200，且恰好保存一个文件。
- 上述三种情况的答复都不含 \`test-token\` 或 \`wrong-token\`。

**主见证**：TestUploadAuthentication（子用例 missing credential、wrong credential、valid credential），两次账本运行中均为绿。

**原生图谱之外的证据**：405 分支、重复头分支与大小写不敏感的认证方案都没有测试；场景中的白盒旅程总是发送有效令牌。`,
  },
  scripts: [t0],
} satisfies L2;
