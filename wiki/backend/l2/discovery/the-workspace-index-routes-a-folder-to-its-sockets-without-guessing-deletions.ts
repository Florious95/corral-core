import parent from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import scenario from '@native/backend/e2e/e2e-catalog-the-session-menu-streams-live-agent-status';
import t0 from '@repo/server/internal/discovery/workspace_index_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The workspace index routes a folder to the sockets that serve it, and a socket missing from a scan keeps its routes until it is proven gone',
    zh: '工作区索引把文件夹路由到服务它的 socket；某次扫描缺失的 socket 在被证实消失之前保留其路由',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- After each successful host scan: the complete model plus the sockets proven removed (on the production daemon, known sockets whose file no longer exists).
- While a host scan runs: a partial model for each socket as soon as that socket's query finishes, with the query's start time. After each workspace refresh: the refreshed sockets' model, with its start time.
- Readers ask for the sockets of one folder, for all known sockets, or wait until a folder is routed.

**State / Branches**
- A socket present in an observation: its folder routes are replaced by the observed ones. A socket may serve several folders and a folder may span several sockets.
- A socket listed as removed: its routes are deleted.
- A socket absent from an observation and not listed as removed (slow, failed, timed out): its routes are kept.
- An observation that started before the socket's latest observation is ignored for that socket: it can neither replace fresh routes nor bring back a removed socket.
- A complete observation, even of an empty model, marks the index ready; a partial observation does not; a failed scan (no model) changes nothing.

**Boundary Rules**
- The sockets of an unknown folder are an empty list, never all host sockets.
- Returned lists are sorted copies; changing them never changes the index.
- Waiting for a folder returns as soon as the folder has a route or the index is ready; otherwise it ends with the caller's context error.
- Bookkeeping for a socket without routes is dropped after one minute.
- Concurrent readers and publishers are safe.

**Expected Output / Refusal**
- Panes (/s/1, /A), (/s/1, /B) and (/s/2, /A): /A routes to [/s/1, /s/2], /B to [/s/1], /unknown to [].
- /s/1 serves /A; a complete observation of only /s/2 at /B leaves /A routed; a complete empty observation with /s/1 removed leaves /A unrouted and /B routed.
- /s/1 observed at /A and then at /B: /A unrouted, /B routed to /s/1.
- An absent model leaves the index not ready; a complete empty model makes it ready.
- After a partial observation of /s/1 at /A: waiting for /A returns one socket, the index is not ready, and waiting for /B with a canceled context returns an error.
- A partial observation started one second earlier cannot move /s/1 back from /B to /A, and cannot resurrect /s/1 after a complete observation removed it.

**Primary witness**: all seven cases of workspace_index_test (TestWorkspaceIndexManyToManyAndDetachedRoutes, TestWorkspaceIndexOmittedSlowSocketIsNotDeletion, TestWorkspaceIndexMoveAndNewWorkspaceReplaceSocketRoutes, TestWorkspaceIndexReadyRequiresActualInventory, TestWorkspaceIndexConcurrentReadersAndPublisher, TestWorkspaceIndexPartialRouteDoesNotClaimUnknownWorkspaceEmpty, TestWorkspaceIndexOldEnumerationCannotRevokeScopedRoutesOrResurrectDeletedSocket), GREEN in both ledger runs.

**Evidence outside the native graph**: the scoped socket query that consumes these routes (\`DiscoverSockets\`: refuses a socket outside the discovery boundary, treats a vanished or refusing socket as empty, reports a timeout as an error) has no case that drives its branches.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 每次主机扫描成功后：完整模型，以及被证实已移除的 socket（生产守护进程上为文件已不存在的已知 socket）。
- 主机扫描进行中：每个 socket 的查询一结束就给出该 socket 的部分模型，带查询开始时间。每次工作区刷新后：被刷新 socket 的模型，带开始时间。
- 读者查询某个文件夹的 socket、全部已知 socket，或等待某个文件夹得到路由。

**状态与分支**
- 出现在观测中的 socket：其文件夹路由被观测到的路由替换。一个 socket 可服务多个文件夹，一个文件夹也可跨多个 socket。
- 被列为已移除的 socket：删除其路由。
- 未出现在观测中、也未被列为已移除的 socket（慢、失败、超时）：保留其路由。
- 开始时间早于该 socket 最新观测的观测，对该 socket 无效：既不能替换新路由，也不能让已移除的 socket 复活。
- 完整观测（哪怕是空模型）使索引就绪；部分观测不会；失败的扫描（无模型）不改变任何东西。

**边界约束**
- 未知文件夹的 socket 列表为空，绝不扩大为主机上的全部 socket。
- 返回的列表是排好序的副本，修改它们不影响索引。
- 等待某个文件夹时，只要该文件夹已有路由或索引已就绪就立即返回；否则以调用方上下文的错误结束。
- 没有路由的 socket 的记账信息一分钟后丢弃。
- 并发读写安全。

**预期输出与拒收条件**
- 面板 (/s/1, /A)、(/s/1, /B) 与 (/s/2, /A)：/A 路由到 [/s/1, /s/2]，/B 到 [/s/1]，/unknown 到 []。
- /s/1 服务 /A；只观测到 /s/2 在 /B 的完整观测之后 /A 仍有路由；随后一次空的完整观测并移除 /s/1，则 /A 无路由、/B 仍有路由。
- /s/1 先在 /A、后在 /B 被观测：/A 无路由，/B 路由到 /s/1。
- 无模型时索引不就绪；空的完整模型使其就绪。
- 部分观测到 /s/1 在 /A 之后：等待 /A 返回一个 socket，索引未就绪，用已取消的上下文等待 /B 返回错误。
- 开始时间早一秒的部分观测不能把 /s/1 从 /B 移回 /A，也不能在完整观测移除 /s/1 之后让它复活。

**主见证**：workspace_index_test 的全部七个用例（TestWorkspaceIndexManyToManyAndDetachedRoutes、TestWorkspaceIndexOmittedSlowSocketIsNotDeletion、TestWorkspaceIndexMoveAndNewWorkspaceReplaceSocketRoutes、TestWorkspaceIndexReadyRequiresActualInventory、TestWorkspaceIndexConcurrentReadersAndPublisher、TestWorkspaceIndexPartialRouteDoesNotClaimUnknownWorkspaceEmpty、TestWorkspaceIndexOldEnumerationCannotRevokeScopedRoutesOrResurrectDeletedSocket），两次账本运行均为绿。

**原生图谱之外的证据**：消费这些路由的限定 socket 查询（\`DiscoverSockets\`：拒绝发现边界之外的 socket，把已消失或拒绝连接的 socket 视为空，把超时报告为错误）没有任何用例驱动其分支。`,
  },
  scripts: [t0],
} satisfies L2;
