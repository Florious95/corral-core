import parent from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import scenario from '@native/backend/e2e/e2e-discovery-a-phone-lists-every-agent-grouped-by-project';
import t0 from '@repo/server/internal/discovery/scan_test.go';
import t1 from '@repo/server/internal/discovery/cancel_parent_context_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-dead-or-stale-socket-is-skipped-without-forking-tmux.md',
  title: {
    en: 'A dead or stale socket is skipped without forking tmux and never fails the scan, while a canceled scan returns its cancellation',
    zh: '死亡或陈旧的 socket 被跳过且不派生 tmux，也绝不让扫描失败；被取消的扫描返回取消错误',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Every allowed socket candidate of a host scan, and the caller's context.

**State / Branches**
- Not a socket (for example a regular file): skipped silently, nothing is dialed.
- A socket found dead earlier with the same device, inode and modification time, less than 30 s ago: skipped without dialing.
- Otherwise it is dialed as a unix socket with an 80 ms timeout. Dial refused or timed out: remembered as dead for 30 s and skipped.
- Dial accepted: one tmux query. Query fails (the server died meanwhile, or exceeded its 5 s limit) while the caller is live: remembered as dead and skipped. Query succeeds: any dead memory for that path is cleared and its panes are kept.
- Caller's context canceled before the scan, between sockets or during a query: the scan returns the cancellation error and no model, and the socket being queried is not remembered as dead.

**Boundary Rules**
- Only a socket that accepted the dial ever gets a tmux child process.
- A replaced socket file (new inode) is dialed again at once, whatever the 30 s memory says.
- After 30 s a still-dead socket is dialed again, and still gets no tmux child.
- One unreachable socket never fails the scan and never changes the panes of other sockets. A missing directory, or a directory without sockets, yields an empty model and no error.

**Expected Output / Refusal**
- One live server plus 20 dead sockets in one directory: exactly one tmux query in the first scan and exactly one in the immediately following scan; the model holds the live pane.
- A dead \`default\` socket yields an empty model; once a live server replaces it at the same path, the next scan finds its pane (session revived) without waiting.
- With the memory shortened to 40 ms, a dead socket gets no tmux query either before or after the memory expires.
- A context canceled before the scan returns an error. A parent cancellation fired while the first live socket is being queried returns the cancellation error and no model; an immediate fresh scan still returns that socket's pane with its socket path and a non-empty pane id.
- A stray regular file beside a live server leaves exactly one workspace with one pane (session live).

**Primary witness**: TestDiscoverDoesNotForkTmuxForStaleSockets, TestDiscoverRevivesReplacedSocket, TestDiscoverReprobesAfterTTLWithoutFork and TestDiscoverParentContextCancelDoesNotPoisonLiveSocket (real isolated tmux servers), plus TestDiscoverToleratesRegularFile, TestDiscoverEmptyModel, TestDiscoverMissingSocketDir and TestDiscoverHonorsCancellation, all GREEN in both ledger runs. TestDiscoverToleratesDeadSocket is GREEN but never reaches the dead-socket path: its stale socket is named \`test-…\` and is skipped by classification first.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次主机扫描中每个放行的 socket 候选，以及调用方的上下文。

**状态与分支**
- 不是 socket（例如普通文件）：静默跳过，不拨号。
- 不到 30 秒前已判定为死、且设备号、inode 与修改时间都相同的 socket：不拨号直接跳过。
- 否则以 80 毫秒超时按 unix socket 拨号。拨号被拒或超时：记为死 30 秒并跳过。
- 拨号成功：执行一次 tmux 查询。调用方仍存活而查询失败（期间服务器退出，或超过其 5 秒上限）：记为死并跳过。查询成功：清除该路径的死亡记忆并保留其面板。
- 调用方上下文在扫描前、两个 socket 之间或查询过程中被取消：扫描返回取消错误、不返回模型，正在查询的 socket 不被记为死。

**边界约束**
- 只有接受拨号的 socket 才会得到 tmux 子进程。
- socket 文件被替换（新 inode）时立即重新拨号，不受 30 秒记忆影响。
- 30 秒后仍然死亡的 socket 会被重新拨号，但仍不会得到 tmux 子进程。
- 一个不可达的 socket 绝不让扫描失败，也不改变其他 socket 的面板。目录不存在、或目录里没有 socket，得到空模型且无错误。

**预期输出与拒收条件**
- 同一目录中一个存活服务器加 20 个死 socket：第一次扫描恰好一次 tmux 查询，紧接着的第二次扫描也恰好一次；模型中有存活面板。
- 死的 \`default\` socket 得到空模型；一旦同一路径被存活服务器替换，下一次扫描无需等待即找到其面板（会话 revived）。
- 把记忆缩短到 40 毫秒时，死 socket 在记忆过期前后都不会得到 tmux 查询。
- 扫描前已取消的上下文返回错误。在查询第一个存活 socket 时触发父上下文取消：返回取消错误且无模型；紧接着的新扫描仍返回该 socket 的面板，带其 socket 路径与非空面板标识。
- 存活服务器旁的普通文件：仍然恰好一个工作区、一个面板（会话 live）。

**主见证**：TestDiscoverDoesNotForkTmuxForStaleSockets、TestDiscoverRevivesReplacedSocket、TestDiscoverReprobesAfterTTLWithoutFork 与 TestDiscoverParentContextCancelDoesNotPoisonLiveSocket（真实隔离 tmux 服务器），以及 TestDiscoverToleratesRegularFile、TestDiscoverEmptyModel、TestDiscoverMissingSocketDir 与 TestDiscoverHonorsCancellation，两次账本运行均为绿。TestDiscoverToleratesDeadSocket 为绿，但从未到达死 socket 路径：它的陈旧 socket 名为 \`test-…\`，先被分类跳过。`,
  },
  scripts: [t0, t1],
} satisfies L2;
