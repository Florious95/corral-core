import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-connected-phone-is-told-what-changed';
import t0 from '@repo/server/internal/api/scan_coordinator_test.go';
import t1 from '@repo/server/internal/api/discovery_failure_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The listing seq advances only on a real change, and each connection that holds a listing receives each change once, after any listing of the same scan',
    zh: '列表 seq 只在真实变化时前进；每个已持有列表的连接对每次变化只收到一次，且排在同一次扫描的列表之后',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The end of every scan generation (list-driven or background).

**State / Branches**
- First successful publication: seq becomes 1 and no delta exists.
- A later successful scan whose difference to the previous snapshot is non-empty: seq increases by 1 and the delta carries the new seq. An empty difference: seq unchanged, no delta.
- A failed scan with list requests waiting while nothing was ever published: seq becomes 1 and the requests get an empty listing; the next successful scan is diffed against that empty baseline and pushed as a delta with seq 2.
- Each listing carries the current seq. Within one generation, listings are queued before any delta, and a connection answered by a listing in that generation does not also get its delta.
- A delta goes only to connections that have already received a listing and whose last seq is lower; their last seq then becomes the new seq.

**Boundary Rules**
- The catalog used to resolve refs, the snapshot used for listings and diffs, the second-level projection and seq are published together; no reader ever sees parts of two generations.
- A connection that never sent \`list\` receives no list_delta.
- A failed scan publishes nothing and leaves seq unchanged.
- A connection whose send queue overflows while catalog frames are queued is terminated (\`catalog_backpressure\`); other connections keep receiving listings.

**Expected Output / Refusal**
- Two scans of an unchanged model: seq stays 1. A following failed scan leaves catalog, snapshot and seq exactly as they were.
- Twenty consecutive generations, each changing one window name, never expose to a concurrent reader a catalog entry, snapshot session or second-level session from a different generation.
- Connection B holds a listing with seq S. Connection A sends list while the model changes: A receives a listing with seq S+1 and B a list_delta with seq S+1. A's immediately following list returns seq S+1 with no delta before it; B's last seq is S+1.
- A connection that listed during a total outage (empty listing) receives, on recovery, a list_delta whose added_sessions hold both reappeared sessions.

**Primary witness**: TestCatalogSnapshotSequenceAtomicCommit and TestListReplyDeltaWatermarkContinuity (with subtest slow-peer), plus TestDiscoveryRecoveryReachesConnectedClientFromStartFailure for the empty-baseline branch, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 每一代扫描结束时（由列表请求触发或后台触发）。

**状态与分支**
- 第一次成功发布：seq 变为 1，不存在增量。
- 之后一次成功扫描与前一份快照的差异非空：seq 加 1，增量携带新 seq。差异为空：seq 不变，没有增量。
- 从未发布过任何快照时，一次失败的扫描恰有列表请求在等待：seq 变为 1，这些请求得到空列表；下一次成功扫描以这个空基线计算差异，并以 seq 2 推送增量。
- 每份列表携带当前 seq。同一代中列表先于任何增量排队；在这一代已用列表答复过的连接不再收到这一代的增量。
- 增量只发给已收到过列表、且上次 seq 更低的连接；随后其上次 seq 变为新 seq。

**边界约束**
- 用于解析 ref 的目录、用于列表与差异的快照、二级投影与 seq 一起发布；任何读者都看不到两代混杂的状态。
- 从未发送过 \`list\` 的连接收不到 list_delta。
- 失败的扫描不发布任何东西，seq 不变。
- 排入目录帧时发送队列溢出的连接被终止（\`catalog_backpressure\`）；其他连接照常收到列表。

**预期输出与拒收条件**
- 对未变化的模型扫描两次：seq 保持 1。随后一次失败的扫描使目录、快照与 seq 完全保持原样。
- 连续二十代、每代改变一个窗口名：并发读者从未看到来自另一代的目录条目、快照会话或二级会话。
- 连接 B 持有 seq 为 S 的列表。连接 A 在模型变化时发送 list：A 收到 seq 为 S+1 的列表，B 收到 seq 为 S+1 的 list_delta。A 紧接着再发 list 返回 seq S+1，之前没有增量；B 的上次 seq 为 S+1。
- 在完全中断期间列过表（得到空列表）的连接，在恢复时收到 list_delta，其 added_sessions 含两个重新出现的会话。

**主见证**：TestCatalogSnapshotSequenceAtomicCommit 与 TestListReplyDeltaWatermarkContinuity（含子用例 slow-peer），以及覆盖空基线分支的 TestDiscoveryRecoveryReachesConnectedClientFromStartFailure，两次账本运行均为绿。`,
  },
  scripts: [t0, t1],
} satisfies L2;
