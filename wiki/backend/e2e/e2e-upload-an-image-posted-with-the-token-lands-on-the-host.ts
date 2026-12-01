import images from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { uploadBearerToken, uploadDirSize, writeUpload, sanitizeBaseName, clipUploadFileName, defaultUploadDir } from '@repo/server/internal/api/upload.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'An image posted to the daemon with the pairing token lands on the host under a fresh name, and the answer carries its absolute path',
    zh: '携带配对令牌发往守护进程的图片以全新文件名落到主机上，答复带回它的绝对路径',
  },
  text: {
    en: `Validates ${images}.

**Executor**: a white-box journey that builds the real daemon binary from the pinned commit and posts multipart requests to it over loopback HTTP; no phone and no agent pane are needed.

**Driver**: four cases of the unit file upload_e2e_test.go beside the daemon entry point, GREEN in both ledger runs: TestUploadDaemonE2E, TestUploadDaemonDefaultDirE2E, TestUploadDaemonLongJpgE2E and TestUploadDaemonWriteDenied507. They live outside every e2e folder, so they are named here rather than scripted.

**Scenario script**: subtest upload_image_path_inject of TestLayer1 in the root harness. It is RED: the harness module does not compile at f41ed2682. It is also stale: its request carries no Authorization header, so even a compiling harness would get 401 from this daemon. It further types the returned path into a pane, which belongs to the message-injection contracts, not to this scenario.

**Code this scenario drives that no import can name**: the upload handler and the upload-directory resolution are methods of the API server.

**What a pass requires**: 200 with a JSON path whose file has the same SHA-256 as the sent bytes; the default directory is Downloads/agentmirror-uploads under HOME; long ASCII and long non-ASCII names both store at most 255 bytes, keep .jpg, contain no separator and never collide; a read-only upload directory answers 507; no answer body contains the token.

**What this track cannot prove**: the 401 refusal without a token and the folder quota (only the unit witnesses of the contracts below check them), the path reaching the agent's input, an upload over a real phone network, and portability (the daemon starts only on a host whose status-probe capability verifies, see the daemon scenario).`,
    zh: `验证 ${images}。

**执行者**：白盒旅程，由固定提交构建真实守护进程二进制，并通过回环 HTTP 向它发送 multipart 请求；不需要手机，也不需要 agent 面板。

**驱动**：守护进程入口旁单元文件 upload_e2e_test.go 中的四个用例，两次账本运行均为绿：TestUploadDaemonE2E、TestUploadDaemonDefaultDirE2E、TestUploadDaemonLongJpgE2E、TestUploadDaemonWriteDenied507。它们不在任何 e2e 目录下，因此只在此处点名，不作为脚本。

**场景脚本**：根夹具 TestLayer1 的子用例 upload_image_path_inject。它是红的：f41ed2682 上夹具模块无法编译。它还已过时：请求不带 Authorization 头，即使夹具能编译，这个守护进程也会返回 401。它还会把返回的路径敲进面板，那属于消息注入契约，不属于本场景。

**本场景驱动但无法用导入点名的代码**：上传处理器与上传目录解析都是 API 服务器的方法。

**通过条件**：返回 200 与 JSON 路径，该文件的 SHA-256 与发送的字节相同；默认目录是 HOME 下的 Downloads/agentmirror-uploads；超长 ASCII 名与超长非 ASCII 名落盘后都不超过 255 字节、保留 .jpg、不含分隔符且互不覆盖；只读上传目录返回 507；任何答复都不含令牌。

**本轨道无法证明的内容**：无令牌时的 401 拒绝与目录总量限额（只有下面各契约的单元见证检查它们）、路径进入 agent 输入、经真实手机网络上传，以及可移植性（守护进程只在状态探针能力校验通过的主机上启动，见守护进程场景）。`,
  },
  steps: [
    {
      en: 'Build agentmirrord from the pinned commit and start it on a free loopback port with -token <token>, a scratch -state-dir, a scratch -upload-dir and a scratch HOME; wait until the port accepts connections.',
      zh: '由固定提交构建 agentmirrord，以 -token <令牌>、临时 -state-dir、临时 -upload-dir 和临时 HOME 在空闲回环端口上启动；等待端口可以接受连接。',
    },
    {
      en: 'POST /upload with Authorization: Bearer <token> and one multipart part named file, filename photo.jpg, Content-Type image/jpeg; expect 200, a JSON body {"path": ...} without the token, and a file at that path with the same SHA-256 as the sent bytes.',
      zh: '携带 Authorization: Bearer <令牌> 向 /upload POST 一个 multipart 段，字段名 file、文件名 photo.jpg、Content-Type 为 image/jpeg；预期 200、不含令牌的 JSON 答复 {"path": ...}，且该路径上的文件与发送字节的 SHA-256 相同。',
    },
    {
      en: 'Start a daemon without -upload-dir and upload again; expect the returned path to lie under <HOME>/Downloads/agentmirror-uploads/.',
      zh: '不带 -upload-dir 启动守护进程并再次上传；预期返回的路径位于 <HOME>/Downloads/agentmirror-uploads/ 之下。',
    },
    {
      en: 'Upload a file named with 300 n characters plus .jpg and one named with 200 测 characters plus .jpg; expect 200 for both, stored names of at most 255 bytes that end in .jpg and contain no / or \\, two distinct paths, and intact bytes.',
      zh: '上传一个由 300 个 n 加 .jpg 命名的文件和一个由 200 个「测」加 .jpg 命名的文件；预期两者都返回 200，落盘名不超过 255 字节、以 .jpg 结尾、不含 / 或 \\，两条路径互不相同，字节完好。',
    },
    {
      en: 'Make the upload directory mode 0555 and upload; expect 507 and no token in the body.',
      zh: '把上传目录权限改为 0555 后上传；预期 507，答复中不含令牌。',
    },
  ],
  script: play0,
  drives: [run, uploadBearerToken, uploadDirSize, writeUpload, sanitizeBaseName, clipUploadFileName, defaultUploadDir],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [21, 22] },
  ],
} satisfies Scenario;
