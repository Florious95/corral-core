import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-connected-phone-is-told-what-changed';
import t0 from '@repo/server/internal/api/diff_test.go';
import t1 from '@repo/server/internal/api/workspace_working_count_red_test.go';
import t2 from '@repo/server/internal/protocol/workspace_working_count_red_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/list-delta-sets-and-workspace-counts-follow-the-snapshot-difference.md',
  title: {
    en: 'A list_delta holds exactly the added, removed and changed sessions plus the workspaces whose session or working count changed',
    zh: 'list_delta 只包含新增、移除与变化的会话，以及会话数或工作中计数发生变化的工作区',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Two successive published snapshots of the catalog (previous and current), and every workspace placed in a \`listing\`.

**State / Branches**
- A listing workspace carries \`cwd\`, \`session_count\` (its number of sessions), \`working_count\` (its sessions whose \`activity\` is \`working\`; idle and unknown do not count) and \`sessions\`. Workspaces are sorted by \`cwd\`.
- \`added_sessions\`: refs only in the current snapshot. \`removed_refs\`: refs only in the previous one. \`changed_sessions\`: refs in both whose session value differs in any field (name, rows, cols, cwd, title, window fields, provider, activity, health, session_name, conversation). A ref is in at most one of the three.
- \`changed_workspaces\`: every current cwd that is new or whose session_count or working_count differs, plus, for every cwd that vanished, a record with session_count 0 and working_count 0. These records carry no \`sessions\`.
- No difference: all four sets empty, and the server sends nothing.

**Boundary Rules**
- Sets are sorted: sessions by ref, removed refs as strings, workspaces by cwd.
- A change that affects only a session (dimensions, name) produces no changed_workspaces record.
- A session that moves to another folder is a changed session carrying the new cwd; both the old and the new workspace are re-announced.
- \`working_count\` is always serialized, including 0, in both listing and list_delta; a listing without it decodes as 0.
- Protocol validation refuses a workspace whose working_count is negative or larger than its session_count, or whose cwd is empty.

**Expected Output / Refusal**
- Identical snapshots: empty delta.
- {%0 in /a} → {%0 in /a, %1 in /b}: added_sessions [ref \`/sock\\x1f%1\`, cwd /b]; changed_workspaces [/b, session_count 1]; nothing removed or changed.
- {%0 in /a} → {%0, %1 in /a}: added_sessions [only %1]; changed_workspaces [/a, session_count 2].
- {%0, %1 in /a} → {%0 in /a}: removed_refs [\`/sock\\x1f%1\`]; changed_workspaces [/a, session_count 1].
- {%0 in /a} → {}: removed_refs [\`/sock\\x1f%0\`]; changed_workspaces [/a, session_count 0, working_count 0].
- %0 resized 80×24 → 120×30: changed_sessions [rows 30, cols 120]; no changed_workspaces.
- %0 moves /a → /b with %1 staying in /a: changed_sessions [%0 with cwd /b]; no add or remove; changed_workspaces /a count 1 and /b count 1.
- Four sessions in /repo with activities working, working, idle and unknown: listing session_count 4, working_count 2. The single session of /repo going from working to idle: a list_delta with one changed_workspaces record whose working_count is 0.
- working_count 2 and 0 both appear on the wire in a listing and a list_delta.

**Primary witness**: the seven diff_test cases (TestDiffNoChangeYieldsEmptyDelta, TestDiffAddedSessionNewWorkspace, TestDiffAddedSessionExistingWorkspace, TestDiffRemovedSessionWorkspaceStillAlive, TestDiffRemovedLastSessionWorkspaceVanishes, TestDiffDimsChangeSuppressesWorkspaceFrame, TestDiffCrossCwdMigration), TestListingAggregatesWorkingPanesByWorkspace and TestWorkingToIdlePublishesChangedWorkspaceCount (real WebSocket), TestListingAndDeltaSerializeWorkingCountIncludingZero and TestLegacyListingWithoutWorkingCountDecodesAsZero, all GREEN in both ledger runs.

**Defect lead (found by a probe, not a contract)**: session_name is compared by the identity of the sampled value, not by its text. Two samples that report the same session_name text yield a changed_sessions entry: a probe run on a copy of the code at f41ed2682 returned changed_sessions=1, against 0 for the same sampled value or for two absent values. No witness covers this; on the production daemon it would push list_delta frames for unchanged Pi sessions (see folded).`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 目录先后发布的两份快照（前一份与当前一份），以及放入 \`listing\` 的每个工作区。

**状态与分支**
- 列表中的工作区携带 \`cwd\`、\`session_count\`（其会话数）、\`working_count\`（其中 \`activity\` 为 \`working\` 的会话数；idle 与 unknown 不计）与 \`sessions\`。工作区按 \`cwd\` 排序。
- \`added_sessions\`：只在当前快照中的 ref。\`removed_refs\`：只在前一份中的 ref。\`changed_sessions\`：两份中都有、但会话值任一字段不同的 ref（name、rows、cols、cwd、title、窗口字段、provider、activity、health、session_name、conversation）。一个 ref 至多出现在三者之一。
- \`changed_workspaces\`：每个新出现的、或 session_count 或 working_count 变化的当前 cwd；再加上每个已消失的 cwd 一条 session_count 0、working_count 0 的记录。这些记录不带 \`sessions\`。
- 没有差异：四组都为空，服务器什么都不发。

**边界约束**
- 各组有序：会话按 ref，移除的 ref 按字符串，工作区按 cwd。
- 只影响会话本身的变化（尺寸、名称）不产生 changed_workspaces 记录。
- 移到另一个文件夹的会话是一个携带新 cwd 的变化会话；新旧两个工作区都重新下发。
- \`working_count\` 在 listing 与 list_delta 中总是序列化，包括 0；不含它的列表解码为 0。
- 协议校验拒收 working_count 为负、大于 session_count，或 cwd 为空的工作区。

**预期输出与拒收条件**
- 两份相同快照：空增量。
- {/a 中的 %0} → {/a 中的 %0、/b 中的 %1}：added_sessions [ref \`/sock\\x1f%1\`，cwd /b]；changed_workspaces [/b，session_count 1]；没有移除与变化。
- {/a 中的 %0} → {/a 中的 %0、%1}：added_sessions [只有 %1]；changed_workspaces [/a，session_count 2]。
- {/a 中的 %0、%1} → {/a 中的 %0}：removed_refs [\`/sock\\x1f%1\`]；changed_workspaces [/a，session_count 1]。
- {/a 中的 %0} → {}：removed_refs [\`/sock\\x1f%0\`]；changed_workspaces [/a，session_count 0，working_count 0]。
- %0 尺寸从 80×24 变为 120×30：changed_sessions [rows 30，cols 120]；没有 changed_workspaces。
- %0 从 /a 移到 /b、%1 留在 /a：changed_sessions [cwd 为 /b 的 %0]；没有新增或移除；changed_workspaces 为 /a 计数 1 与 /b 计数 1。
- /repo 中四个会话的 activity 分别为 working、working、idle、unknown：列表 session_count 4、working_count 2。/repo 唯一的会话从 working 变为 idle：list_delta 含一条 working_count 为 0 的 changed_workspaces 记录。
- working_count 为 2 与 0 时都出现在 listing 与 list_delta 的线上内容中。

**主见证**：diff_test 的七个用例（TestDiffNoChangeYieldsEmptyDelta、TestDiffAddedSessionNewWorkspace、TestDiffAddedSessionExistingWorkspace、TestDiffRemovedSessionWorkspaceStillAlive、TestDiffRemovedLastSessionWorkspaceVanishes、TestDiffDimsChangeSuppressesWorkspaceFrame、TestDiffCrossCwdMigration），TestListingAggregatesWorkingPanesByWorkspace 与 TestWorkingToIdlePublishesChangedWorkspaceCount（真实 WebSocket），TestListingAndDeltaSerializeWorkingCountIncludingZero 与 TestLegacyListingWithoutWorkingCountDecodesAsZero，两次账本运行均为绿。

**缺陷线索（探针发现，不是契约）**：session_name 按采样值的身份而不是按文本比较。两次采样报告相同的 session_name 文本时会产生一条 changed_sessions：在 f41ed2682 代码副本上运行的探针得到 changed_sessions=1，而同一采样值或两次缺失时为 0。没有任何见证覆盖这一点；在生产守护进程上，它会为未变化的 Pi 会话推送 list_delta（见折叠附件）。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
