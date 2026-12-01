import parent from '@native/backend/l1/attention/agent-notifications-reach-the-phone';
import scenario from '@native/backend/e2e/e2e-attention-an-agent-notification-reaches-a-connected-phone';
import t0 from '@repo/server/internal/notify/store_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/notifications-sync-pages-a-frozen-view-of-retained-history.md',
  title: {
    en: 'notifications_sync pages, oldest first, through a frozen view of the last 1000 notifications and says when the client\'s cursor can no longer be continued',
    zh: 'notifications_sync 从最旧的开始，在最近 1000 条通知的冻结视图中分页，并在客户端游标无法接续时明确告知',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. Accepting and storing a single notification is stated in the store-before-push contract; this contract covers retention, the history view and paging.

**Trigger / Input**
- \`notifications_sync\` \`{req_id, cursor?:{stream_id, seq}, page_size?, page_token?}\` on a connection that negotiated \`notifications_v1\`.

**State / Branches**
- No \`page_token\`: a view is frozen over the records retained at that moment. \`page_size\` 0 or absent means 50.
  - No cursor: the view starts at the oldest retained record.
  - Cursor with another \`stream_id\`: \`reset_reason\` \`stream_reset\`, and the view starts at the oldest retained record.
  - Cursor whose \`seq\` + 1 is below the oldest retained \`seq\`: \`reset_reason\` \`retention_gap\`, and the view starts at the oldest retained record.
  - Otherwise the view starts at the first record whose \`seq\` is greater than the cursor's.
- With \`page_token\`: the view stored under that token on this connection continues where it stopped, and the token is consumed. An unknown, already used or foreign token gets \`error\` \`{code:"invalid_field", reason:"invalid or expired notification page_token"}\`.
- Reply \`notifications_page\` \`{req_id, ok:true, host_id, stream_id, snapshot_cursor, retained_from_seq, order:"asc", items, resume_cursor?, reset_reason?, next_page_token?}\`. \`items\` is \`[]\` rather than absent when empty; \`snapshot_cursor\` is the view's newest \`seq\` when it was frozen; \`resume_cursor\` is the last item's position; \`next_page_token\` is present only when more records remain in the view.
- Connection without \`notifications_v1\`: \`error\` code \`unsupported_type\`. Daemon without a store: \`unsupported_type\` with reason \`notifications unavailable\`.

**Boundary Rules**
- Retention: at most 1000 records. Accepting the 1001st drops the oldest one, together with its \`request_id\` for deduplication.
- An empty store reports \`head_seq\` and \`retained_from_seq\` as "0".
- Records arriving after a view is frozen never appear in that view's pages.
- Request validation: \`req_id\` at least 1; \`page_size\` at most 100; \`cursor\` and \`page_token\` are mutually exclusive; \`page_token\` cannot carry \`page_size\`; \`page_token\` at most 256 printable ASCII characters; a cursor's \`stream_id\` is a UUID v4 and its \`seq\` is "0" or a canonical decimal. A violation gets \`invalid_field\`.
- A page token is 24 random bytes in unpadded base64url, valid only on the connection that received it.

**Expected Output / Refusal**
- After 1001 accepts: \`head_seq\` "1001", \`retained_from_seq\` "2". A view without a cursor, paged by 100, gives 100 items starting at \`seq\` "2", says more remain, and its snapshot \`stream_id\` equals the store's.
- A cursor \`{stream_id:<store stream>, seq:"0"}\` on that store gives \`reset_reason\` \`retention_gap\` and a first item with \`seq\` "2".

**Primary witness**: TestRingAndFrozenPages (notify store_test.go), GREEN in both ledger runs, which covers retention, the frozen view, page size, continuation and \`retention_gap\`. The wire handling (default page size, token issue and expiry, the capability and availability refusals, the \`stream_reset\` branch) is not driven by any test.`,
    zh: `细化 ${parent}，回答 ${scenario}。单条通知的接收与保存写在「先保存后推送」契约中；本契约覆盖保留、历史视图与分页。

**触发与输入**
- 在协商了 \`notifications_v1\` 的连接上发送 \`notifications_sync\` \`{req_id, cursor?:{stream_id, seq}, page_size?, page_token?}\`。

**状态与分支**
- 不带 \`page_token\`：在当前保留的记录上冻结一个视图。\`page_size\` 为 0 或省略时取 50。
  - 没有游标：视图从最旧的保留记录开始。
  - 游标的 \`stream_id\` 不同：\`reset_reason\` 为 \`stream_reset\`，视图从最旧的保留记录开始。
  - 游标的 \`seq\` 加 1 小于最旧保留记录的 \`seq\`：\`reset_reason\` 为 \`retention_gap\`，视图从最旧的保留记录开始。
  - 其他情况：视图从第一条 \`seq\` 大于游标的记录开始。
- 带 \`page_token\`：本连接上以该令牌保存的视图从上次停下的位置继续，令牌随即作废。未知、已用过或来自其他连接的令牌得到 \`error\` \`{code:"invalid_field", reason:"invalid or expired notification page_token"}\`。
- 回复 \`notifications_page\` \`{req_id, ok:true, host_id, stream_id, snapshot_cursor, retained_from_seq, order:"asc", items, resume_cursor?, reset_reason?, next_page_token?}\`。\`items\` 为空时是 \`[]\` 而不是省略；\`snapshot_cursor\` 是视图冻结时最新的 \`seq\`；\`resume_cursor\` 是最后一项的位置；只有视图中还有剩余记录时才出现 \`next_page_token\`。
- 未协商 \`notifications_v1\` 的连接：code 为 \`unsupported_type\` 的 \`error\`。守护进程没有存储：\`unsupported_type\`，reason 为 \`notifications unavailable\`。

**边界约束**
- 保留：最多 1000 条。接收第 1001 条时丢弃最旧的一条，连同它用于去重的 \`request_id\`。
- 空存储报告的 \`head_seq\` 与 \`retained_from_seq\` 都是 "0"。
- 视图冻结之后到达的记录绝不会出现在该视图的分页中。
- 请求校验：\`req_id\` 至少为 1；\`page_size\` 最多 100；\`cursor\` 与 \`page_token\` 互斥；带 \`page_token\` 时不能带 \`page_size\`；\`page_token\` 最多 256 个可打印 ASCII 字符；游标的 \`stream_id\` 为 UUID v4，\`seq\` 为 "0" 或规范十进制数。违反时得到 \`invalid_field\`。
- 页令牌是 24 个随机字节的无填充 base64url 编码，只在收到它的连接上有效。

**预期输出与拒收条件**
- 接收 1001 条之后：\`head_seq\` 为 "1001"，\`retained_from_seq\` 为 "2"。不带游标的视图按 100 分页，得到从 \`seq\` "2" 开始的 100 项，并表明还有剩余；快照的 \`stream_id\` 等于存储的 \`stream_id\`。
- 在该存储上使用游标 \`{stream_id:<存储的流标识>, seq:"0"}\`：\`reset_reason\` 为 \`retention_gap\`，第一项的 \`seq\` 为 "2"。

**主见证**：TestRingAndFrozenPages（notify 包 store_test.go），两次账本运行中均为绿，覆盖保留、冻结视图、页大小、接续与 \`retention_gap\`。线协议处理（默认页大小、令牌签发与失效、能力与可用性拒绝、\`stream_reset\` 分支）没有任何测试驱动。`,
  },
  scripts: [t0],
} satisfies L2;
