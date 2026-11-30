import live from '@native/backend/l1/catalog/the-phone-receives-a-live-workspace-list';
import { NewServer } from '@repo/server/internal/api/server.go';
import { buildSnapshot } from '@repo/server/internal/api/listing.go';
import { DiscoverIndexed } from '@repo/server/internal/discovery/indexed.go';
import { SampleModel } from '@repo/server/internal/nodeprobe/nodeprobe.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A phone that already holds the workspace list is told, by list_delta, when an agent appears, changes or exits',
    zh: '已持有工作区列表的手机在 agent 出现、变化或退出时收到 list_delta 通知',
  },
  text: {
    en: `Tentative: no driver at f41ed2682 runs a real tmux fleet through the daemon to a connected client; the journeys that run substitute a scripted discovery source. Validates ${live}.

**Executor**: white-box journeys inside the server module (a real WebSocket server in-process, a scripted or mutable discovery source, a fake probe); no phone, no real agent CLI, no real tmux.

**Driver**: TestDiscoveryRecoveryResumesDelta, TestDiscoveryRecoveryReachesConnectedClientFromStartFailure, TestWorkingToIdlePublishesChangedWorkspaceCount and TestListReplyDeltaWatermarkContinuity, all GREEN in both ledger runs. They are white-box journeys (they import internals to gate or swap the discovery source), so they are named here and cannot be the scenario script. The black-box harness has no list_delta case and does not build at f41ed2682.

**What a pass requires**: after one listing, the same connection receives a list_delta whose seq is the listing's seq plus one when the fleet changes; added_sessions, removed_refs and changed_sessions carry full session values; changed_workspaces carries the new session_count and working_count, including a zeroed record for a workspace that vanished; an unchanged fleet and failing scans produce no frame.

**Code this scenario drives that no import can name**: the scan coordinator's admission, publication and per-connection watermark (methods), the snapshot diff (a method), the indexed discoverer and the inventory sampler (methods).

**What this track cannot prove**: discovery of real panes, real agent status changes reported by the accepted probe, timing on a real host (the default background scan interval is 2 s), and how the phone applies a delta.`,
    zh: `待定：f41ed2682 上没有任何驱动让真实 tmux 舰队经由守护进程到达已连接的客户端；现有旅程都以脚本化的发现源替代。验证 ${live}。

**执行者**：服务端模块内的白盒旅程（进程内真实 WebSocket 服务器、脚本化或可变的发现源、假探针）；没有手机、没有真实 agent CLI、没有真实 tmux。

**驱动**：TestDiscoveryRecoveryResumesDelta、TestDiscoveryRecoveryReachesConnectedClientFromStartFailure、TestWorkingToIdlePublishesChangedWorkspaceCount 与 TestListReplyDeltaWatermarkContinuity，两次账本运行均为绿。它们是白盒旅程（为卡住或替换发现源而导入内部实现），因此只在此点名，不能作为场景脚本。黑盒夹具没有 list_delta 用例，且在 f41ed2682 上无法编译。

**通过条件**：取得一次列表之后，舰队变化时同一连接收到 seq 等于该列表 seq 加一的 list_delta；added_sessions、removed_refs 与 changed_sessions 携带完整的会话值；changed_workspaces 携带新的 session_count 与 working_count，消失的工作区下发一条归零记录；舰队不变或扫描失败时不产生任何帧。

**本场景驱动但无法用导入命名的代码**：扫描协调器的准入、发布与按连接水位（方法）、快照差异计算（方法）、索引式发现器与库存采样器（方法）。

**本轨道无法证明的内容**：真实面板的发现、经认可探针报告的真实 agent 状态变化、真实主机上的时序（默认后台扫描间隔 2 秒），以及手机如何应用增量。`,
  },
  steps: [
    {
      en: 'Start the daemon and an agent in folder A; connect a WebSocket client, authenticate and send list with req_id 1; record the listing seq.',
      zh: '启动守护进程，并在文件夹 A 中运行一个 agent；连接 WebSocket 客户端、认证并发送 req_id 为 1 的 list；记下列表的 seq。',
    },
    {
      en: 'Start a second agent in a new folder B; within a few seconds expect a list_delta with seq one higher, the new session in added_sessions and a changed_workspaces record for B with session_count 1.',
      zh: '在新文件夹 B 中启动第二个 agent；数秒内预期收到 seq 加一的 list_delta，其 added_sessions 含新会话，changed_workspaces 含 B 的记录且 session_count 为 1。',
    },
    {
      en: 'Let the agent in A finish working; expect a list_delta whose changed_sessions entry has activity idle and whose changed_workspaces record for A has working_count reduced.',
      zh: '让 A 中的 agent 结束工作；预期收到 list_delta，其 changed_sessions 条目的 activity 为 idle，changed_workspaces 中 A 的 working_count 减少。',
    },
    {
      en: 'Exit the agent in B; expect a list_delta with its ref in removed_refs and a changed_workspaces record for B with session_count 0 and working_count 0.',
      zh: '退出 B 中的 agent；预期收到 list_delta，其 removed_refs 含该 ref，changed_workspaces 中 B 的 session_count 与 working_count 均为 0。',
    },
    {
      en: 'Leave the fleet unchanged for ten seconds; expect no list_delta.',
      zh: '保持舰队十秒不变；预期不收到任何 list_delta。',
    },
  ],
  drives: [NewServer, buildSnapshot, DiscoverIndexed, SampleModel],
} satisfies Scenario;
