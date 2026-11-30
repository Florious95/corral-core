import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-stuck-or-broken-catalog-never-blocks-the-terminal';
import t0 from '@repo/server/internal/api/discovery_failure_test.go';
import t1 from '@repo/server/internal/api/nodeprobe_status_test.go';
import t2 from '@repo/server/internal/api/refresh_on_open_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A failed discovery or probe sample keeps the last good listing, answers list requests from it, and pushes no delta until a scan succeeds',
    zh: '发现或探针采样失败时保留上一份好列表、以它答复列表请求，并在扫描成功前不推送任何增量',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A scan generation whose discovery returns an error, or whose probe sample for any socket returns an error.

**State / Branches**
- A snapshot was published before: it stays published unchanged (catalog, snapshot and seq). Waiting list requests get a listing with those workspaces and the current seq; no list_delta is sent.
- Nothing published yet: waiting list requests get a listing with no workspaces and seq 1, never an error frame.
- Second-level subscribers served by that generation on the non-production schedule get an \`error\` frame with code \`internal\` and reason \`catalog refresh failed\`.
- The next successful scan is diffed against the retained snapshot (or against the empty baseline when only an empty listing was sent) and pushed as a list_delta to connections holding a listing.

**Boundary Rules**
- A probe failure is a scan failure: no partial and no empty replacement is published.
- When discovery returns both an error and a model, the error wins.
- The failure is logged (\`catalog: scan failed\`).

**Expected Output / Refusal**
- After a good scan of /ws/a with two sessions, scans start failing: list with req_id 3 returns a listing holding /ws/a with both sessions and seq at least 1.
- Scans failing for 150 ms after a good baseline: no frame at all reaches the connection within the next 200 ms.
- Scans failing from the start (an error and a model returned together): list with req_id 4 returns a listing with no workspaces and seq at least 1.
- Recovery whose model adds /ws/c with one session: a list_delta whose added_sessions hold exactly that session in /ws/c.
- A probe that starts failing after a good scan: the next rebuild reports an error and the published snapshot is the same object as before, still non-empty.

**Primary witness**: TestDiscoveryFailureRetainsLastGoodSnapshot, TestDiscoveryFailureFromStartReturnsEmptyListing, TestDiscoveryFailureDoesNotPushBogusDelta, TestDiscoveryRecoveryResumesDelta, TestDiscoveryRecoveryReachesConnectedClientFromStartFailure (real WebSocket, scripted discovery) and TestNodeprobeFailureDoesNotPublishEmptyReplacement, all GREEN in both ledger runs.

**Second witness**: TestRefreshOnOpenListFailureKeepsCache (a two-session listing survives a failed rescan, GREEN in both runs) states the same branch through a list request.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一代扫描的发现返回错误，或其中任一 socket 的探针采样返回错误。

**状态与分支**
- 之前发布过快照：它保持原样（目录、快照与 seq）。等待中的列表请求得到含这些工作区与当前 seq 的列表；不发送 list_delta。
- 尚未发布过：等待中的列表请求得到不含工作区、seq 为 1 的列表，绝不是错误帧。
- 在非生产调度下由这一代服务的二级订阅者收到 \`error\` 帧，code 为 \`internal\`，reason 为 \`catalog refresh failed\`。
- 下一次成功的扫描与保留的快照（或在只发过空列表时与空基线）计算差异，并作为 list_delta 推送给持有列表的连接。

**边界约束**
- 探针失败就是扫描失败：既不发布部分替换，也不发布空替换。
- 发现同时返回错误与模型时，以错误为准。
- 失败会记录日志（\`catalog: scan failed\`）。

**预期输出与拒收条件**
- 对含两个会话的 /ws/a 扫描成功后扫描开始失败：req_id 为 3 的 list 返回含 /ws/a 及其两个会话、seq 至少为 1 的列表。
- 成功基线之后扫描持续失败 150 毫秒：之后 200 毫秒内连接收不到任何帧。
- 从一开始就失败（同时返回错误与模型）：req_id 为 4 的 list 返回不含工作区、seq 至少为 1 的列表。
- 恢复后的模型新增含一个会话的 /ws/c：list_delta 的 added_sessions 恰好是 /ws/c 中的那个会话。
- 扫描成功后探针开始失败：下一次重建报告错误，已发布的快照仍是同一个对象且非空。

**主见证**：TestDiscoveryFailureRetainsLastGoodSnapshot、TestDiscoveryFailureFromStartReturnsEmptyListing、TestDiscoveryFailureDoesNotPushBogusDelta、TestDiscoveryRecoveryResumesDelta、TestDiscoveryRecoveryReachesConnectedClientFromStartFailure（真实 WebSocket、脚本化发现）与 TestNodeprobeFailureDoesNotPublishEmptyReplacement，两次账本运行均为绿。

**第二见证**：TestRefreshOnOpenListFailureKeepsCache（失败的重扫之后两会话列表仍保留，两次运行均为绿）通过列表请求陈述同一分支。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
