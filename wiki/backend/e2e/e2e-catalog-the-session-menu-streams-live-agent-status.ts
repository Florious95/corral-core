import status from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import { NewServer } from '@repo/server/internal/api/server.go';
import { sessionFromPane } from '@repo/server/internal/api/listing.go';
import { level2SnapKey } from '@repo/server/internal/api/level2.go';
import { DiscoverSockets } from '@repo/server/internal/discovery/scoped.go';
import { SampleModel } from '@repo/server/internal/nodeprobe/nodeprobe.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'Opening a workspace streams its sessions with live agent status, a frame on each change and a heartbeat while nothing changes',
    zh: '打开一个工作区后实时推送其会话与 agent 状态：每次变化一帧，无变化时推心跳',
  },
  text: {
    en: `Tentative: no driver at f41ed2682 runs the production workspace refresh against real tmux and the accepted probe; the journeys that run use scripted discovery and fake probes. Validates ${status}.

**Executor**: white-box journeys inside the server module (a real WebSocket server in-process, scripted discovery sources, fake probes); no phone, no real agent CLI, no real tmux.

**Driver**: the level2_test cases (TestL2StructuralFields, TestL2PushOnChangeOnly, TestL2Heartbeat, TestL2NoPollWithoutSubscriber and others) and the workspace_refresh_test cases (TestWorkspaceRefreshIndependentOfBlockedHostScan, TestWorkspaceRefreshSwitchRejectsOldPageAndPreservesNullEmpty and others), all GREEN in both ledger runs. The level2_test journeys run the non-production schedule (the host scan produces the menu); only workspace_refresh_test runs the production schedule, and none of them asserts zero scans after the last unsubscribe on that schedule.

**What a pass requires**: level2_subscribe for a listed cwd yields a level2_frame for that workspace carrying every identified session with ref, name, window_name, window_index, verbatim title, provider, activity, health and status equal to activity; a status or name change yields one new frame; an unchanged workspace yields a level2_heartbeat no sooner than the heartbeat interval (8 s by default); after level2_unsubscribe no further frames and no further tmux or probe calls happen.

**Code this scenario drives that no import can name**: the level-2 subscribe and unsubscribe handlers, the level-2 output decision, the workspace refresh coordinator and the indexed discoverer's workspace query (all methods).

**What this track cannot prove**: status accuracy for real agent CLIs, the 2 s refresh cadence on a real host, and how the phone renders the menu.`,
    zh: `待定：f41ed2682 上没有任何驱动让生产的工作区刷新面对真实 tmux 与认可的探针；现有旅程使用脚本化发现源与假探针。验证 ${status}。

**执行者**：服务端模块内的白盒旅程（进程内真实 WebSocket 服务器、脚本化发现源、假探针）；没有手机、没有真实 agent CLI、没有真实 tmux。

**驱动**：level2_test 的用例（TestL2StructuralFields、TestL2PushOnChangeOnly、TestL2Heartbeat、TestL2NoPollWithoutSubscriber 等）与 workspace_refresh_test 的用例（TestWorkspaceRefreshIndependentOfBlockedHostScan、TestWorkspaceRefreshSwitchRejectsOldPageAndPreservesNullEmpty 等），两次账本运行均为绿。level2_test 的旅程走非生产调度（由主机扫描顺带产出菜单）；只有 workspace_refresh_test 走生产调度，且其中没有任何用例断言最后一次退订后该调度零扫描。

**通过条件**：对一个列表中的 cwd 发送 level2_subscribe 后，收到该工作区的 level2_frame，其中每个已识别会话都带 ref、name、window_name、window_index、原样 title、provider、activity、health，且 status 等于 activity；状态或名称变化时收到一帧新帧；工作区不变时不早于心跳间隔（默认 8 秒）收到 level2_heartbeat；发送 level2_unsubscribe 后不再有任何帧，也不再有任何 tmux 或探针调用。

**本场景驱动但无法用导入命名的代码**：二级订阅与退订处理、二级输出判定、工作区刷新协调器、索引式发现器的工作区查询（均为方法）。

**本轨道无法证明的内容**：真实 agent CLI 的状态准确性、真实主机上 2 秒的刷新节奏，以及手机如何渲染菜单。`,
  },
  steps: [
    {
      en: 'With the daemon running and two agents in one folder, connect, authenticate and send list; pick that folder cwd from the listing.',
      zh: '守护进程运行且同一文件夹中有两个 agent 时，连接、认证并发送 list；从列表中取该文件夹的 cwd。',
    },
    {
      en: 'Send level2_subscribe with that cwd; expect a level2_frame for it with both sessions, each status equal to its activity and each title exactly as tmux shows it.',
      zh: '以该 cwd 发送 level2_subscribe；预期收到该工作区的 level2_frame，包含两个会话，每个 status 等于其 activity，title 与 tmux 显示的完全一致。',
    },
    {
      en: 'Make one agent start working; expect one new level2_frame in which that session has activity working.',
      zh: '让其中一个 agent 开始工作；预期收到一帧新的 level2_frame，其中该会话的 activity 为 working。',
    },
    {
      en: 'Change nothing for ten seconds; expect a level2_heartbeat for the workspace and no repeated level2_frame.',
      zh: '十秒内不做任何改变；预期收到该工作区的 level2_heartbeat，且没有重复的 level2_frame。',
    },
    {
      en: 'Send level2_unsubscribe; expect no further level2 frames and no further tmux list-panes or probe processes on the host.',
      zh: '发送 level2_unsubscribe；预期不再收到二级帧，主机上也不再出现 tmux list-panes 或探针进程。',
    },
  ],
  drives: [NewServer, sessionFromPane, level2SnapKey, DiscoverSockets, SampleModel],
} satisfies Scenario;
