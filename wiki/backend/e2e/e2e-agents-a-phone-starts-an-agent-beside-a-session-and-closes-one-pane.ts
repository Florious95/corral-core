import agents from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import { NewServer } from '@repo/server/internal/api/server.go';
import { availableAgentLaunchers, validateAgentName, agentCommand } from '@repo/server/internal/api/create_agent.go';
import { parseSessionRef } from '@repo/server/internal/api/session.go';
import { CreateWindow } from '@repo/server/internal/bridge/create_window.go';
import { KillPane } from '@repo/server/internal/bridge/kill_pane.go';
import { shellQuote } from '@repo/server/internal/bridge/tmux.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A paired client starts a named agent window beside an existing session and closes exactly one pane',
    zh: '已配对的客户端在已有会话旁启动一个带名字的 agent 窗口，并精确关闭一个面板',
  },
  text: {
    en: `Validates ${agents}.

**Executor**: white-box journeys in the api package against isolated tmux servers on scratch sockets, the real API handler on a local HTTP test server and a real WebSocket client. No phone, no daemon binary and no black-box script.

**Drivers that run**: TestCreateAgentUsesAnchorSessionAndLocksTmuxName (create_agent_e2e_test.go) and TestCloseSessionKillsOnlyTargetPane with TestCloseSessionRejectsMalformedRefWithoutTmuxTargetWidening (close_session_test.go). All three are GREEN in both ledger runs. The create journey replaces the launcher set with a fixture launcher whose command is /bin/sh, so no real agent CLI is started.

**Code this scenario drives that no import can name**: the create-agent and close-session frame handlers and the server's launcher lookup are methods.

**What a pass requires**: \`create_agent_result\` with \`ok:true\`, \`naming\` "tmux" and the requested name; the new pane's window name and pane title both equal the requested name, and the window options \`automatic-rename\` and \`allow-rename\` are both off; \`close_session_result\` with \`ok:true\` for the right \`req_id\`, after which only the sibling pane remains, in the same surviving window; a malformed ref gets \`ok:false\` with reason \`session_not_found\` and no pane is touched.

**What this track cannot prove**: that the four shipped launchers (pi, codex, agent, grok) start on a real host, which depends on the host's PATH; the \`launch_failed\` path; how the phone presents launchers or results.`,
    zh: `验证 ${agents}。

**执行者**：api 包内的白盒旅程，使用临时 socket 上的隔离 tmux 服务器、本地 HTTP 测试服务器上的真实 API 处理器和真实 WebSocket 客户端。不涉及手机、守护进程二进制，也没有黑盒脚本。

**实际运行的驱动**：TestCreateAgentUsesAnchorSessionAndLocksTmuxName（create_agent_e2e_test.go），以及 TestCloseSessionKillsOnlyTargetPane 与 TestCloseSessionRejectsMalformedRefWithoutTmuxTargetWidening（close_session_test.go），三者在两次账本运行中均为绿。创建旅程把启动器集合替换成命令为 /bin/sh 的夹具启动器，因此不会启动真实的 agent CLI。

**本场景驱动、但无法用导入表达的代码**：创建 agent 与关闭会话的帧处理器，以及服务器的启动器查找，都是方法。

**通过条件**：收到 \`ok:true\`、\`naming\` 为 "tmux"、名字等于请求名字的 \`create_agent_result\`；新面板的窗口名与面板标题都等于请求的名字，窗口选项 \`automatic-rename\` 与 \`allow-rename\` 都已关闭；对应 \`req_id\` 收到 \`ok:true\` 的 \`close_session_result\`，之后只剩兄弟面板，并且所在窗口仍然存在；格式不合法的引用收到 \`ok:false\`、reason 为 \`session_not_found\`，没有任何面板受影响。

**本轨道无法证明的内容**：出厂的四个启动器（pi、codex、agent、grok）能否在真实主机上启动，这取决于主机的 PATH；\`launch_failed\` 路径；手机如何展示启动器或结果。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with session 0 in a scratch working directory running sh, and start the API server with a catalog holding that one pane.',
      zh: '启动隔离的 tmux 服务器，会话 0 位于一个临时工作目录并运行 sh；启动 API 服务器，其目录只包含这一个面板。',
    },
    {
      en: 'Authenticate, then send create_agent with req_id 9, the pane\'s working directory as workspace, the pane ref as anchor_ref, the fixture provider, the name "child window" and bypass false.',
      zh: '完成认证后发送 create_agent：req_id 为 9，workspace 为该面板的工作目录，anchor_ref 为该面板的引用，provider 为夹具启动器，name 为 "child window"，bypass 为 false。',
    },
    {
      en: 'Expect create_agent_result with ok true, naming tmux and name "child window"; query the new pane with tmux display-message and expect "child window|child window|0|0" for window_name, pane_title, automatic-rename and allow-rename.',
      zh: '预期收到 ok 为 true、naming 为 tmux、name 为 "child window" 的 create_agent_result；用 tmux display-message 查询新面板，预期 window_name、pane_title、automatic-rename、allow-rename 依次为 "child window|child window|0|0"。',
    },
    {
      en: 'In another isolated server, split a cat pane\'s window horizontally so the window holds two panes, then send close_session with req_id 17 and the original pane\'s ref.',
      zh: '在另一个隔离服务器中，把一个运行 cat 的面板所在窗口水平拆分成两个面板，然后发送 req_id 为 17、引用为原面板的 close_session。',
    },
    {
      en: 'Expect close_session_result with ok true, req_id 17 and no reason; list-panes then shows only the sibling pane and list-windows shows one window.',
      zh: '预期收到 ok 为 true、req_id 为 17、没有 reason 的 close_session_result；随后 list-panes 只列出兄弟面板，list-windows 只有一个窗口。',
    },
    {
      en: 'Send close_session with req_id 18 and the ref "not-a-socket:0"; expect ok false with reason session_not_found, and the pane count is unchanged.',
      zh: '发送 req_id 为 18、引用为 "not-a-socket:0" 的 close_session；预期收到 ok 为 false、reason 为 session_not_found 的结果，面板数量不变。',
    },
  ],
  drives: [NewServer, availableAgentLaunchers, validateAgentName, agentCommand, parseSessionRef, CreateWindow, KillPane, shellQuote],
} satisfies Scenario;
