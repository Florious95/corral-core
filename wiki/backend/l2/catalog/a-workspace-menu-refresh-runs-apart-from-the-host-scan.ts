import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-the-session-menu-streams-live-agent-status';
import t0 from '@repo/server/internal/api/workspace_refresh_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'On the production schedule a second-level refresh queries and samples only its own workspace, apart from the host scan, with bounded queues and deadlines',
    zh: '生产调度下的二级刷新只查询并采样自己的工作区，与主机扫描相互独立，队列与期限都有上限',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`level2_subscribe {workspace}\` when the server uses the default discovery source, which answers workspace queries (production). Each subscribed connection targets one workspace with its current epoch.

**State / Branches**
- Targets are queued as one job per workspace (at most 64 waiting workspaces and 1024 targets); two workers run jobs. A job asks discovery for that workspace only (its routed sockets), samples the probe for that workspace's sockets only, applies the identity filter, and sends the rows to the waiters whose current target is still that workspace and epoch.
- Subscriptions arriving after a job has started (its freshness cutoff) coalesce into one waiting job for that workspace.
- When a job finishes, the workspace is refreshed again \`Options.Level2Interval\` (default 2 s) later while it is still targeted.
- A waiter whose admission, queueing and execution together exceed 12 s, or a subscription refused because the queue is full, gets an \`error\` frame (\`internal\`, \`catalog refresh failed\`), never an empty level2_frame.
- A job whose waiters all left is canceled, and its late result is never sent.

**Boundary Rules**
- Independent of the host scan: a held host scan does not delay a workspace frame, and a workspace refresh starts no extra host scan.
- One blocked workspace occupies at most one of the two workers; other workspaces are still served.
- A workspace whose last session vanished gets a level2_frame whose wire form is \`"sessions":null\`.
- Refreshed refs can be subscribed to at once, before the next host scan; an empty result marks a listed workspace empty; a host scan that started before the refresh can neither bring back removed refs nor hide new ones, and only a later host scan retires the refreshed view. An unknown folder with an empty result leaves no trace.

**Expected Output / Refusal**
- Host scan held; level2_subscribe /A: a frame with one session; the host scan was called once in total; the probe sampled only /fixture/A.
- /B held in a worker; level2_subscribe /A on another connection: /A's frame with one session still arrives.
- /A held (ignoring cancellation), its model changed to pane %1, then 100 resubscribes: one running and one waiting job with one waiter; after release the frame carries only \`/fixture/A\\x1f%1\`.
- Subscribe /A (held), then /B: /B's frame arrives and the late /A result never replaces it; after /B's model empties, the next /B frame has no sessions and its JSON contains \`"sessions":null\`.
- A waiter whose deadline is forced past: the next frame is an \`error\` frame, not a level2_frame.
- A refreshed catalog with %1 published after an older host snapshot with %0: %1 resolves and %0 does not; a later empty refresh and a host publication that started before it resolve neither.
- A server built with an explicit empty socket-directory list uses the workspace refresh, and a workspace query for /unknown returns no workspace.

**Primary witness**: TestWorkspaceRefreshIndependentOfBlockedHostScan, TestWorkspaceRefreshOneBlockedWorkspaceDoesNotOccupyBothWorkers, TestWorkspaceRefreshPostCutoffBurstCoalescesAndDropsLateResult, TestWorkspaceRefreshSwitchRejectsOldPageAndPreservesNullEmpty, TestWorkspaceRefreshExpiredAdmissionIsErrorNotEmptySnapshot, TestWorkspaceRefreshCatalogProtectsNewRefsAndDeletionFromOlderGlobalScan and TestWorkspaceRefreshProductionDefaultActuallyUsesScopedSource, all GREEN in both ledger runs (scripted discovery and probe). No case asserts that this schedule stops refreshing after the last unsubscribe.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 服务器使用默认发现源（支持工作区查询，即生产环境）时的 \`level2_subscribe {workspace}\`。每个订阅连接以其当前纪元指向一个工作区。

**状态与分支**
- 目标按工作区排成一个作业（最多 64 个等待中的工作区、1024 个目标）；两个工作者执行作业。作业只向发现查询该工作区（其已路由的 socket），只对该工作区的 socket 做探针采样，应用身份过滤，并把结果行发给当前目标仍是该工作区与该纪元的等待者。
- 作业开始（其新鲜度截止点）之后到达的订阅合并为该工作区唯一的一个等待作业。
- 作业完成后，只要该工作区仍被指向，就在 \`Options.Level2Interval\`（默认 2 秒）之后再次刷新。
- 准入、排队与执行合计超过 12 秒的等待者，或因队列已满被拒的订阅，收到 \`error\` 帧（\`internal\`、\`catalog refresh failed\`），绝不是空的 level2_frame。
- 等待者全部离开的作业被取消，其迟到的结果绝不发送。

**边界约束**
- 与主机扫描相互独立：被卡住的主机扫描不会推迟工作区帧，工作区刷新也不会额外发起主机扫描。
- 一个被卡住的工作区至多占用两个工作者中的一个；其他工作区照常得到服务。
- 最后一个会话消失的工作区收到 level2_frame，其线上形式为 \`"sessions":null\`。
- 刷新得到的 ref 在下一次主机扫描之前即可订阅；空结果把一个列表中的工作区标记为空；在刷新之前开始的主机扫描既不能让已移除的 ref 复活，也不能隐藏新 ref，只有之后的主机扫描才会撤下刷新视图。未知文件夹的空结果不留痕迹。

**预期输出与拒收条件**
- 主机扫描被卡住；level2_subscribe /A：收到含一个会话的帧；主机扫描总共只被调用一次；探针只采样了 /fixture/A。
- /B 卡在一个工作者中；另一连接 level2_subscribe /A：/A 含一个会话的帧照常到达。
- /A 被卡住（忽略取消），其模型改为面板 %1，随后重新订阅 100 次：一个运行中作业与一个等待中作业，后者只有一个等待者；放行后帧中只有 \`/fixture/A\\x1f%1\`。
- 订阅 /A（被卡住）后订阅 /B：/B 的帧到达，迟到的 /A 结果绝不替换它；/B 的模型清空后，下一帧 /B 没有会话，其 JSON 含 \`"sessions":null\`。
- 等待者的期限被强制越过：下一帧是 \`error\` 帧，而不是 level2_frame。
- 在较旧的主机快照（含 %0）之后发布含 %1 的刷新目录：%1 可解析而 %0 不可；之后一次空刷新加上一次在它之前开始的主机发布，两者都不可解析。
- 以显式空 socket 目录列表构建的服务器使用工作区刷新，对 /unknown 的工作区查询返回空。

**主见证**：TestWorkspaceRefreshIndependentOfBlockedHostScan、TestWorkspaceRefreshOneBlockedWorkspaceDoesNotOccupyBothWorkers、TestWorkspaceRefreshPostCutoffBurstCoalescesAndDropsLateResult、TestWorkspaceRefreshSwitchRejectsOldPageAndPreservesNullEmpty、TestWorkspaceRefreshExpiredAdmissionIsErrorNotEmptySnapshot、TestWorkspaceRefreshCatalogProtectsNewRefsAndDeletionFromOlderGlobalScan 与 TestWorkspaceRefreshProductionDefaultActuallyUsesScopedSource，两次账本运行均为绿（脚本化发现与探针）。没有任何用例断言最后一次退订后该调度停止刷新。`,
  },
  scripts: [t0],
} satisfies L2;
