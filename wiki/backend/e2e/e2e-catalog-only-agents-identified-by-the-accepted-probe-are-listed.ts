import status from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { ResolveCapability, NewRunner, SampleModel } from '@repo/server/internal/nodeprobe/nodeprobe.go';
import { filterModelToIdentifiedAgents } from '@repo/server/internal/api/session.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'The daemon starts only with the accepted host probe, and its menus list only the agents that probe identifies',
    zh: '守护进程只在认可的主机探针就绪时启动，菜单只列出该探针识别出的 agent',
  },
  text: {
    en: `Tentative: its only end-to-end driver is skipped by default and has no gated run in the f41ed2682 ledger. Validates ${status}.

**Executor**: a white-box journey that spawns the built daemon binary against a private tmux socket and talks to it over a real WebSocket, on a darwin/arm64 host where the accepted probe binary is installed.

**Driver**: TestCandidateDaemonNodeprobeGSAFE in the daemon command package, SKIPPED-BY-DEFAULT (gate: AGENTMIRROR_GSAFE_DAEMON=1 plus the daemon binary, socket, address, URL, token and real tmux paths, set only by a hosted workflow). It spawns a binary, so it cannot be the scenario script. The unit witnesses of the contracts below (capability pin, strict report, structural join, identity filter) are GREEN.

**What a pass requires**: with a probe binary whose size or checksum differs from the accepted manifest, the daemon exits with code 1 and logs that it refuses startup; with the accepted binary it starts; a listing then holds the agent pane with a known provider, an activity and a health, status equal to activity, while a plain shell pane in the same folder is absent.

**Code this scenario drives that no import can name**: the probe runner's sample (a method) and the scan coordinator that applies the identity filter (a method).

**What this track cannot prove**: classification accuracy for every agent CLI (that belongs to the probe's own project), behaviour on other platforms (the accepted coordinate is darwin/arm64 only), and the mismatch refusal itself, which no test drives at f41ed2682.`,
    zh: `待定：唯一的端到端驱动默认跳过，且 f41ed2682 账本中没有它的门控运行。验证 ${status}。

**执行者**：白盒旅程：在已安装认可探针二进制的 darwin/arm64 主机上，启动构建好的守护进程二进制，面对一个私有 tmux socket，并通过真实 WebSocket 与之通信。

**驱动**：守护进程命令包中的 TestCandidateDaemonNodeprobeGSAFE，默认跳过（门控：AGENTMIRROR_GSAFE_DAEMON=1，外加守护进程二进制、socket、地址、URL、令牌与真实 tmux 路径，只由托管工作流设置）。它会启动二进制，因此不能作为场景脚本。下方各契约（能力钉死、严格报告、结构关联、身份过滤）的单元见证均为绿。

**通过条件**：探针二进制的大小或校验和与认可清单不符时，守护进程以退出码 1 退出并记录拒绝启动；使用认可二进制时正常启动；随后的列表中 agent 面板带已知 provider、activity 与 health，且 status 等于 activity，而同一文件夹中的普通 shell 面板不出现。

**本场景驱动但无法用导入命名的代码**：探针运行器的采样（方法）以及应用身份过滤的扫描协调器（方法）。

**本轨道无法证明的内容**：各类 agent CLI 的识别准确性（属于探针自身的项目）、其他平台上的行为（认可坐标只有 darwin/arm64），以及校验不符时的拒绝本身——f41ed2682 上没有任何测试驱动它。`,
  },
  steps: [
    {
      en: 'Point AGENTMIRROR_NODEPROBE_BIN at a copy of the probe binary with one byte changed and start agentmirrord; expect exit code 1 and the log line "accepted nodeprobe capability unavailable; refusing startup".',
      zh: '把 AGENTMIRROR_NODEPROBE_BIN 指向改动过一个字节的探针二进制副本并启动 agentmirrord；预期退出码为 1，日志含 "accepted nodeprobe capability unavailable; refusing startup"。',
    },
    {
      en: 'Unset the variable so the accepted binary is used and start agentmirrord again; expect the log line "accepted nodeprobe capability verified".',
      zh: '取消该变量以使用认可的二进制，再次启动 agentmirrord；预期日志含 "accepted nodeprobe capability verified"。',
    },
    {
      en: 'In one folder run an agent CLI in one tmux pane and a plain shell in another; connect, authenticate and send list.',
      zh: '在同一文件夹中，一个 tmux 面板运行 agent CLI，另一个运行普通 shell；连接、认证并发送 list。',
    },
    {
      en: 'Expect the folder workspace to hold only the agent session, with a known provider, an activity in working/idle/unknown, a health in normal/abnormal/unknown, and status equal to activity.',
      zh: '预期该文件夹工作区只含 agent 会话，其 provider 已知，activity 属于 working/idle/unknown，health 属于 normal/abnormal/unknown，且 status 等于 activity。',
    },
  ],
  drives: [run, ResolveCapability, NewRunner, SampleModel, filterModelToIdentifiedAgents],
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [21, 23] },
  ],
} satisfies Scenario;
