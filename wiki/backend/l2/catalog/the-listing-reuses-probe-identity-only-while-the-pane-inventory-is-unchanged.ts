import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-a-connected-phone-is-told-what-changed';
import t0 from '@repo/server/internal/api/inventory_sampler_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The host listing reuses probe observations only while a socket\'s pane inventory is unchanged, and re-checks them in the background without waiting',
    zh: '主机列表只在某 socket 的面板清单不变时复用探针观测，并在后台重新核验而不等待',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Every host scan on the production daemon (the probe is the verified runner). Panes are grouped per socket; each socket has a signature made of every pane's socket, session, window index, pane id, pane pid, foreground command and directory.

**State / Branches**
- A socket seen before with the same signature: its last observations are reused at once. If they are at least 2 s old and no refresh is running, a background refresh is queued (two workers, a queue of 64, 5 s per refresh; a full queue skips the refresh this time).
- A new socket or a changed signature: sampled inline, at most four sockets at once, and remembered.
- An inline sample failure: the scan fails with the first error (last good listing kept). A background refresh failure keeps the old observations.
- Sockets absent from the scan are forgotten.

**Boundary Rules**
- The listing never waits for a background refresh.
- Unknown providers are re-checked like known ones, so an agent started inside an existing shell becomes visible without a new pane.
- A changed pane pid (a replaced process) never inherits the old identity.
- Second-level workspace refreshes do not reuse observations; they always sample.

**Expected Output / Refusal**
- First scan: provider unknown. With the cached entry aged 3 s and the next probe call held, the following scan returns within one second while the held refresh starts; after release, scans return provider claude_code; exactly two probe calls in total.
- After a scan returning claude_code, the same pane with pid 321 while the probe now answers unknown: the next scan returns unknown.

**Primary witness**: TestWorkspaceInventoryCachedL1DoesNotWaitForStatusAndRechecksUnknown and TestWorkspaceInventoryChangedPIDRequiresFreshIdentity, both GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 生产守护进程（探针为经过校验的运行器）上的每次主机扫描。面板按 socket 分组；每个 socket 的签名由其每个面板的 socket、会话、窗口序号、面板标识、面板 PID、前台命令与目录组成。

**状态与分支**
- 之前见过且签名相同的 socket：立即复用其上次的观测。若观测已至少 2 秒且没有正在进行的刷新，则排入一次后台刷新（两个工作者、队列 64、每次刷新 5 秒；队列满时本次跳过）。
- 新 socket 或签名变化：内联采样（最多四个 socket 同时进行）并记住结果。
- 内联采样失败：扫描以第一个错误失败（保留上一份好列表）。后台刷新失败：保留旧观测。
- 本次扫描中不存在的 socket 被遗忘。

**边界约束**
- 列表从不等待后台刷新。
- 未知 provider 与已知的一样会被重新核验，因此在已有 shell 中启动的 agent 无需新面板即可出现。
- 面板 PID 变化（进程被替换）时绝不继承旧身份。
- 二级工作区刷新不复用观测，总是重新采样。

**预期输出与拒收条件**
- 第一次扫描：provider 为 unknown。缓存条目设为 3 秒前、下一次探针调用被卡住时，随后的扫描在一秒内返回，同时被卡住的刷新开始；放行后扫描返回 provider claude_code；探针总共恰好调用两次。
- 一次扫描返回 claude_code 之后，同一面板的 PID 变为 321，而探针此时回答 unknown：下一次扫描返回 unknown。

**主见证**：TestWorkspaceInventoryCachedL1DoesNotWaitForStatusAndRechecksUnknown 与 TestWorkspaceInventoryChangedPIDRequiresFreshIdentity，两次账本运行均为绿。`,
  },
  scripts: [t0],
} satisfies L2;
