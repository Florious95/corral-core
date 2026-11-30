import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-agents-a-phone-starts-an-agent-beside-a-session-and-closes-one-pane';
import t0 from '@repo/server/internal/api/agent_launcher_test.go';
import t1 from '@repo/server/internal/api/create_agent_test.go';
import t2 from '@repo/server/internal/api/create_agent_red_test.go';
import t3 from '@repo/server/internal/protocol/create_agent_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-host-offers-four-agent-launchers-with-fixed-commands.md',
  title: {
    en: 'An accepted auth_ack lists four agent launchers (pi, codex, cursor, grok) whose commands and bypass flags are fixed in the daemon',
    zh: '接受的 auth_ack 列出四个 agent 启动器（pi、codex、cursor、grok），其命令与跳过审批参数在守护进程中写死',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. This contract covers the launcher set and the command each launcher runs; request validation, the anchor and the result belong to the create-agent contract.

**Trigger / Input**
- A successful \`auth\`; the daemon answers with \`auth_ack.agent_launchers\`.
- A later \`create_agent\` naming one of those providers, with \`bypass\` true or false.

**State / Branches**
- The launcher set, listed in this order in \`auth_ack\` (no test asserts the order), each as \`{provider, display_name, supports_bypass, naming}\`:
  - \`pi\`, "Pi Coding Agent", bypass not supported, naming \`tmux\`, command \`pi\`;
  - \`codex\`, "Codex CLI", bypass supported, naming \`tmux\`, command \`codex\`, bypass argument \`--dangerously-bypass-approvals-and-sandbox\`;
  - \`cursor\`, "Cursor Agent", bypass supported, naming \`tmux\`, command \`agent\`, bypass argument \`--force\`;
  - \`grok\`, "Grok", bypass supported, naming \`tmux\`, command \`grok\`, bypass argument \`--always-approve\`.
- The command started in the new window is the bare command, followed by the bypass argument only when \`bypass\` is true and the launcher has one. No naming argument is added for \`tmux\` naming; the window name carries the agent's name instead.
- Adding the \`notifications_v1\` capability does not change or remove the launcher list.

**Boundary Rules**
- Commands stay bare names, resolved by tmux through the host's PATH when the window starts; the daemon does not check at startup that they exist.
- A client cannot name an executable: only a \`provider\` from this list is accepted, anything else gets \`provider_unavailable\`.
- Wire validation of each launcher: \`provider\` and \`display_name\` non-empty, \`naming\` either \`cli\` or \`tmux\`, no provider listed twice; an \`auth_ack\` that breaks any of these cannot be encoded.

**Expected Output / Refusal**
- \`auth_ack\` with \`ok:true\` contains the key \`agent_launchers\` with exactly four entries, also when the client asked for \`notifications_v1\`.
- Bypass true: pi starts \`pi\`; codex starts \`codex --dangerously-bypass-approvals-and-sandbox\`; cursor starts \`agent --force\`; grok starts \`grok --always-approve\`. Bypass false: each starts its bare command.
- A codex launcher with \`tmux\` naming never receives a name flag: name "named-window" with bypass gives exactly \`codex --dangerously-bypass-approvals-and-sandbox\`.

**Primary witness**: TestAgentLaunchersKeepBareCommandsAndCapabilities (agent_launcher_test.go) for the shipped set, TestAuthAckAdvertisesAgentLaunchers and TestAuthAckKeepsAgentLaunchersWithNotificationsCapability (create_agent_red_test.go) for the wire, TestPiAgentLauncherUsesTmuxNamingWithoutGuessedFlags and TestAgentLauncherTmuxFallbackOmitsCliNameFlag (create_agent_test.go) for command assembly, and TestAuthAckAgentLaunchersWire (protocol create_agent_test.go). All are GREEN in both ledger runs. No test feeds an invalid launcher to the \`auth_ack\` validation; those three rules come from the code.`,
    zh: `细化 ${parent}，回答 ${scenario}。本契约覆盖启动器集合以及各启动器运行的命令；请求校验、锚点与结果属于创建 agent 契约。

**触发与输入**
- 一次成功的 \`auth\`；守护进程在 \`auth_ack.agent_launchers\` 中作答。
- 之后的 \`create_agent\` 指定其中一个 provider，\`bypass\` 为 true 或 false。

**状态与分支**
- 启动器集合在 \`auth_ack\` 中按以下顺序列出（没有测试断言顺序），每项是 \`{provider, display_name, supports_bypass, naming}\`：
  - \`pi\`，"Pi Coding Agent"，不支持跳过审批，命名方式 \`tmux\`，命令 \`pi\`；
  - \`codex\`，"Codex CLI"，支持跳过审批，命名方式 \`tmux\`，命令 \`codex\`，跳过参数 \`--dangerously-bypass-approvals-and-sandbox\`；
  - \`cursor\`，"Cursor Agent"，支持跳过审批，命名方式 \`tmux\`，命令 \`agent\`，跳过参数 \`--force\`；
  - \`grok\`，"Grok"，支持跳过审批，命名方式 \`tmux\`，命令 \`grok\`，跳过参数 \`--always-approve\`。
- 新窗口中启动的是裸命令；只有 \`bypass\` 为 true 且该启动器有跳过参数时，才在后面追加跳过参数。\`tmux\` 命名方式不追加任何命名参数，agent 的名字由窗口名承载。
- 加上 \`notifications_v1\` 能力不会改变或移除启动器列表。

**边界约束**
- 命令保持裸名，在窗口启动时由 tmux 按主机的 PATH 解析；守护进程在启动时不检查这些命令是否存在。
- 客户端不能指定可执行文件：只接受列表中的 \`provider\`，其他值得到 \`provider_unavailable\`。
- 每个启动器的线上校验：\`provider\` 与 \`display_name\` 非空，\`naming\` 只能是 \`cli\` 或 \`tmux\`，同一 provider 不能出现两次；违反任一条的 \`auth_ack\` 无法编码。

**预期输出与拒收条件**
- \`ok:true\` 的 \`auth_ack\` 包含 \`agent_launchers\` 键，恰好四项；客户端请求 \`notifications_v1\` 时也一样。
- bypass 为 true：pi 启动 \`pi\`；codex 启动 \`codex --dangerously-bypass-approvals-and-sandbox\`；cursor 启动 \`agent --force\`；grok 启动 \`grok --always-approve\`。bypass 为 false：各自启动裸命令。
- \`tmux\` 命名的 codex 启动器绝不会收到命名参数：名字为 "named-window" 且 bypass 为 true 时，命令恰好是 \`codex --dangerously-bypass-approvals-and-sandbox\`。

**主见证**：出厂集合由 TestAgentLaunchersKeepBareCommandsAndCapabilities（agent_launcher_test.go）见证；线上形状由 TestAuthAckAdvertisesAgentLaunchers 与 TestAuthAckKeepsAgentLaunchersWithNotificationsCapability（create_agent_red_test.go）见证；命令拼装由 TestPiAgentLauncherUsesTmuxNamingWithoutGuessedFlags 与 TestAgentLauncherTmuxFallbackOmitsCliNameFlag（create_agent_test.go）见证；另有 TestAuthAckAgentLaunchersWire（protocol 包 create_agent_test.go）。以上在两次账本运行中均为绿。没有测试向 \`auth_ack\` 校验提供非法启动器，这三条规则来自代码。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
