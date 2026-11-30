import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-only-agents-identified-by-the-accepted-probe-are-listed';
import t0 from '@repo/server/internal/nodeprobe/nodeprobe_test.go';
import t1 from '@repo/server/internal/api/nodeprobe_status_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Probe rows are joined to panes only by socket, session, window index and pane id, once per socket, and anything but a single match stays unknown',
    zh: '探针行只按 socket、会话、窗口序号与面板标识关联到面板，每个 socket 采样一次，非唯一匹配一律保持 unknown',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`SampleModel(ctx, model, sampler)\` after each discovery: the model's panes grouped by socket.

**State / Branches**
- One sample per distinct socket, in sorted socket order; a model without panes takes no sample.
- Each pane is matched to the report's nodes by the key (report socket, session, pane id, window index).
- Exactly one matching node: the pane's observation is that node's provider, activity, session_name and health.
- No matching node, or more than one: provider, activity and health \`unknown\`, session_name absent.
- Any sample error: the whole call fails and returns no observations.
- Observations are keyed by \`<socket>\\x1f<pane id>\`, the session ref.

**Boundary Rules**
- The join never uses titles, window names or the node's own name; a node must match all four parts of the key.
- The four axes are independent: a change of activity, health or session_name alone changes the published session (a changed_sessions entry in the next delta, and new second-level content).

**Expected Output / Refusal**
- Panes (/s1, a, %0, window 2), (/s1, missing, %9, window 0), (/s2, b, %1, window 0) with nodes (/s1: a, %0, window 2, pi working normal) and (/s2: b, %1, window 0, unknown unknown unknown): exactly one sample each for /s1 and /s2; \`/s1\\x1f%0\` working; \`/s2\\x1f%1\` provider unknown; \`/s1\\x1f%9\` entirely unknown.
- Two identical nodes for one pane: that pane is entirely unknown.
- An empty model: no sample and an empty result.
- One session observed as pi/working/session_name seat/normal and then as pi/idle/no session_name/abnormal: one changed_sessions entry with activity idle and no session_name, status equal to activity, and different second-level content.

**Primary witness**: TestSampleModelStructuralJoinAndOncePerSocket, TestSampleModelDuplicateIsUnknown, TestSampleModelNoSocketsDoesNotRun and TestFourAxesPropagateThroughListingDeltaAndLevel2Key, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 每次发现之后的 \`SampleModel(ctx, model, sampler)\`：模型中的面板按 socket 分组。

**状态与分支**
- 每个不同的 socket 采样一次，按 socket 排序的顺序进行；没有面板的模型不采样。
- 每个面板按键（报告的 socket、会话、面板标识、窗口序号）匹配报告中的节点。
- 恰好一个匹配节点：面板的观测取该节点的 provider、activity、session_name 与 health。
- 没有匹配节点或多于一个：provider、activity 与 health 为 \`unknown\`，session_name 缺失。
- 任一采样出错：整个调用失败，不返回任何观测。
- 观测以 \`<socket>\\x1f<面板标识>\`（即会话 ref）为键。

**边界约束**
- 关联从不使用标题、窗口名或节点自己的名称；节点必须与键的四个部分全部相符。
- 四个轴相互独立：只改变 activity、health 或 session_name 也会改变发布的会话（下一份增量中出现 changed_sessions，二级内容也随之变化）。

**预期输出与拒收条件**
- 面板 (/s1, a, %0, 窗口 2)、(/s1, missing, %9, 窗口 0)、(/s2, b, %1, 窗口 0)，节点 (/s1: a, %0, 窗口 2, pi working normal) 与 (/s2: b, %1, 窗口 0, unknown unknown unknown)：/s1 与 /s2 各恰好采样一次；\`/s1\\x1f%0\` 为 working；\`/s2\\x1f%1\` 的 provider 为 unknown；\`/s1\\x1f%9\` 完全 unknown。
- 同一面板有两个相同节点：该面板完全 unknown。
- 空模型：不采样，结果为空。
- 一个会话先被观测为 pi/working/session_name 为 seat/normal，再被观测为 pi/idle/无 session_name/abnormal：一条 changed_sessions，activity 为 idle、没有 session_name，status 等于 activity，二级内容不同。

**主见证**：TestSampleModelStructuralJoinAndOncePerSocket、TestSampleModelDuplicateIsUnknown、TestSampleModelNoSocketsDoesNotRun 与 TestFourAxesPropagateThroughListingDeltaAndLevel2Key，两次账本运行均为绿。`,
  },
  scripts: [t0, t1],
} satisfies L2;
