import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-only-agents-identified-by-the-accepted-probe-are-listed';
import t0 from '@repo/server/internal/api/session_filter_regression_test.go';
import t1 from '@repo/server/internal/api/level2_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/panes-whose-provider-is-unknown-are-not-listed-when-the-probe-is-wired.md',
  title: {
    en: 'With the probe wired, panes whose provider is unknown are left out of the listing and the second-level menu, while known agents stay whatever their activity or health',
    zh: '接入探针时，provider 未知的面板不进入列表与二级菜单，已识别的 agent 无论 activity 或 health 如何都保留',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Every host scan and every workspace refresh, after the probe join, on a server built with \`Options.Nodeprobe\` set (the daemon always sets it).

**State / Branches**
- A pane whose provider is \`unknown\` or empty is removed: it appears in no \`listing\`, \`list_delta\` or \`level2_frame\`, and has no session ref for later operations.
- A pane with a known provider is kept, whatever its activity and health, unknown included.
- A workspace left without panes is removed.
- \`Options.Nodeprobe\` nil: no filter; every pane is listed with provider, activity and health \`unknown\`.

**Boundary Rules**
- The same filter serves the listing and the second-level menu, so identity can never make a workspace listed at one level empty at the other.
- Identity is the provider axis alone; titles, window names and commands never decide it.
- \`session_count\` and \`working_count\` count kept panes only.

**Expected Output / Refusal**
- Four panes in /fixture whose nodes are pi/idle/unknown health, grok/working/normal, codex/unknown/unknown and unknown/unknown/unknown (a bash shell): the listing has one workspace with three sessions, agent-idle (pi, idle, health unknown), agent-working (grok, working) and agent-unknown (codex, activity and health unknown), and no shell; the level2_frame for /fixture holds the same three and no shell.
- Without a probe, a pane titled "?l2-unknown-provider" appears in the level2_frame with provider unknown, activity unknown and its title unchanged.

**Primary witness**: TestListingAndLevel2ExcludeOrdinaryShell (real WebSocket, listing and second-level menu) and TestL2UnknownProviderIsRetainedWithoutTitleInference, both GREEN in both ledger runs. The filter on the production workspace refresh is the same code path, and no case drives it there.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 在以设置了 \`Options.Nodeprobe\` 的方式构建的服务器上（守护进程总会设置它），每次主机扫描与每次工作区刷新在探针关联之后。

**状态与分支**
- provider 为 \`unknown\` 或空的面板被移除：它不出现在任何 \`listing\`、\`list_delta\` 或 \`level2_frame\` 中，之后的操作也没有它的会话 ref。
- provider 已知的面板保留，不论其 activity 与 health，包括 unknown。
- 移除后没有面板的工作区也被移除。
- \`Options.Nodeprobe\` 为 nil：不过滤；每个面板都以 provider、activity 与 health 为 \`unknown\` 列出。

**边界约束**
- 列表与二级菜单使用同一个过滤，因此身份判定绝不会让一个在某一级列出的工作区在另一级变空。
- 身份只取 provider 轴；标题、窗口名与命令都不参与判定。
- \`session_count\` 与 \`working_count\` 只统计保留下来的面板。

**预期输出与拒收条件**
- /fixture 中四个面板，节点分别为 pi/idle/health unknown、grok/working/normal、codex/unknown/unknown 与 unknown/unknown/unknown（一个 bash shell）：列表中一个工作区含三个会话，agent-idle（pi、idle、health unknown）、agent-working（grok、working）与 agent-unknown（codex、activity 与 health 均为 unknown），没有 shell；/fixture 的 level2_frame 含同样三个会话，没有 shell。
- 没有探针时，标题为 "?l2-unknown-provider" 的面板出现在 level2_frame 中，provider 为 unknown、activity 为 unknown，标题不变。

**主见证**：TestListingAndLevel2ExcludeOrdinaryShell（真实 WebSocket，列表与二级菜单）与 TestL2UnknownProviderIsRetainedWithoutTitleInference，两次账本运行均为绿。生产工作区刷新上的过滤是同一段代码路径，但没有任何用例在那里驱动它。`,
  },
  scripts: [t0, t1],
} satisfies L2;
