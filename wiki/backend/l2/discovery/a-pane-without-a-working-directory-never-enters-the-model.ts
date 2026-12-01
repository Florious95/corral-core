import parent from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import scenario from '@native/backend/e2e/e2e-discovery-a-phone-lists-every-agent-grouped-by-project';
import t0 from '@repo/server/internal/discovery/dead_pane_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-pane-without-a-working-directory-never-enters-the-model.md',
  title: {
    en: 'A pane whose working directory is unknown never enters the workspace model, while a replacement pane with a saved directory stays',
    zh: '工作目录未知的面板绝不进入工作区模型，带保存目录的替换面板则保留',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A scan of one tmux server lists every pane with the format whose directory field is the pane's current path, or, when that is empty, the pane option \`@corral_cwd\`.
- Model building receives the flat list of scanned panes.

**State / Branches**
- Directory field non-empty: the pane is kept and grouped under that directory.
- Directory field empty (an exited keep-alive pane with no saved directory): the scan drops the pane.
- Current path empty but \`@corral_cwd\` set (a managed replacement pane waiting to respawn): the pane is kept with the saved directory as its working directory.
- A pane with an empty directory handed straight to model building (bypassing the scan) is skipped there too.

**Boundary Rules**
- Exclusion depends only on the directory field being empty; command, window name and liveness do not matter.
- Workspaces are sorted by directory; panes inside one workspace by session name, window index, then pane id.

**Expected Output / Refusal**
- No workspace with an empty directory exists in the model, and no excluded pane appears in any workspace.
- Of two panes on one server, one with an empty directory and one in \`/repo\`, the model holds exactly one workspace, \`/repo\`, with the one pane \`%1\`.

**Primary witness**: TestScanServerSkipsDeadKeepalivePanes (real tmux server, a dead keep-alive pane, saved directory empty then set) and TestBuildModelSkipsUnknownWorkspaceCWD, both GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 扫描一个 tmux 服务器时，用一个格式串列出每个面板；其中目录字段取面板当前路径，为空时取面板选项 \`@corral_cwd\`。
- 建模接收扫描得到的扁平面板列表。

**状态与分支**
- 目录字段非空：保留该面板，并归入该目录。
- 目录字段为空（没有保存目录的已退出保活面板）：扫描丢弃该面板。
- 当前路径为空但设置了 \`@corral_cwd\`（等待重启的托管替换面板）：保留该面板，以保存目录作为其工作目录。
- 绕过扫描直接交给建模的空目录面板，在建模时同样被跳过。

**边界约束**
- 是否排除只取决于目录字段是否为空；命令、窗口名与存活状态都不影响。
- 工作区按目录排序；同一工作区内的面板依次按会话名、窗口序号、面板标识排序。

**预期输出与拒收条件**
- 模型中不存在目录为空的工作区，被排除的面板不出现在任何工作区中。
- 同一服务器上两个面板，一个目录为空、一个在 \`/repo\`，模型中恰好只有一个工作区 \`/repo\`，其中只有面板 \`%1\`。

**主见证**：TestScanServerSkipsDeadKeepalivePanes（真实 tmux 服务器、一个已退出的保活面板、保存目录先空后设置）与 TestBuildModelSkipsUnknownWorkspaceCWD，两次账本运行中均为绿。`,
  },
  scripts: [t0],
} satisfies L2;
