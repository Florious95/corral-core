import parent from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import scenario from '@native/backend/e2e/e2e-agents-a-phone-starts-an-agent-beside-a-session-and-closes-one-pane';
import t0 from '@repo/server/internal/api/close_session_test.go';
import t1 from '@repo/server/internal/protocol/close_session_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/close-session-kills-exactly-the-addressed-pane.md',
  title: {
    en: 'close_session kills exactly the pane its ref names, never its window or session, and answers ok or a stable reason',
    zh: 'close_session 只结束引用所指的那个面板，绝不扩大到窗口或会话，并答复成功或一个稳定的原因',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`close_session\` \`{req_id, ref}\` on an authenticated connection, where \`ref\` is a socket path, the byte 0x1f, then a tmux pane id.

**State / Branches**
- \`req_id\` 0 or \`ref\` empty: refused by the codec with \`error\` code \`invalid_field\`.
- \`ref\` cannot be parsed (no 0x1f separator, socket path empty or not absolute, pane id not \`%\` followed by decimal digits): \`close_session_result\` \`{req_id, ok:false, reason:"session_not_found"}\`, and tmux is not called.
- Parsed: tmux \`kill-pane -t <pane id>\` on that socket.
  - tmux reports the pane missing or the server unreachable: \`ok:false\`, \`reason:"session_not_found"\`.
  - Any other tmux failure: \`ok:false\`, \`reason:"close_failed"\`.
  - Success: \`{req_id, ok:true}\` with no \`reason\`, and a catalog scan is woken so the removal reaches clients as a listing change.

**Boundary Rules**
- The target is always the pane id; the request is never widened to a window or session target, so other panes in the same window and the window itself survive.
- The server does not check that \`ref\` appears in the current catalog: any parseable socket and pane are acted on (see the folded attachment).
- Result encoding: \`ok:true\` must not carry \`reason\`; \`ok:false\` must carry one; \`req_id\` must be at least 1.

**Expected Output / Refusal**
- A window with two cat panes; \`close_session\` with \`req_id\` 17 and the first pane's ref: \`close_session_result\` with \`ok:true\`, \`req_id\` 17 and no reason; afterwards \`list-panes -a\` shows only the sibling pane, and \`list-windows\` shows one window.
- \`ref\` "not-a-socket:0", \`req_id\` 18: \`ok:false\`, \`req_id\` 18, \`reason:"session_not_found"\`; the pane count is unchanged.
- \`close_session\` \`{req_id:7, ref:"/tmp/tmux.sock" + 0x1f + "%10"}\` encodes with \`"type":"close_session"\` and decodes back equal. \`CloseSession{}\`, \`CloseSession{req_id:1}\`, \`CloseSessionResult{}\`, \`{req_id:1, ok:false}\` without reason, and \`{req_id:1, ok:true, reason:"close_failed"}\` cannot be encoded; \`{req_id:1, reason:"session_not_found"}\` validates.

**Primary witness**: TestCloseSessionKillsOnlyTargetPane and TestCloseSessionRejectsMalformedRefWithoutTmuxTargetWidening (api close_session_test.go, white-box journeys on a real tmux server), with TestCloseSessionFramesRoundTrip and TestCloseSessionValidation (protocol close_session_test.go). All are GREEN in both ledger runs. The \`close_failed\` reason and the pane-missing branch after a successful parse are not driven by any test.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接上发送 \`close_session\` \`{req_id, ref}\`，其中 \`ref\` 由 socket 路径、字节 0x1f、tmux 面板标识三者相连而成。

**状态与分支**
- \`req_id\` 为 0 或 \`ref\` 为空：由编解码器以 code 为 \`invalid_field\` 的 \`error\` 拒绝。
- \`ref\` 无法解析（没有 0x1f 分隔符、socket 路径为空或不是绝对路径、面板标识不是 \`%\` 加十进制数字）：返回 \`close_session_result\` \`{req_id, ok:false, reason:"session_not_found"}\`，不调用 tmux。
- 解析成功：在该 socket 上执行 tmux \`kill-pane -t <面板标识>\`。
  - tmux 报告面板不存在或服务器不可达：\`ok:false\`，\`reason:"session_not_found"\`。
  - 其他 tmux 失败：\`ok:false\`，\`reason:"close_failed"\`。
  - 成功：\`{req_id, ok:true}\`，不带 \`reason\`；并唤醒一次目录扫描，让面板消失以列表变化的形式到达客户端。

**边界约束**
- 目标始终是面板标识；请求从不扩大为窗口或会话目标，因此同一窗口里的其他面板以及窗口本身都保留。
- 服务器不检查 \`ref\` 是否出现在当前目录中：任何可解析的 socket 与面板都会被执行（见折叠附件）。
- 结果编码：\`ok:true\` 不得带 \`reason\`；\`ok:false\` 必须带一个；\`req_id\` 至少为 1。

**预期输出与拒收条件**
- 一个窗口中有两个 cat 面板；用第一个面板的引用、\`req_id\` 17 发送 \`close_session\`：收到 \`ok:true\`、\`req_id\` 17、没有 reason 的 \`close_session_result\`；之后 \`list-panes -a\` 只列出兄弟面板，\`list-windows\` 只有一个窗口。
- \`ref\` 为 "not-a-socket:0"、\`req_id\` 18：\`ok:false\`、\`req_id\` 18、\`reason:"session_not_found"\`；面板数量不变。
- \`close_session\` \`{req_id:7, ref:"/tmp/tmux.sock" + 0x1f + "%10"}\` 编码后含 \`"type":"close_session"\`，解码后与原值相等。\`CloseSession{}\`、\`CloseSession{req_id:1}\`、\`CloseSessionResult{}\`、不带 reason 的 \`{req_id:1, ok:false}\`、以及 \`{req_id:1, ok:true, reason:"close_failed"}\` 都无法编码；\`{req_id:1, reason:"session_not_found"}\` 能通过校验。

**主见证**：TestCloseSessionKillsOnlyTargetPane 与 TestCloseSessionRejectsMalformedRefWithoutTmuxTargetWidening（api 包 close_session_test.go，真实 tmux 服务器上的白盒旅程），加上 TestCloseSessionFramesRoundTrip 与 TestCloseSessionValidation（protocol 包 close_session_test.go），两次账本运行中均为绿。\`close_failed\` 原因以及解析成功后面板不存在的分支，没有任何测试驱动。`,
  },
  scripts: [t0, t1],
} satisfies L2;
