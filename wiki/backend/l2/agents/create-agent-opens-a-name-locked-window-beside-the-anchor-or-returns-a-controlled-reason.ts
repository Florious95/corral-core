import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-agents-a-phone-starts-an-agent-beside-a-session-and-closes-one-pane';
import t0 from '@repo/server/internal/api/create_agent_e2e_test.go';
import t1 from '@repo/server/internal/api/create_agent_red_test.go';
import t2 from '@repo/server/internal/api/create_agent_test.go';
import t3 from '@repo/server/internal/protocol/create_agent_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/create-agent-opens-a-name-locked-window-beside-the-anchor-or-returns-a-controlled-reason.md',
  title: {
    en: 'create_agent opens a new tmux window in the anchor pane\'s session and directory with the requested name locked, or answers with one of five controlled reasons',
    zh: 'create_agent 在锚点面板所在的会话和目录中打开一个锁定了请求名字的新 tmux 窗口，否则用五个受控原因之一作答',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. The launcher set and the command each launcher runs are stated in the launcher contract; this contract covers the request, the anchor and the result.

**Trigger / Input**
- \`create_agent\` \`{req_id, workspace, anchor_ref, provider, name, bypass}\` on an authenticated connection.

**State / Branches** (checked in this order; the first failure wins, and every failure is \`create_agent_result\` \`{req_id, ok:false, reason}\`)
- \`req_id\` 0: refused by the codec with \`error\` code \`invalid_field\`, not with a result.
- \`workspace\`, \`provider\` or \`anchor_ref\` empty, or \`name\` invalid: \`invalid_field\`.
- \`provider\` not in the launcher set: \`provider_unavailable\`.
- \`bypass\` true for a launcher that does not support it (pi): \`unsupported_bypass\`.
- Anchor not in the current catalog, or the catalog entry's ref differs from \`anchor_ref\`, its working directory differs from \`workspace\`, or it has no socket or no tmux session: \`target_not_found\`.
- tmux refuses to create the window or to lock its name: \`launch_failed\`.
- Success: tmux \`new-window -d\` in the anchor pane's tmux session, with the anchor pane's working directory, window name \`name\` and the launcher's command; then window options \`automatic-rename off\` and \`allow-rename off\`, and pane title \`name\`. The result is \`{req_id, ok:true, ref, name, naming:"tmux"}\`, where \`ref\` is the anchor's socket path, the byte 0x1f, then the new pane id. A catalog scan is woken so the new pane appears in the listing.

**Boundary Rules**
- A valid \`name\` is non-empty after trimming spaces, valid UTF-8, at most 64 characters, and free of control characters: "修复测试员" and "name with spaces!" are valid; "", "   " and a name containing a newline are not.
- Result encoding: \`ok:true\` requires \`ref\`, \`name\`, \`naming\` equal to \`cli\` or \`tmux\`, and no \`reason\`; \`ok:false\` carries only \`reason\`, from the closed set \`invalid_field\`, \`target_not_found\`, \`provider_unavailable\`, \`unsupported_bypass\`, \`launch_failed\`. Any other reason, such as command output, cannot be encoded.
- Launch errors are logged at debug level and never sent to the client.
- A \`launch_failed\` does not guarantee that no window was created: tmux may accept the window and then refuse an option update (see the folded attachment).

**Expected Output / Refusal**
- Anchor \`/tmp/mahjong.sock\` + 0x1f + \`%0\`, absent from an empty catalog, provider \`pi\`, name \`red-test-agent\`: \`create_agent_result\` with \`ok:false\` and \`reason:"target_not_found"\`, never an \`error\` frame.
- With a fixture launcher whose command is \`/bin/sh\` and the only catalog pane as anchor: \`ok:true\`, \`naming:"tmux"\`, \`name:"child window"\`, and tmux reports \`#{window_name}|#{pane_title}|#{automatic-rename}|#{allow-rename}\` = \`child window|child window|0|0\` for the new pane.
- \`create_agent\` with name "修复测试员" and \`bypass:true\` survives encode and decode unchanged; a result \`{req_id:1, reason:"command output"}\` cannot be encoded ("unknown create_agent reason").

**Primary witness**: TestCreateAgentUsesAnchorSessionAndLocksTmuxName (create_agent_e2e_test.go, a white-box journey on a real tmux server) and TestCreateAgentFrameReturnsTypedResult (create_agent_red_test.go), with TestValidateAgentName (create_agent_test.go), TestCreateAgentFramesRoundTrip and TestCreateAgentResultRejectsUncontrolledReason (protocol create_agent_test.go). All are GREEN in both ledger runs. The \`invalid_field\`, \`provider_unavailable\`, \`unsupported_bypass\` and \`launch_failed\` results and the workspace-mismatch branch are not driven by any test.`,
    zh: `细化 ${parent}，回答 ${scenario}。启动器集合以及各启动器运行的命令写在启动器契约中；本契约覆盖请求、锚点与结果。

**触发与输入**
- 已认证的连接上发送 \`create_agent\` \`{req_id, workspace, anchor_ref, provider, name, bypass}\`。

**状态与分支**（按此顺序检查，第一个失败即为结果；所有失败都是 \`create_agent_result\` \`{req_id, ok:false, reason}\`）
- \`req_id\` 为 0：由编解码器以 code 为 \`invalid_field\` 的 \`error\` 拒绝，而不是返回结果。
- \`workspace\`、\`provider\` 或 \`anchor_ref\` 为空，或 \`name\` 不合法：\`invalid_field\`。
- \`provider\` 不在启动器集合中：\`provider_unavailable\`。
- 对不支持跳过审批的启动器（pi）设置 \`bypass\` 为 true：\`unsupported_bypass\`。
- 锚点不在当前目录中，或目录条目的引用与 \`anchor_ref\` 不同、工作目录与 \`workspace\` 不同、没有 socket 或没有 tmux 会话：\`target_not_found\`。
- tmux 拒绝创建窗口或拒绝锁定名字：\`launch_failed\`。
- 成功：在锚点面板所在的 tmux 会话中执行 \`new-window -d\`，工作目录为锚点面板的工作目录，窗口名为 \`name\`，命令为启动器的命令；随后设置窗口选项 \`automatic-rename off\` 与 \`allow-rename off\`，并把面板标题设为 \`name\`。结果为 \`{req_id, ok:true, ref, name, naming:"tmux"}\`，其中 \`ref\` 是锚点的 socket 路径、字节 0x1f、新面板标识三者相连。随后唤醒一次目录扫描，让新面板出现在列表中。

**边界约束**
- 合法的 \`name\`：去掉首尾空格后非空、是合法 UTF-8、最多 64 个字符、不含控制字符。"修复测试员" 与 "name with spaces!" 合法；""、"   " 和含换行的名字不合法。
- 结果编码：\`ok:true\` 必须带 \`ref\`、\`name\`、取值为 \`cli\` 或 \`tmux\` 的 \`naming\`，且不带 \`reason\`；\`ok:false\` 只带 \`reason\`，取值属于闭集 \`invalid_field\`、\`target_not_found\`、\`provider_unavailable\`、\`unsupported_bypass\`、\`launch_failed\`。其他原因（例如命令输出）无法编码。
- 启动错误只以调试级别写入日志，从不发给客户端。
- \`launch_failed\` 不保证没有创建窗口：tmux 可能已接受新窗口，随后又拒绝某个选项设置（见折叠附件）。

**预期输出与拒收条件**
- 锚点为 \`/tmp/mahjong.sock\` + 0x1f + \`%0\`、目录为空、provider 为 \`pi\`、名字为 \`red-test-agent\`：收到 \`ok:false\`、\`reason:"target_not_found"\` 的 \`create_agent_result\`，绝不是 \`error\` 帧。
- 使用命令为 \`/bin/sh\` 的夹具启动器、以目录中唯一的面板为锚点：\`ok:true\`、\`naming:"tmux"\`、\`name:"child window"\`，tmux 对新面板报告 \`#{window_name}|#{pane_title}|#{automatic-rename}|#{allow-rename}\` = \`child window|child window|0|0\`。
- 名字为 "修复测试员"、\`bypass:true\` 的 \`create_agent\` 编码再解码后保持不变；结果 \`{req_id:1, reason:"command output"}\` 无法编码（"unknown create_agent reason"）。

**主见证**：TestCreateAgentUsesAnchorSessionAndLocksTmuxName（create_agent_e2e_test.go，真实 tmux 服务器上的白盒旅程）与 TestCreateAgentFrameReturnsTypedResult（create_agent_red_test.go），加上 TestValidateAgentName（create_agent_test.go）、TestCreateAgentFramesRoundTrip 与 TestCreateAgentResultRejectsUncontrolledReason（protocol 包 create_agent_test.go），两次账本运行中均为绿。\`invalid_field\`、\`provider_unavailable\`、\`unsupported_bypass\`、\`launch_failed\` 这几种结果以及工作目录不符的分支，没有任何测试驱动。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
