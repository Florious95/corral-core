import parent from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import scenario from '@native/backend/e2e/e2e-upload-an-image-posted-with-the-token-lands-on-the-host';
import t0 from '@repo/server/internal/api/api_test.go';
import t1 from '@repo/server/internal/api/upload_fs_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/an-upload-is-capped-per-file-and-by-a-folder-quota.md',
  title: {
    en: 'An authenticated upload is refused with 413 above the per-file cap and with 507 when it would push the folder past 1 GiB, re-measured on every request, and nothing already stored is deleted',
    zh: '已认证的上传超过单文件上限时以 413 拒绝，会让目录总量超过 1 GiB 时以 507 拒绝，每次请求都重新测量，已有文件绝不被删除',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated \`POST /upload\` with a \`multipart/form-data\` body.
- The per-file cap: \`-max-upload-bytes\` / \`AGENTMIRROR_MAX_UPLOAD_BYTES\`, default \`20971520\`; \`0\` also means the default.
- The folder quota: a fixed \`1073741824\` bytes (1 GiB), not configurable.
- The regular files already in the upload folder, including ones other programs put there.
- This contract decides whether the bytes are accepted; where and under what name they are written is the storage contract of this area.

**State / Branches**
- Body not multipart: 400, plain text \`request must be multipart/form-data\`.
- No part with a file name: 400, plain text \`no file part in request\`. Parts without a file name before the first file part are skipped, whatever their field name.
- File part longer than the cap: 413, plain text \`file exceeds size limit\`.
- File part empty: 400, plain text \`empty file\`.
- Folder size could not be measured because listing is denied: the quota check is skipped and the write proceeds.
- Folder size could not be measured for another reason, including more than 65536 entries: 507 \`{"code":"upload_dir_unreadable","reason":"upload directory could not be measured"}\`.
- Measured size plus the new file's size above the quota: 507 \`{"code":"storage_limit_exceeded","reason":"upload directory size limit exceeded"}\`.

**Boundary Rules**
- A file exactly at the cap is accepted; one byte more is refused.
- The whole body may be at most the cap plus \`1048576\` bytes of multipart overhead; non-file parts that push it past that make the read fail with 400.
- Only regular files directly in the folder count; subfolders and symbolic links are ignored.
- The folder is measured afresh on every request, and the measurement and the write are serialised, so concurrent uploads and files added from outside cannot slip past the quota.
- Reaching the quota exactly is allowed; exceeding it is not.
- A refusal never deletes or changes a file already in the folder.

**Expected Output / Refusal**
- Cap 32 bytes, a 100-byte file: 413.
- Quota 10 bytes, an 8-byte file already present, a 3-byte upload: 507 with code \`storage_limit_exceeded\` and a non-empty reason, and the folder still holds only the existing file.
- Quota 50 bytes: a 50-byte upload gives 200; after another program adds a 50-byte file, a further 50-byte upload gives 507 \`storage_limit_exceeded\`, and the folder totals 100 bytes.
- A folder of mode \`0333\` (writable, not listable): the upload gives 200 and the stored bytes match.

**Primary witness**: TestUploadTooLarge and TestUploadDirectoryLimit, with TestUploadExternalAddDoesNotBypassQuota and TestUploadUnreadableButWritableDirStillWrites, all GREEN in both ledger runs. The quota cases shrink the quota inside the test; at run time it is always 1 GiB.

**Evidence outside the native graph**: the exact-cap boundary was settled by a probe on a scratch copy of the pinned commit, not by a test; the empty-file, no-file-part, non-multipart and too-many-entries branches have no test.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次已认证、请求体为 \`multipart/form-data\` 的 \`POST /upload\`。
- 单文件上限：\`-max-upload-bytes\` / \`AGENTMIRROR_MAX_UPLOAD_BYTES\`，默认 \`20971520\`；\`0\` 也表示默认值。
- 目录总量上限：固定为 \`1073741824\` 字节（1 GiB），不可配置。
- 上传目录中已有的常规文件，包括其他程序放进去的文件。
- 本契约决定字节是否被接受；写到哪里、用什么名字由本域的落盘契约负责。

**状态与分支**
- 请求体不是 multipart：400，明文 \`request must be multipart/form-data\`。
- 没有带文件名的段：400，明文 \`no file part in request\`。第一个文件段之前不带文件名的段被跳过，与其字段名无关。
- 文件段超过上限：413，明文 \`file exceeds size limit\`。
- 文件段为空：400，明文 \`empty file\`。
- 因列目录被拒而无法测量目录大小：跳过总量检查，继续写入。
- 因其他原因无法测量，包括条目超过 65536 个：507 \`{"code":"upload_dir_unreadable","reason":"upload directory could not be measured"}\`。
- 测得的大小加上新文件大小超过总量上限：507 \`{"code":"storage_limit_exceeded","reason":"upload directory size limit exceeded"}\`。

**边界约束**
- 恰好等于上限的文件被接受；多一个字节即被拒绝。
- 整个请求体最多为上限加 \`1048576\` 字节的 multipart 开销；非文件段使其超出时读取失败，返回 400。
- 只统计直接位于目录中的常规文件；子目录与符号链接被忽略。
- 每次请求都重新测量目录，且测量与写入串行执行，因此并发上传和外部加入的文件都无法绕过总量上限。
- 恰好达到总量上限是允许的，超过则不允许。
- 拒绝从不删除或修改目录中已有的文件。

**预期输出与拒收条件**
- 上限 32 字节、100 字节的文件：413。
- 总量上限 10 字节、已有一个 8 字节文件、上传 3 字节：507，代码 \`storage_limit_exceeded\`、原因非空，目录中仍只有原文件。
- 总量上限 50 字节：上传 50 字节得到 200；另一个程序加入一个 50 字节文件后，再上传 50 字节得到 507 \`storage_limit_exceeded\`，目录总量为 100 字节。
- 权限为 \`0333\` 的目录（可写不可列）：上传得到 200，保存的字节一致。

**主见证**：TestUploadTooLarge 与 TestUploadDirectoryLimit，以及 TestUploadExternalAddDoesNotBypassQuota 与 TestUploadUnreadableButWritableDirStillWrites，两次账本运行中均为绿。总量用例在测试内部调小了上限；运行时它总是 1 GiB。

**原生图谱之外的证据**：恰好等于上限的边界由在固定提交临时副本上运行的探针确认，而非测试；空文件、无文件段、非 multipart 与条目过多这几个分支没有测试。`,
  },
  scripts: [t0, t1],
} satisfies L2;
