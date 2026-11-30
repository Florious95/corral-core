import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-stuck-or-broken-catalog-never-blocks-the-terminal';
import t0 from '@repo/server/internal/api/scan_coordinator_test.go';
import t1 from '@repo/server/internal/api/refresh_on_open_test.go';
import t2 from '@repo/server/internal/api/idle_gate_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A list request is answered from a scan that starts after it; concurrent requests share one scan, and waiting is bounded per connection and in time',
    zh: '列表请求由在它之后开始的扫描答复；并发请求共享一次扫描，等待在连接数量与时间上都有上限',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A \`list\` frame \`{req_id}\` on an authenticated connection.
- The background cadence: a scan as soon as the first connection authenticates, then one every \`Options.ListInterval\` (default 2 s) while at least one authenticated connection exists.

**State / Branches**
- \`req_id\` 0 on the wire: refused with an \`error\` frame, code \`invalid_field\`, reason mentioning \`req_id\`; the connection stays usable.
- Otherwise the request is admitted into the waiting generation, i.e. a scan that starts after the request; a scan already running when the request arrives is never reused for it. At most one scan runs and at most one generation waits; every request arriving while a scan runs joins that one waiting generation.
- Each admission gets its own \`listing\` carrying its own \`req_id\`, even when several admissions share a \`req_id\`, and each is written once.
- Limits: 16 outstanding admissions per connection and 1024 in total. The 17th on one connection, or the 1025th overall, terminates that connection (\`catalog_backpressure\`) and no other.
- An admission whose listing is not written within 35 s of admission, or a scan running past 30 s, terminates the waiting connection (\`catalog_timeout\`); time spent queued for the writer counts.
- The connection's send queue (512 frames) full when a catalog frame is queued: the connection is terminated (\`catalog_backpressure\`).
- Server shutdown with admissions outstanding: those connections are terminated (\`catalog_closed\`) and every wait for the first catalog fails.
- A connection that closes cancels only its own admissions.

**Boundary Rules**
- One generation performs one discovery and one probe sample per socket.
- Termination closes the socket without a close frame; the reason appears only in the daemon log (\`ws: terminating connection\` with \`reason\`).
- With no authenticated connection and no second-level subscriber, no scan runs.
- Nothing is published by a scan that shutdown canceled.

**Expected Output / Refusal**
- While a scan is held: one \`list\` with req_id 10, then five with req_id 7 and a level2_subscribe, give one running and one waiting generation holding the five later requests with five distinct admissions; after release: six listings (one with 10, five with 7), and exactly two discoveries and two samples (one socket) in total.
- Three \`list\` frames with req_id 7, then one with 99, on one connection: three listings with 7 before the one with 99, each admission written once, nothing left outstanding.
- A connection with 16 admissions is still open; the 17th closes it. With 1024 admissions across 64 connections, one more on a new connection closes only that connection.
- An admission deadline is between 34 and 35 s after admission; forcing it past closes the connection with \`catalog_timeout\`, also when the listing was already queued behind a held writer.
- A sampling step held past 30 s closes the waiting connection with \`catalog_timeout\` within 32 s.
- Closing the server while a list waits closes that connection with \`catalog_closed\`; two cold waits fail and no snapshot is published.
- No authenticated connection and no subscriber for 40 ms with 5 ms intervals: zero discovery calls.

**Primary witness**: TestScanSingleFlightAndOnePendingGeneration, TestScanWaiterDeadlineCancelAndOverload (subtests zero-wire-rejected, zero-internal-cancel, queued-deadline, timely-duplicate-writes, per-connection, global, deadline, scan-deadline, cancel-one-preserves-other) and TestScanCoordinatorShutdownAndIdle (Discover, Sample, pending-List-gets-real-close, zero-auth-zero-L2), all GREEN in both ledger runs.

**Second witness (real API server and WebSocket client, scripted discovery)**: TestRefreshOnOpenListRescans pins that a second list sees a model changed after the first one; TestFirstAuthTriggersImmediateScan is the only direct witness that the first authentication starts a scan at once; TestListingLoopPausesWhenNoAuthedClient is the only witness that the loop parks after the last authenticated connection closes (the transition from one to none). All GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证连接上的 \`list\` 帧 \`{req_id}\`。
- 后台节奏：第一个连接认证时立即扫描一次，此后只要还有至少一个已认证连接，每隔 \`Options.ListInterval\`（默认 2 秒）扫描一次。

**状态与分支**
- 线上 \`req_id\` 为 0：以 \`error\` 帧拒收，code 为 \`invalid_field\`，reason 提到 \`req_id\`；连接仍可用。
- 否则请求被纳入等待中的那一代，即一次在请求之后才开始的扫描；请求到达时已在运行的扫描绝不复用于它。同一时刻最多一次扫描在运行、最多一代在等待；扫描运行期间到达的所有请求都并入这唯一的等待代。
- 每个准入都得到自己的 \`listing\`，带自己的 \`req_id\`，即使多个准入的 \`req_id\` 相同；每个只写一次。
- 上限：每连接 16 个未完成准入，全局 1024 个。同一连接的第 17 个、或全局第 1025 个，会终止该连接（\`catalog_backpressure\`），其他连接不受影响。
- 准入后 35 秒内列表没有写出，或扫描运行超过 30 秒：终止等待中的连接（\`catalog_timeout\`）；排队等待写出的时间也计入。
- 排入目录帧时连接的发送队列（512 帧）已满：终止该连接（\`catalog_backpressure\`）。
- 服务器关闭时仍有未完成准入：这些连接被终止（\`catalog_closed\`），所有等待首份目录的调用失败。
- 关闭的连接只取消它自己的准入。

**边界约束**
- 一代只做一次发现、每个 socket 一次探针采样。
- 终止时直接关闭 socket，不发送关闭帧；原因只出现在守护进程日志中（\`ws: terminating connection\`，带 \`reason\`）。
- 没有已认证连接、也没有二级订阅者时，不运行任何扫描。
- 被关闭操作取消的扫描不发布任何东西。

**预期输出与拒收条件**
- 扫描被卡住时：一个 req_id 为 10 的 \`list\`，随后五个 req_id 为 7 的 \`list\` 与一次 level2_subscribe，得到一代运行中、一代等待中，后者含这五个后到请求且五个准入身份互不相同；放行后共六份列表（一份 10、五份 7），总计恰好两次发现与两次采样（单个 socket）。
- 同一连接上三个 req_id 为 7 的 \`list\`，随后一个 99：先收到三份 7 的列表，再收到 99；每个准入只写一次，最终没有未完成准入。
- 有 16 个准入的连接仍然打开；第 17 个使其关闭。64 个连接共 1024 个准入时，新连接上再多一个只关闭该新连接。
- 准入期限在准入后 34 到 35 秒之间；强制越过期限会以 \`catalog_timeout\` 关闭连接，即使列表已排在被卡住的写出者后面。
- 采样步骤被卡住超过 30 秒：等待中的连接在 32 秒内以 \`catalog_timeout\` 关闭。
- 列表等待时关闭服务器：该连接以 \`catalog_closed\` 关闭；两个冷等待失败，且不发布任何快照。
- 没有已认证连接与订阅者、间隔 5 毫秒、持续 40 毫秒：发现调用次数为零。

**主见证**：TestScanSingleFlightAndOnePendingGeneration、TestScanWaiterDeadlineCancelAndOverload（子用例 zero-wire-rejected、zero-internal-cancel、queued-deadline、timely-duplicate-writes、per-connection、global、deadline、scan-deadline、cancel-one-preserves-other）与 TestScanCoordinatorShutdownAndIdle（Discover、Sample、pending-List-gets-real-close、zero-auth-zero-L2），两次账本运行均为绿。

**第二见证（真实 API 服务与 WebSocket 客户端，脚本化发现）**：TestRefreshOnOpenListRescans 钉住第二次列表能看到第一次之后变更的模型；TestFirstAuthTriggersImmediateScan 是“首次认证立即启动扫描”的唯一直接见证；TestListingLoopPausesWhenNoAuthedClient 是“最后一个已认证连接关闭后循环停驻”（从一到无的转换）的唯一见证。两次账本运行均为绿。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
