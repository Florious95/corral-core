import parent from '@native/backend/l1/attention/agent-notifications-reach-the-phone';
import scenario from '@native/backend/e2e/e2e-attention-an-agent-notification-reaches-a-connected-phone';
import t0 from '@repo/server/internal/notify/store_test.go';
import t1 from '@repo/server/internal/api/notifications_test.go';
import t2 from '@repo/server/internal/protocol/notifications_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-daemon-stores-a-notification-before-pushing-it-to-negotiated-clients.md',
  title: {
    en: 'The daemon validates a notification, names its sender from the linked pane, writes it to disk, and only then pushes it to clients that negotiated notifications_v1',
    zh: '守护进程校验通知、根据关联面板确定发送者、写入磁盘，然后才推送给协商了 notifications_v1 的客户端',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. History paging and the 1000-record retention are stated in the history contract; this contract covers accepting, naming, storing and pushing one notification.

**Trigger / Input**
- \`POST /v1/notifications\` on the daemon's private Unix socket with JSON \`{request_id?, title?, body, session_ref?, level?}\` of at most 128 KiB.

**State / Branches**
- Any other method or path: HTTP 404 \`{"accepted":false,"error":"not_found"}\`. A body that is not JSON: 400 \`invalid_json\`.
- \`session_ref\` found in the catalog (on macOS also after swapping a \`/tmp/\` and \`/private/tmp/\` socket prefix): the record's \`session_ref\` is the catalog's ref, \`session_instance\` is \`pane-\` plus 32 hex digits derived from the socket, pane id and pane process id, \`workspace\` defaults to the pane's working directory, and \`agent_name\` is derived from the pane.
- \`session_ref\` absent or not in the catalog: \`session_ref\`, \`session_instance\` and \`agent_name\` are all left out of the record.
- \`agent_name\` derivation: the name projected from the pane's window name, pane title, working directory and command; when that projection can only offer a project name or a placeholder, the tmux session name is used instead; a name ending in \`leader\` (any case) becomes \`Leader\`. Any \`agent_name\` the caller supplies is ignored.
- New \`request_id\`, or none: a record is created with a fresh UUID v4 \`id\`, the store's \`host_id\` and \`stream_id\`, the next decimal \`seq\` (starting at "1"), a UTC timestamp with milliseconds, title default \`Agent 任务通知\` and level default \`success\`; it is written to disk, then sent as a \`notification\` frame to every connection that negotiated \`notifications_v1\`. Reply 200 \`{accepted:true, id, host_id, stream_id, seq, request_id}\`.
- Same \`request_id\` with the same content: the earlier record is returned with \`deduplicated:true\`, nothing is stored and nothing is pushed. Same \`request_id\` with different content: 409 \`request_id_conflict\`.
- The record fails validation: 400 \`not_accepted\`. Notifications disabled: 400 \`notifications_unavailable\`. A body larger than 128 KiB fails to decode and gets 400 \`invalid_json\`.

**Boundary Rules**
- Record validation: \`id\` and \`stream_id\` UUID v4; \`host_id\` 8 to 64 characters from \`A-Z a-z 0-9 - _\`; \`seq\` a canonical decimal above 0; timestamp \`YYYY-MM-DDTHH:MM:SS.sssZ\`; \`title\` 1 to 256 bytes and \`body\` 1 to 16384 bytes, neither only whitespace nor holding control characters other than newline, carriage return and tab; \`level\` one of \`info\`, \`success\`, \`warning\`, \`error\`; \`session_ref\` and \`session_instance\` present together or not at all; \`request_id\` at most 128 bytes without NUL, CR or LF.
- Storage: \`notifications.json\` in the state directory's \`notifications\` folder (folder mode 0700), written to a temporary file with mode 0600 and renamed over the old one; the host id is kept in \`notification-host-id\`. A restart reloads all records, request ids included. A store that fails to load disables notifications, and the daemon still serves terminals.
- The push is best effort: a connection whose send queue is full skips this frame and can fetch it through history. Connections without \`notifications_v1\` never receive \`notification\` frames.

**Expected Output / Refusal**
- \`request_id\` \`req-1\`, body \`first\`: stored, not a duplicate. The same again: the same \`id\` with \`deduplicated:true\`, also after reopening the store from disk. Body \`changed\` with \`req-1\`: request-id conflict.
- A client authenticated with \`notifications_v1\` and a catalog pane with window name \`developer\` on \`/tmp/notify-test.sock\` pane \`%7\`: publishing body \`检查全部通过\`, level \`success\` for that pane delivers a \`notification\` frame with the same \`id\`, that body and level, \`agent_name\` \`developer\` and the pane's \`session_ref\`.
- Window name / pane title / session → \`agent_name\`: developer / "π - developer - project" → developer; tester / "" → tester; pi / "π - leader - project" → Leader; pi / "π - 安卓开发leader - project" → Leader; Leader / "" → Leader; pi / "" → pi; "" / "" / fallback-agent → fallback-agent; a caller-supplied \`caller-spoof\` never appears, and the derived name survives a reload.
- An unknown pane \`%999\` with a caller-supplied \`agent_name\`: the record has no \`session_ref\`, \`session_instance\` or \`agent_name\`.

**Primary witness**: TestAcceptPersistsAndDeduplicates (notify store_test.go), TestPublishedNotificationReachesNegotiatedClient, TestNotificationAgentNameIsDerivedAndPersisted and TestNotificationTMUXAliasesResolveToCatalogIdentity (api notifications_test.go; the last one skips on hosts other than macOS, and the ledger host is macOS), and TestNotificationFramesRoundTrip (protocol notifications_test.go). All are GREEN in both ledger runs. The private socket's HTTP handler (404, 400, 409 and the reply shape) is not driven by any test; it was checked only by a probe on a scratch copy of f41ed2682.`,
    zh: `细化 ${parent}，回答 ${scenario}。历史分页与 1000 条保留写在历史契约中；本契约覆盖单条通知的接收、命名、保存与推送。

**触发与输入**
- 在守护进程的私有 Unix socket 上发送 \`POST /v1/notifications\`，JSON 为 \`{request_id?, title?, body, session_ref?, level?}\`，最大 128 KiB。

**状态与分支**
- 其他方法或路径：HTTP 404 \`{"accepted":false,"error":"not_found"}\`。正文不是 JSON：400 \`invalid_json\`。
- \`session_ref\` 能在目录中找到（在 macOS 上也会尝试互换 socket 前缀 \`/tmp/\` 与 \`/private/tmp/\`）：记录的 \`session_ref\` 取目录中的引用；\`session_instance\` 为 \`pane-\` 加上由 socket、面板标识和面板进程号算出的 32 个十六进制字符；\`workspace\` 默认取面板的工作目录；\`agent_name\` 由面板推导。
- 没有 \`session_ref\`，或在目录中找不到：记录中不出现 \`session_ref\`、\`session_instance\` 与 \`agent_name\`。
- \`agent_name\` 的推导：根据面板的窗口名、面板标题、工作目录和命令投影出名字；如果投影只能给出项目名或占位名，则改用 tmux 会话名；以 \`leader\` 结尾（不分大小写）的名字变为 \`Leader\`。调用方提供的任何 \`agent_name\` 都被忽略。
- 新的 \`request_id\` 或没有 \`request_id\`：创建一条记录，\`id\` 为新的 UUID v4，带上存储的 \`host_id\` 与 \`stream_id\`、下一个十进制 \`seq\`（从 "1" 开始）、精确到毫秒的 UTC 时间戳，标题默认 \`Agent 任务通知\`，级别默认 \`success\`；先写入磁盘，再作为 \`notification\` 帧发给每条协商了 \`notifications_v1\` 的连接。回复 200 \`{accepted:true, id, host_id, stream_id, seq, request_id}\`。
- 相同 \`request_id\` 且内容相同：返回先前的记录并带 \`deduplicated:true\`，不保存也不推送。相同 \`request_id\` 但内容不同：409 \`request_id_conflict\`。
- 记录校验失败：400 \`not_accepted\`。通知被禁用：400 \`notifications_unavailable\`。超过 128 KiB 的正文无法解码，得到 400 \`invalid_json\`。

**边界约束**
- 记录校验：\`id\` 与 \`stream_id\` 为 UUID v4；\`host_id\` 为 8 到 64 个字符，取自 \`A-Z a-z 0-9 - _\`；\`seq\` 为大于 0 的规范十进制数；时间戳格式为 \`YYYY-MM-DDTHH:MM:SS.sssZ\`；\`title\` 为 1 到 256 字节、\`body\` 为 1 到 16384 字节，都不能只有空白，也不能含换行、回车、制表符以外的控制字符；\`level\` 为 \`info\`、\`success\`、\`warning\`、\`error\` 之一；\`session_ref\` 与 \`session_instance\` 要么同时出现，要么都不出现；\`request_id\` 最多 128 字节，不含 NUL、CR、LF。
- 存储：状态目录的 \`notifications\` 子目录（权限 0700）中的 \`notifications.json\`，先写入权限为 0600 的临时文件，再重命名覆盖旧文件；主机标识保存在 \`notification-host-id\` 中。重启后重新载入全部记录，包括 request_id。存储加载失败时只禁用通知，守护进程仍然提供终端服务。
- 推送是尽力而为：发送队列已满的连接跳过这一帧，之后可通过历史取回。没有协商 \`notifications_v1\` 的连接永远收不到 \`notification\` 帧。

**预期输出与拒收条件**
- \`request_id\` 为 \`req-1\`、正文为 \`first\`：保存，不是重复。再发一次相同的：返回相同的 \`id\` 且 \`deduplicated:true\`，从磁盘重新打开存储后也一样。用 \`req-1\` 发送正文 \`changed\`：request_id 冲突。
- 客户端以 \`notifications_v1\` 认证，目录中有一个窗口名为 \`developer\`、位于 \`/tmp/notify-test.sock\` 面板 \`%7\` 的面板：为该面板发布正文 \`检查全部通过\`、级别 \`success\`，客户端收到 \`notification\` 帧，其 \`id\` 相同、正文与级别一致、\`agent_name\` 为 \`developer\`、\`session_ref\` 为该面板。
- 窗口名 / 面板标题 / 会话名 → \`agent_name\`：developer / "π - developer - project" → developer；tester / "" → tester；pi / "π - leader - project" → Leader；pi / "π - 安卓开发leader - project" → Leader；Leader / "" → Leader；pi / "" → pi；"" / "" / fallback-agent → fallback-agent；调用方提供的 \`caller-spoof\` 永远不会出现，推导出的名字在重新载入后仍然保留。
- 未知面板 \`%999\` 且调用方提供了 \`agent_name\`：记录中没有 \`session_ref\`、\`session_instance\` 与 \`agent_name\`。

**主见证**：TestAcceptPersistsAndDeduplicates（notify 包 store_test.go），TestPublishedNotificationReachesNegotiatedClient、TestNotificationAgentNameIsDerivedAndPersisted 与 TestNotificationTMUXAliasesResolveToCatalogIdentity（api 包 notifications_test.go；最后一个在 macOS 以外的主机上跳过，账本主机是 macOS），以及 TestNotificationFramesRoundTrip（protocol 包 notifications_test.go），两次账本运行中均为绿。私有 socket 的 HTTP 处理器（404、400、409 与回复形状）没有任何测试驱动，只在 f41ed2682 副本上用探针核对过。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
