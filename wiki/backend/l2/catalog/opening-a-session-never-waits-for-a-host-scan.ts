import parent from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import scenario from '@native/backend/e2e/e2e-catalog-a-stuck-or-broken-catalog-never-blocks-the-terminal';
import t0 from '@repo/server/internal/api/scan_reader_boundary_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Subscribing to a session never waits for a host scan, and a well-formed ref of a live socket opens before the first catalog exists',
    zh: '订阅会话从不等待主机扫描；指向存活 socket 的合法 ref 在首份目录出现之前就能打开',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A \`subscribe {ref, cols, rows}\` on an authenticated connection while a host scan started by \`list\` or by \`level2_subscribe\` is held at its discovery or probe-sampling step, or before the first catalog exists.

**State / Branches**
- The ref is in the current catalog: the subscription is served from it.
- The ref is not in the catalog yet (cold): it is accepted only if it is an absolute socket path, the byte 0x1F, then \`%\` followed by decimal digits, and that path is a UNIX socket at that moment; the pane is then opened directly. Any other ref is not resolvable this way.
- Scan work runs off the connection's reader, so later frames on the connection are handled while the scan is held.

**Boundary Rules**
- The subscription neither waits for nor releases the held scan.
- Other operations on a ref (input, scrollback, resize) still need the ref in the catalog; that rule is outside this contract's witnesses.

**Expected Output / Refusal**
- A tmux pane on a private socket prints the marker PERF15_MARK in blue SGR and leaves the cursor at row 7, column 10. After list and a first subscribe, with a list scan or a level-2 scan held at Discover or at Sample, a second subscribe to the same ref returns a full snapshot byte-identical to the first (marker, blue colour, ending in \`ESC[7;10H\`), and the scan is still held.
- With the first host catalog still held at Discover, subscribing to that pane's ref returns a non-empty snapshot, and the scan is still held.

**Primary witness**: TestListScanBlockedKnownSubscribeGetsSnapshot (subtests Discover, Sample), TestLevel2ScanBlockedKnownSubscribeGetsSnapshot (Discover, Sample) and TestColdSubscribeBypassesBlockedInitialCatalog, real tmux pane and real WebSocket, all GREEN in both ledger runs. The refusal of a malformed cold ref has no witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证连接上的 \`subscribe {ref, cols, rows}\`，发生在由 \`list\` 或 \`level2_subscribe\` 发起的主机扫描卡在发现或探针采样步骤时，或首份目录尚不存在时。

**状态与分支**
- ref 在当前目录中：由目录提供订阅。
- ref 尚不在目录中（冷订阅）：只有当它是绝对 socket 路径、字节 0x1F、再接 \`%\` 加十进制数字，且该路径此刻是一个 UNIX socket 时才接受，随后直接打开该面板。其他 ref 不能这样解析。
- 扫描工作不在连接的读取者上运行，因此扫描被卡住时该连接后续的帧照常处理。

**边界约束**
- 订阅既不等待、也不释放被卡住的扫描。
- 对 ref 的其他操作（输入、回滚、调整尺寸）仍要求 ref 在目录中；这条规则不在本契约的见证范围内。

**预期输出与拒收条件**
- 私有 socket 上的 tmux 面板以蓝色 SGR 打印标记 PERF15_MARK，并把光标停在第 7 行第 10 列。列表并首次订阅之后，在列表扫描或二级扫描卡在 Discover 或 Sample 时，再次订阅同一 ref 得到与第一次逐字节相同的完整快照（标记、蓝色、以 \`ESC[7;10H\` 结尾），且扫描仍被卡住。
- 首份主机目录仍卡在 Discover 时，订阅该面板的 ref 得到非空快照，且扫描仍被卡住。

**主见证**：TestListScanBlockedKnownSubscribeGetsSnapshot（子用例 Discover、Sample）、TestLevel2ScanBlockedKnownSubscribeGetsSnapshot（Discover、Sample）与 TestColdSubscribeBypassesBlockedInitialCatalog，真实 tmux 面板与真实 WebSocket，两次账本运行均为绿。畸形冷 ref 的拒收没有见证。`,
  },
  scripts: [t0],
} satisfies L2;
