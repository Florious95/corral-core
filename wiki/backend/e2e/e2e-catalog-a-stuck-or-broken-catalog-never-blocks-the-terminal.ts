import live from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import { NewServer } from '@repo/server/internal/api/server.go';
import { directPaneFromRef } from '@repo/server/internal/api/session.go';
import { newScanCoordinator } from '@repo/server/internal/api/scan_coordinator.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A stuck, failing or unencodable workspace scan never blocks opening or typing into a session, and a waiting list request is bounded',
    zh: '工作区扫描卡住、失败或无法编码时，绝不阻塞打开会话与输入，等待中的列表请求有上限',
  },
  text: {
    en: `Validates ${live}.

**Executor**: white-box journeys inside the server module: a real tmux pane on a private socket, a real WebSocket server in-process, and a discovery source that can be held at its discovery or sampling step or made to fail. No phone and no real agent CLI.

**Driver**: TestListScanBlockedKnownSubscribeGetsSnapshot, TestLevel2ScanBlockedKnownSubscribeGetsSnapshot, TestColdSubscribeBypassesBlockedInitialCatalog, TestCatalogMarshalFailurePreservesTerminalStream (real tmux pane), TestDiscoveryFailureRetainsLastGoodSnapshot and TestScanWaiterDeadlineCancelAndOverload, all GREEN in both ledger runs. They hold or fail the catalog through internals, so they are named here and cannot be the scenario script. The injected fault is the point of the scenario; the terminal path they exercise is the production path.

**What a pass requires**: while a list or level-2 scan is held, subscribe to a known ref returns the same full snapshot (text, colour and cursor) as before the hold, and a ref never listed yet but naming a live socket and pane is opened directly; an unencodable catalog frame is dropped while input on the same connection keeps being acknowledged; after scan failures a list still answers with the last good workspaces; a list request that cannot be answered within 35 s ends the connection.

**Code this scenario drives that no import can name**: the subscribe handler and its ref resolution, the catalog send path, and the scan coordinator's admission and expiry (methods).

**What this track cannot prove**: a real hung tmux server (each tmux query has its own 5 s limit), and how the phone recovers after the connection ends.`,
    zh: `验证 ${live}。

**执行者**：服务端模块内的白盒旅程：私有 socket 上的真实 tmux 面板、进程内真实 WebSocket 服务器，以及一个可以卡在发现或采样步骤、也可以被设为失败的发现源。没有手机，也没有真实 agent CLI。

**驱动**：TestListScanBlockedKnownSubscribeGetsSnapshot、TestLevel2ScanBlockedKnownSubscribeGetsSnapshot、TestColdSubscribeBypassesBlockedInitialCatalog、TestCatalogMarshalFailurePreservesTerminalStream（真实 tmux 面板）、TestDiscoveryFailureRetainsLastGoodSnapshot 与 TestScanWaiterDeadlineCancelAndOverload，两次账本运行均为绿。它们通过内部实现卡住或弄坏目录，因此只在此点名，不能作为场景脚本。注入的故障正是本场景要验证的条件；它们走过的终端路径就是生产路径。

**通过条件**：列表或二级扫描被卡住时，订阅一个已知 ref 得到与卡住前完全相同的完整快照（文字、颜色与光标），而一个尚未出现在列表中、但指向存活 socket 与面板的 ref 被直接打开；无法编码的目录帧被丢弃，同一连接上的输入继续得到确认；扫描失败之后列表请求仍以上一份好的工作区答复；35 秒内无法答复的列表请求会结束该连接。

**本场景驱动但无法用导入命名的代码**：订阅处理及其 ref 解析、目录发送路径、扫描协调器的准入与过期处理（方法）。

**本轨道无法证明的内容**：真实挂住的 tmux 服务器（每条 tmux 查询各有 5 秒上限），以及连接结束后手机如何恢复。`,
  },
  steps: [
    {
      en: 'Start a tmux pane that prints a coloured marker on a private socket; connect, authenticate, list, subscribe to its ref and keep the snapshot as the baseline.',
      zh: '在私有 socket 上启动一个打印彩色标记的 tmux 面板；连接、认证、列表、订阅其 ref，并把快照保存为基线。',
    },
    {
      en: 'Hold the next host scan at its discovery step and send list; while it is held, subscribe to the same ref again and expect a snapshot byte-identical to the baseline.',
      zh: '把下一次主机扫描卡在发现步骤并发送 list；在卡住期间再次订阅同一 ref，预期快照与基线逐字节相同。',
    },
    {
      en: 'On a fresh daemon whose first scan is still held, subscribe directly to "<socket path>\\x1f<pane id>" of that pane and expect a non-empty snapshot.',
      zh: '在首次扫描仍被卡住的新守护进程上，直接订阅该面板的 "<socket 路径>\\x1f<面板标识>"，预期得到非空快照。',
    },
    {
      en: 'Make every scan fail and send list; expect a listing with the last good workspaces, not an error frame and not an empty list.',
      zh: '令每次扫描都失败并发送 list；预期收到包含上一份好工作区的列表，而不是错误帧或空列表。',
    },
    {
      en: 'Hold a scan for longer than 35 s with a list request waiting; expect the connection to end.',
      zh: '在有列表请求等待时把扫描卡住超过 35 秒；预期该连接结束。',
    },
  ],
  drives: [NewServer, directPaneFromRef, newScanCoordinator],
} satisfies Scenario;
