import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursorprovider/store_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The Cursor provider archive is a private, single-owner, bounded store whose identities survive a restart and whose blobs are read back only by their own digest',
    zh: 'Cursor 提供者的归档是私有、单一所有者、有上限的存储，身份在重启后保留，归档对象只能凭自己的摘要读回',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route reaches the provider at f41ed2682.

**Trigger / Input**
- OpenStore(dir); record save and load by key; blob archive and ReadBlob(digest); the revision counter; Close.

**State / Branches**
- dir must be absolute, else "cursor provider: store must be absolute". The directory and its "records" and "blobs" subdirectories are created with mode 0700; any of them that is not a directory or has group or other permission bits fails with "cursor provider: unsafe store permissions".
- An "owner.lock" file (mode 0600, opened without following symlinks) must be a private regular file ("cursor provider: unsafe ownership lock") and is locked exclusively without waiting; a second owner gets "cursor provider: instance store already owned".
- Opening counts the existing entries; a non-regular entry is "cursor provider: invalid archive entry"; more than 8192 entries or 256 MiB is the resource-budget error. A stored counter that is missing or zero is "cursor provider: corrupt revision counter".
- Records are JSON files named by the SHA-256 of their key, written through a temporary file, fsync, rename and a directory fsync; a write failure marks the store failed ("cursor provider: archive write outcome unknown") and every later operation returns that error.
- Blobs are stored under their SHA-256; archiving the same bytes again reuses the file, a same-named file of another size is "cursor provider: archive identity mismatch". The returned reference is \`{path:"/v1/blobs/<sha256>", size, sha256, media_type, expires_at}\` with expires_at 24 hours later; it is a logical name, not a served route.
- ReadBlob accepts only a 64-digit hex digest ("cursor provider: invalid blob identity" otherwise), reads only this store's blobs, and verifies the content hash ("cursor provider: corrupt blob").
- The revision counter is persisted on every step, so a reopened store continues from the last value. Close releases only the lock and keeps the data; a closed store refuses work ("cursor provider: archive closed").

**Boundary Rules**
- Limits: 256 MiB and 8192 entries per store, 1 MiB per record (save and load), 64 MiB per blob; exceeding any is the resource-budget error, never silent loss.

**Expected Output / Refusal**
- A fresh store's first counter value is 1; archived "literal public source" reads back unchanged; a second OpenStore on the same directory fails while the first is open; after Close a reopen succeeds, the next counter value is 2 and the saved record \`{"card_id":"stable"}\` loads back.
- ReadBlob("../escape") fails. With the byte limit set to the used size plus 2, archiving "cannot fit" fails.
- A directory chmod 0755 is refused.

**Primary witness**: TestStorePersistenceIdentityAndQuota and TestStoreRejectsPublicDirectory, both GREEN in both ledger runs. No case covers the entry limit, a corrupt counter, a write failure or a corrupt blob.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由能到达该提供者。

**触发与输入**
- OpenStore(dir)；按键保存与读取记录；归档对象与 ReadBlob(digest)；修订计数器；Close。

**状态与分支**
- dir 必须是绝对路径，否则为 "cursor provider: store must be absolute"。该目录及其 "records"、"blobs" 子目录以 0700 权限创建；任何一个不是目录或带组、其他用户权限位，都以 "cursor provider: unsafe store permissions" 失败。
- "owner.lock" 文件（权限 0600，打开时不跟随符号链接）必须是私有的普通文件（"cursor provider: unsafe ownership lock"），并以不等待的方式加独占锁；第二个所有者得到 "cursor provider: instance store already owned"。
- 打开时统计已有条目；非普通文件的条目为 "cursor provider: invalid archive entry"；超过 8192 个条目或 256 MiB 为资源预算错误。已存计数器缺失或为零时为 "cursor provider: corrupt revision counter"。
- 记录是以键的 SHA-256 命名的 JSON 文件，经临时文件、fsync、改名与目录 fsync 写入；写入失败会把归档标为失败（"cursor provider: archive write outcome unknown"），之后每个操作都返回该错误。
- 归档对象以其 SHA-256 存放；再次归档相同字节复用该文件，同名但大小不同的文件为 "cursor provider: archive identity mismatch"。返回的引用为 \`{path:"/v1/blobs/<sha256>", size, sha256, media_type, expires_at}\`，expires_at 为 24 小时之后；它只是逻辑名称，不是对外提供的路由。
- ReadBlob 只接受 64 位十六进制摘要（否则为 "cursor provider: invalid blob identity"），只读本归档的对象，并校验内容哈希（"cursor provider: corrupt blob"）。
- 修订计数器每前进一步都持久化，重新打开的归档从上次的值继续。Close 只释放锁并保留数据；已关闭的归档拒绝工作（"cursor provider: archive closed"）。

**边界约束**
- 上限：每个归档 256 MiB、8192 个条目，每条记录 1 MiB（保存与读取都受限），每个归档对象 64 MiB；超出任何一项都是资源预算错误，绝不静默丢失。

**预期输出与拒收条件**
- 新归档的第一个计数值为 1；归档的 "literal public source" 原样读回；第一个所有者打开期间，对同一目录的第二次 OpenStore 失败；Close 之后重新打开成功，下一个计数值为 2，保存的记录 \`{"card_id":"stable"}\` 能读回。
- ReadBlob("../escape") 失败。把字节上限设为已用大小加 2 时，归档 "cannot fit" 失败。
- chmod 为 0755 的目录被拒绝。

**主见证**：TestStorePersistenceIdentityAndQuota 与 TestStoreRejectsPublicDirectory，两次账本运行中均为绿。没有用例覆盖条目上限、损坏的计数器、写入失败或损坏的归档对象。`,
  },
  scripts: [t0],
} satisfies L2;
