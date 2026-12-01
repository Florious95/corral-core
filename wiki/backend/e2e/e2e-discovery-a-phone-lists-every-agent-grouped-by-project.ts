import discovered from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import grouped from '@native/backend/l1/discovery/sessions-are-grouped-by-working-directory-and-named-from-tmux';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { Discover } from '@repo/server/internal/discovery/scan.go';
import { buildModel } from '@repo/server/internal/discovery/model.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A paired phone lists the agents the host identifies, private tmux sockets included, grouped by project',
    zh: '已配对的手机列出主机识别出的 agent（含私有 tmux socket），并按工程分组',
  },
  text: {
    en: `Tentative: its only black-box driver does not build at f41ed2682. Validates ${discovered} and ${grouped}.

**Executor**: the black-box harness (a real daemon binary built from the pinned commit, isolated tmux servers, a WebSocket client); no phone and no real agent CLI are needed.

**Driver**: the scenario script, subtests auth_reject_bad_token and list_two_level of TestLayer1. At f41ed2682 the harness module fails to compile because it still reads per-session state and workspace aggregate state that the wire protocol no longer has, so every case of it is red (witness ledger, E2E plane). A compile fix alone would not make it pass: its fixture panes run an interactive shell, which the daemon's agent identity filter leaves out of the listing, and its daemon is isolated only by the tmux temporary directory, so it would also scan the host's own default socket folder. History is not proof: no pass of this driver exists in this lineage.

**What a pass requires**: a wrong token is refused; with the right token the listing holds exactly one workspace per distinct working directory that contains an identified agent pane, each with its session count, and agent panes from a private socket appear beside those of the default server.

**What this track cannot prove**: how the phone renders the list, behaviour on a real host with dozens of team sockets, and the unknown-directory exclusion (the harness creates no such pane; the unit witnesses of the contracts below cover it).`,
    zh: `待定：唯一的黑盒驱动在 f41ed2682 上无法编译。验证 ${discovered} 与 ${grouped}。

**执行者**：黑盒测试夹具（由固定提交构建的真实守护进程二进制、隔离的 tmux 服务器、WebSocket 客户端）；不需要手机，也不需要真实的 agent CLI。

**驱动**：场景脚本中 TestLayer1 的子用例 auth_reject_bad_token 与 list_two_level。在 f41ed2682 上该夹具模块编译失败，因为它仍在读取线协议已经没有的会话状态与工作区聚合状态，所以它的每个用例都是红的（见证账本 E2E 平面）。仅修复编译也无法通过：它的夹具面板运行交互式 shell，会被守护进程的 agent 身份过滤排除在列表之外；而且它的守护进程只靠 tmux 临时目录隔离，因此还会扫描主机自己的默认 socket 目录。历史不是证明：本谱系中没有该驱动通过的记录。

**通过条件**：错误令牌被拒绝；使用正确令牌时，列表中每个含有已识别 agent 面板的不同工作目录恰好对应一个工作区，并带有会话数；来自私有 socket 的 agent 面板与默认服务器的面板并列出现。

**本轨道无法证明的内容**：手机如何渲染列表、在拥有数十个团队 socket 的真实主机上的表现，以及未知目录面板的排除（夹具不会创建这样的面板，由下方契约的单元见证覆盖）。`,
  },
  steps: [
    {
      en: 'Start two isolated tmux servers under a scratch socket directory, one of them on a private socket, with agent CLI panes whose working directories are two different scratch folders.',
      zh: '在临时 socket 目录下启动两个隔离的 tmux 服务器，其中一个使用私有 socket，各 agent CLI 面板的工作目录分属两个不同的临时文件夹。',
    },
    {
      en: 'Start agentmirrord built from the pinned commit with an explicit token and that socket directory, and wait until its listen port accepts connections.',
      zh: '用显式令牌和该 socket 目录启动由固定提交构建的 agentmirrord，等待其监听端口可以接受连接。',
    },
    {
      en: 'Connect a WebSocket client and authenticate with a wrong token; expect the authentication to be refused.',
      zh: '连接 WebSocket 客户端并用错误令牌认证；预期认证被拒绝。',
    },
    {
      en: 'Connect again with the right token and send a list request; expect a listing with one workspace per working directory, each carrying its session count, panes of the private socket included.',
      zh: '用正确令牌重新连接并发送列表请求；预期列表中每个工作目录一个工作区，各自带会话数，包含私有 socket 上的面板。',
    },
  ],
  script: play0,
  drives: [run, Discover, buildModel],
  sources: [
    { file: 'wiki/sources/2026-08-09-two-level-grouping.md', lines: [16, 17] },
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [23, 24] },
  ],
} satisfies Scenario;
