import parent from '@native/backend/l1/discovery/sessions-are-grouped-by-working-directory-and-named-from-tmux';
import scenario from '@native/backend/e2e/e2e-discovery-a-phone-lists-every-agent-grouped-by-project';
import t0 from '@repo/server/internal/discovery/model_test.go';
import t1 from '@repo/server/internal/discovery/scan_test.go';
import t2 from '@repo/server/internal/discovery/socket_inventory_regression_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Panes with the same working directory form one workspace across every socket, in a deterministic order',
    zh: '工作目录相同的面板跨所有 socket 组成一个工作区，且顺序确定',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The panes kept from every socket of one scan (panes with an empty directory never reach this step).

**State / Branches**
- Panes with equal directory strings form one workspace, whatever their socket, session name or window; different directory strings form different workspaces.
- A workspace's session count is its number of panes.
- Looking a workspace up by directory returns it only on an exact string match, and nothing otherwise.

**Boundary Rules**
- The directory string reported by tmux is the key as it is: the daemon resolves no symlink and trims no trailing separator (tmux itself reports canonical paths, such as /private/var/… on macOS).
- Workspaces are sorted by directory in byte order; the panes of one workspace by session name, then window index, then pane id. Input order never changes the output.
- The session name is a label and never decides grouping.
- The same session name and pane id on two sockets are two panes of the workspace.

**Expected Output / Refusal**
- Panes (alpha, /ws/a, %0), (beta, /ws/a, %0) and (gamma, /ws/b, %0): two workspaces, /ws/a with count 2 and /ws/b with count 1.
- Panes given as (zeta, /ws/z, %2), (alpha, /ws/a, %0), (alpha, /ws/a, %1), (beta, /ws/a, %0): workspace order [/ws/a, /ws/z]; pane sessions in /ws/a [alpha, alpha, beta].
- Two real tmux servers on different sockets, one pane each in the same folder: one workspace whose directory is the canonical folder path, count 2. Panes in two folders: two workspaces, each pane carrying its own session name (alpha, beta).
- Three servers \`default\`, \`ordinary\` and \`ta-team\`, each with session same-session, pane %0, in one folder: one workspace of three panes, all with session same-session and pane %0, and three distinct socket-qualified refs.

**Primary witness**: TestBuildModelAggregatesByCWD and TestBuildModelSortsDeterministically (pure), TestDiscoverAggregatesSameCWDAcrossSockets, TestDiscoverSeparatesDistinctCWDs and TestDiscoverIncludesTeamSocketWithSamePaneIdentity (real isolated tmux servers), all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次扫描中从每个 socket 保留下来的面板（目录为空的面板到不了这一步）。

**状态与分支**
- 目录字符串相同的面板组成一个工作区，不论其 socket、会话名或窗口；目录字符串不同则是不同的工作区。
- 工作区的会话数就是其面板数。
- 按目录查找工作区时只在字符串完全相等时返回，否则返回空。

**边界约束**
- tmux 报告的目录字符串原样作为键：守护进程不解析符号链接，也不去掉末尾分隔符（tmux 自身报告规范路径，例如 macOS 上的 /private/var/…）。
- 工作区按目录的字节序排序；同一工作区内的面板依次按会话名、窗口序号、面板标识排序。输入顺序从不改变输出。
- 会话名只是标签，从不决定分组。
- 两个 socket 上相同的会话名与面板标识是该工作区中的两个面板。

**预期输出与拒收条件**
- 面板 (alpha, /ws/a, %0)、(beta, /ws/a, %0) 与 (gamma, /ws/b, %0)：两个工作区，/ws/a 计数 2，/ws/b 计数 1。
- 按 (zeta, /ws/z, %2)、(alpha, /ws/a, %0)、(alpha, /ws/a, %1)、(beta, /ws/a, %0) 的顺序给出：工作区顺序 [/ws/a, /ws/z]；/ws/a 中面板的会话依次为 [alpha, alpha, beta]。
- 两个不同 socket 上的真实 tmux 服务器，各有一个面板在同一文件夹：一个工作区，目录为该文件夹的规范路径，计数 2。面板在两个文件夹：两个工作区，各面板带自己的会话名（alpha、beta）。
- 三个服务器 \`default\`、\`ordinary\` 与 \`ta-team\`，各有会话 same-session、面板 %0，位于同一文件夹：一个工作区、三个面板，会话都是 same-session、面板都是 %0，带 socket 的 ref 三个互不相同。

**主见证**：TestBuildModelAggregatesByCWD 与 TestBuildModelSortsDeterministically（纯函数），TestDiscoverAggregatesSameCWDAcrossSockets、TestDiscoverSeparatesDistinctCWDs 与 TestDiscoverIncludesTeamSocketWithSamePaneIdentity（真实隔离 tmux 服务器），两次账本运行均为绿。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
