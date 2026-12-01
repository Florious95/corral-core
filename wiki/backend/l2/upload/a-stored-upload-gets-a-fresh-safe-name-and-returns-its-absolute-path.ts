import parent from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import scenario from '@native/backend/e2e/e2e-upload-an-image-posted-with-the-token-lands-on-the-host';
import t0 from '@repo/server/internal/api/upload_fs_test.go';
import t1 from '@repo/server/internal/api/api_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-stored-upload-gets-a-fresh-safe-name-and-returns-its-absolute-path.md',
  title: {
    en: 'An accepted upload is written under a sanitised, timestamp-prefixed name of at most 255 bytes that never overwrites a file, the answer is its absolute path, and folder failures answer 400 or 507 without paths',
    zh: '被接受的上传以清洗过、带时间戳前缀、不超过 255 字节且从不覆盖已有文件的名称写入，答复为其绝对路径，目录故障以不含路径的 400 或 507 答复',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An upload that passed the token, size and quota rules, with the client's file name from the multipart part.
- The upload folder: \`-upload-dir\` / \`AGENTMIRROR_UPLOAD_DIR\` with surrounding spaces trimmed, or, when that is empty, \`Downloads/agentmirror-uploads\` under the user's home directory. It is created with mode \`0700\` when missing, on every request.
- This contract covers where and under what name accepted bytes are written; whether they are accepted is the size and quota contract of this area.

**State / Branches**
- Folder path exists but is not a directory: 400 \`{"code":"upload_dir_invalid","reason":"upload directory is not a directory"}\`.
- Home directory unknown, or the folder cannot be created or inspected: 507 \`{"code":"upload_dir_unavailable","reason":"upload directory unavailable"}\`.
- Name: the base name of the client's name; every character other than ASCII letters, digits, \`.\`, \`-\` and \`_\` becomes \`_\` (one per character); an empty result becomes \`file\`. The stored name is \`upload-<UTC time as YYYYMMDDTHHMMSS>-\` followed by that name.
- The file is created exclusively with mode \`0600\`. If that creation fails for any reason (normally because the name already exists), one retry uses the prefix \`upload-<UTC time as YYYYMMDDTHHMMSS>000-<nanoseconds>-\`; if the retry also fails, or the folder is not writable: 507 \`{"code":"upload_write_failed","reason":"upload write failed"}\`.
- A failed write removes the partial file and answers 507 \`upload_write_failed\`.
- Success: 200, \`Content-Type: application/json\`, body \`{"path":"<absolute path>"}\`.

**Boundary Rules**
- The stored name is at most 255 bytes. Only the middle part is shortened: the prefix is kept, and an extension is kept when the text after the last dot is 1 to 8 ASCII letters or digits and the dot is not the first character. Shortening never splits a UTF-8 character, and an emptied middle becomes \`file\`.
- Because non-ASCII characters are already replaced, a name of 200 \`测\` plus \`.jpg\` is stored as the prefix, 200 \`_\` and \`.jpg\`, 227 bytes in total.
- The stored name never contains \`/\` or \`\\\`, is never \`.\` or \`..\`, and always lies directly in the upload folder.
- Error bodies are JSON \`{"code","reason"}\` with fixed text: they contain neither the folder path, the file name, the home directory nor the token; logs record only an errno class.

**Expected Output / Refusal**
- HOME set to a scratch folder and no upload folder configured: a JPEG named \`photo.jpg\` gives 200, an absolute path under \`<HOME>/Downloads/agentmirror-uploads\`, and a file with the same SHA-256; the body does not contain the token.
- A PNG named \`hello.png\` to a configured folder: 200, an absolute path, and a file with the same bytes.
- Upload folder set to a regular file: 400 \`upload_dir_invalid\`, and the body contains neither that path, its parent, the name \`blocked\`, the home directory nor the token.
- Upload folder of mode \`0555\`: 507 \`upload_write_failed\` with a non-empty reason.
- Name of 300 \`n\` plus \`.jpg\`: 200, stored name at most 255 bytes, ending \`.jpg\`; the same name uploaded twice gives two different paths with each file's own bytes.
- Shortening prefix \`upload-20260101T000000-\` with 400 \`a\`, with 300 \`n\` plus \`.jpg\`, with 200 \`测\` plus \`.jpg\`, and prefix \`upload-20260101T000000000-123456789-\` with 300 \`n\` plus \`.jpg\`: each result is at most 255 bytes, keeps the prefix and \`.jpg\` where present, and stays valid UTF-8 with a non-empty middle.

**Primary witness**: the thirteen cases of upload_fs_test.go, among them TestUploadDefaultWritableDirReturns200AndHash, TestUploadNotDirectoryIsNotInternal500, TestUploadUnwritableDirIsNotInternal500, TestUploadErrorResponsesDoNotLeakPathOrToken, TestUploadLongJpgDoesNotOverwrite and TestClipUploadLongUTF8KeepsJpgOnRuneBoundary, plus TestUploadPersistsFileAndReturnsPath; all GREEN in both ledger runs.

**Evidence outside the native graph**: the UTF-8 boundary rule is reachable only by calling the shortening step directly; through HTTP every name it receives is already ASCII (probe on a scratch copy of the pinned commit). The partial-write removal has no test.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次通过了令牌、大小与总量规则的上传，以及 multipart 段中客户端给出的文件名。
- 上传目录：\`-upload-dir\` / \`AGENTMIRROR_UPLOAD_DIR\` 去掉首尾空格后的值；为空时取用户主目录下的 \`Downloads/agentmirror-uploads\`。每次请求时，目录不存在则以 \`0700\` 权限创建。
- 本契约负责被接受的字节写到哪里、叫什么名字；是否接受由本域的大小与总量契约负责。

**状态与分支**
- 目录路径存在但不是目录：400 \`{"code":"upload_dir_invalid","reason":"upload directory is not a directory"}\`。
- 主目录未知，或目录无法创建或检查：507 \`{"code":"upload_dir_unavailable","reason":"upload directory unavailable"}\`。
- 文件名：取客户端文件名的基名；ASCII 字母、数字、\`.\`、\`-\`、\`_\` 以外的每个字符替换为一个 \`_\`；结果为空时改为 \`file\`。落盘名为 \`upload-<按 YYYYMMDDTHHMMSS 格式的 UTC 时间>-\` 加该名称。
- 以 \`0600\` 权限独占创建文件。创建因任何原因失败时（通常是该名称已存在），用前缀 \`upload-<按 YYYYMMDDTHHMMSS 格式的 UTC 时间>000-<纳秒数>-\` 重试一次；重试也失败，或目录不可写：507 \`{"code":"upload_write_failed","reason":"upload write failed"}\`。
- 写入失败时删除已写的部分文件，并答复 507 \`upload_write_failed\`。
- 成功：200，\`Content-Type: application/json\`，答复 \`{"path":"<绝对路径>"}\`。

**边界约束**
- 落盘名不超过 255 字节。只缩短中间部分：前缀保留；最后一个点之后是 1 到 8 个 ASCII 字母或数字、且点不是首字符时，扩展名保留。缩短从不切开一个 UTF-8 字符，中间部分被裁空时改为 \`file\`。
- 由于非 ASCII 字符已被替换，名为 200 个「测」加 \`.jpg\` 的文件落盘名为前缀、200 个 \`_\` 与 \`.jpg\`，共 227 字节。
- 落盘名从不含 \`/\` 或 \`\\\`，从不是 \`.\` 或 \`..\`，且总是直接位于上传目录之中。
- 错误答复是固定文本的 JSON \`{"code","reason"}\`：既不含目录路径、文件名、主目录，也不含令牌；日志只记录 errno 类别。

**预期输出与拒收条件**
- HOME 设为临时目录且未配置上传目录：上传名为 \`photo.jpg\` 的 JPEG 得到 200、位于 \`<HOME>/Downloads/agentmirror-uploads\` 之下的绝对路径，以及 SHA-256 相同的文件；答复不含令牌。
- 向配置的目录上传名为 \`hello.png\` 的 PNG：200、绝对路径、字节相同的文件。
- 上传目录被设为一个普通文件：400 \`upload_dir_invalid\`，答复既不含该路径、其父目录、名称 \`blocked\`、主目录，也不含令牌。
- 上传目录权限为 \`0555\`：507 \`upload_write_failed\`，原因非空。
- 文件名为 300 个 \`n\` 加 \`.jpg\`：200，落盘名不超过 255 字节、以 \`.jpg\` 结尾；同名上传两次得到两条不同路径，各自保存自己的字节。
- 缩短前缀 \`upload-20260101T000000-\` 加 400 个 \`a\`、加 300 个 \`n\` 与 \`.jpg\`、加 200 个「测」与 \`.jpg\`，以及前缀 \`upload-20260101T000000000-123456789-\` 加 300 个 \`n\` 与 \`.jpg\`：每个结果都不超过 255 字节，保留前缀与（若有的）\`.jpg\`，并保持为有效 UTF-8 且中间部分非空。

**主见证**：upload_fs_test.go 的十三个用例，其中包括 TestUploadDefaultWritableDirReturns200AndHash、TestUploadNotDirectoryIsNotInternal500、TestUploadUnwritableDirIsNotInternal500、TestUploadErrorResponsesDoNotLeakPathOrToken、TestUploadLongJpgDoesNotOverwrite 与 TestClipUploadLongUTF8KeepsJpgOnRuneBoundary，以及 TestUploadPersistsFileAndReturnsPath；两次账本运行中均为绿。

**原生图谱之外的证据**：UTF-8 边界规则只能通过直接调用缩短步骤触达；经 HTTP 进入的每个名称都已是 ASCII（在固定提交临时副本上运行的探针）。删除部分写入文件这一分支没有测试。`,
  },
  scripts: [t0, t1],
} satisfies L2;
