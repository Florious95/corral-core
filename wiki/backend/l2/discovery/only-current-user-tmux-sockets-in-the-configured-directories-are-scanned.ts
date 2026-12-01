import parent from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import scenario from '@native/backend/e2e/e2e-discovery-a-phone-lists-every-agent-grouped-by-project';
import t0 from '@repo/server/internal/discovery/scan_filter_test.go';
import t1 from '@repo/server/internal/discovery/socket_inventory_regression_test.go';
import t2 from '@repo/server/internal/discovery/model_test.go';
import t3 from '@repo/server/internal/api/connected_idle_economy_test.go';
import t4 from '@repo/server/internal/api/workspace_refresh_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/only-current-user-tmux-sockets-in-the-configured-directories-are-scanned.md',
  title: {
    en: 'A host scan walks only the configured tmux socket directories and queries only current-user sockets outside test trees',
    zh: '主机扫描只遍历配置的 tmux socket 目录，并且只查询测试树之外的当前用户 socket',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A host scan. Its directory list is: \`Options.DiscoverySocketDirs\` when non-nil (copied when the server is built, so later changes to the caller's slice have no effect); otherwise the environment variable \`AGENTMIRROR_E2E_DISCOVERY_SOCKET_DIRS\` when set (split on the OS path-list separator; set but empty means an empty list); otherwise the default list: \`$TMUX_TMPDIR/tmux-<uid>\` when \`TMUX_TMPDIR\` is set, then \`/tmp/tmux-<uid>\` and \`/private/tmp/tmux-<uid>\`, where entries that resolve through symlinks to the same directory are listed once.
- \`Options.DiscoverySocketDirs\` and the variable are ignored when \`Options.Discoverer\` is supplied.
- Each non-directory entry of a directory is a socket candidate; the first comma-separated field of \`TMUX\` names the current tmux socket.

**State / Branches**
- Directory basename exactly \`tmux-<current uid>\`: its entries are considered. Basename \`tmux-<other>\`: skipped as \`other_uid_directory\`; any other basename: skipped as \`unknown_directory\`; no entry of a skipped directory is examined. A missing directory is skipped without error.
- Candidate basename starting with \`test-\` or \`e2e-\`, or any path component starting with \`e2e-\` or \`agentmirror-tmux-test-\`, or a path containing \`.team/nodes/<name>/tmp\`: skipped as \`isolated_path\`.
- Otherwise allowed: the \`TMUX\` socket as \`tmux_env_socket\`, basename \`default\` as \`default_socket\`, any other name (Team-agent \`ta-*\` sockets included) as \`user_socket\`.
- Every decision is logged at debug level with \`path\`, \`classification\` and \`action\` (\`allow\` or \`skip\`).

**Boundary Rules**
- Classification never touches the socket: a skipped candidate never causes a tmux child process.
- An explicit list, including an empty one, is never widened with the defaults; an empty explicit list scans nothing, and a workspace query for an unknown folder then returns no workspace.
- The default list is never empty.
- Every allowed socket contributes its panes under its own socket path; the same session name and pane id on different sockets are different panes.

**Expected Output / Refusal**
- One \`tmux-<uid>\` directory holding listeners \`default\`, the \`TMUX\` socket \`focus\`, \`ta-team\`, \`mystery\` and \`e2e-isolated\`, plus \`tmux-<uid+1>/default\`: exactly four tmux invocations, one \`-S <socket> … list-panes\` each for default, focus, ta-team and mystery; none for the isolated or other-uid socket; four workspaces; skip and allow log lines carry the three operands.
- \`default\` plus two named sockets plus one stale socket, all in one folder: one workspace of three panes with three distinct socket-qualified refs; killing one named server drops only its pane and recreating it brings the pane back.
- \`TMUX_TMPDIR\` set: \`$TMUX_TMPDIR/tmux-<uid>\` is in the default list and no two entries resolve to the same directory.
- The variable set to one isolated directory: the server uses exactly that list and the only tmux target is that directory's socket. Nil option and unset variable: the default list; an explicit empty option stays an empty, non-nil list.

**Primary witness**: TestDiscoverScanFilterCommandBoundary (a PATH-fronted tmux spy records every argv) and TestDiscoverIncludesEveryCurrentUserSocket; also TestDiscoverIncludesTeamSocketWithSamePaneIdentity, TestIssue10ScopedLifecycle, TestDefaultSocketDirsNoDuplicates, TestDefaultSocketDirsHonorsTMUXTMPDIR, TestConnectedIdleEconomyScopedDiscoveryConsumesOnlyExplicitDirs, TestConnectedIdleEconomyProductionDiscoveryDefaultIsUnchanged and TestWorkspaceRefreshProductionDefaultActuallyUsesScopedSource, all GREEN in both ledger runs.

**Evidence outside the native graph**: most cases drive \`DiscoverWithDirs\`; the production default calls \`DiscoverIndexed\` (up to four sockets at once, routes published per socket), which shares these classification rules but is driven only by the one-socket real-tmux case and the empty-scope case above.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次主机扫描。目录列表依次取：非 nil 的 \`Options.DiscoverySocketDirs\`（构建服务器时复制，调用方之后修改切片不影响）；否则在设置了环境变量 \`AGENTMIRROR_E2E_DISCOVERY_SOCKET_DIRS\` 时取它（按操作系统路径列表分隔符切分；设置为空即空列表）；否则取默认列表：设置了 \`TMUX_TMPDIR\` 时的 \`$TMUX_TMPDIR/tmux-<uid>\`，然后是 \`/tmp/tmux-<uid>\` 与 \`/private/tmp/tmux-<uid>\`，经符号链接解析后指向同一目录的条目只列一次。
- 提供了 \`Options.Discoverer\` 时，\`Options.DiscoverySocketDirs\` 与该环境变量都被忽略。
- 目录中每个非目录条目都是 socket 候选；\`TMUX\` 的第一个逗号分隔字段指明当前 tmux socket。

**状态与分支**
- 目录基名恰为 \`tmux-<当前 uid>\`：考察其条目。基名为 \`tmux-<其他>\`：按 \`other_uid_directory\` 跳过；其他基名：按 \`unknown_directory\` 跳过；被跳过目录的条目一个都不看。目录不存在时无错误地跳过。
- 候选基名以 \`test-\` 或 \`e2e-\` 开头，或路径中任一组成部分以 \`e2e-\` 或 \`agentmirror-tmux-test-\` 开头，或路径含 \`.team/nodes/<名字>/tmp\`：按 \`isolated_path\` 跳过。
- 其余放行：\`TMUX\` 指向的 socket 记为 \`tmux_env_socket\`，基名 \`default\` 记为 \`default_socket\`，其他任何名字（含 Team agent 的 \`ta-*\` socket）记为 \`user_socket\`。
- 每个判定都在 debug 级别记录 \`path\`、\`classification\` 与 \`action\`（\`allow\` 或 \`skip\`）。

**边界约束**
- 分类从不接触 socket：被跳过的候选绝不会引起 tmux 子进程。
- 显式列表（包括空列表）绝不用默认目录扩大；显式空列表一个都不扫，此时对未知文件夹的工作区查询返回空。
- 默认列表永不为空。
- 每个放行的 socket 以自己的 socket 路径贡献面板；不同 socket 上相同的会话名与面板标识是不同的面板。

**预期输出与拒收条件**
- 一个 \`tmux-<uid>\` 目录中有监听者 \`default\`、\`TMUX\` 指向的 \`focus\`、\`ta-team\`、\`mystery\` 与 \`e2e-isolated\`，另有 \`tmux-<uid+1>/default\`：恰好四次 tmux 调用，default、focus、ta-team、mystery 各一次 \`-S <socket> … list-panes\`；隔离与其他 uid 的 socket 一次都没有；得到四个工作区；跳过与放行的日志行都带三个操作数。
- \`default\`、两个命名 socket 与一个陈旧 socket，面板都在同一文件夹：一个工作区、三个面板、三个互不相同的带 socket 的 ref；杀掉一个命名服务器只少它的面板，重建后面板回来。
- 设置了 \`TMUX_TMPDIR\`：默认列表包含 \`$TMUX_TMPDIR/tmux-<uid>\`，且没有两个条目解析到同一目录。
- 环境变量设为一个隔离目录：服务器恰好使用该列表，唯一的 tmux 目标是该目录中的 socket。选项为 nil 且变量未设置：使用默认列表；显式空选项保持为非 nil 的空列表。

**主见证**：TestDiscoverScanFilterCommandBoundary（PATH 前置的 tmux 间谍记录每条 argv）与 TestDiscoverIncludesEveryCurrentUserSocket；另有 TestDiscoverIncludesTeamSocketWithSamePaneIdentity、TestIssue10ScopedLifecycle、TestDefaultSocketDirsNoDuplicates、TestDefaultSocketDirsHonorsTMUXTMPDIR、TestConnectedIdleEconomyScopedDiscoveryConsumesOnlyExplicitDirs、TestConnectedIdleEconomyProductionDiscoveryDefaultIsUnchanged 与 TestWorkspaceRefreshProductionDefaultActuallyUsesScopedSource，两次账本运行均为绿。

**原生图谱之外的证据**：多数用例驱动 \`DiscoverWithDirs\`；生产默认调用 \`DiscoverIndexed\`（最多四个 socket 并发、按 socket 发布路由），它共用这套分类规则，但只有上面那个单 socket 的真实 tmux 用例和空范围用例驱动它。`,
  },
  scripts: [t0, t1, t2, t3, t4],
} satisfies L2;
