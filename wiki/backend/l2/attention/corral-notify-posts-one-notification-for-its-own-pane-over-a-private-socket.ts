import parent from '@native/backend/l1/attention/agent-notifications-reach-the-phone';
import scenario from '@native/backend/e2e/e2e-attention-an-agent-notification-reaches-a-connected-phone';
import t0 from '@repo/server/cmd/corral-notify/main_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'corral-notify posts one notification, linked to the tmux pane it runs in, to the daemon\'s private Unix socket and reports the outcome as an exit code',
    zh: 'corral-notify 把一条与其所在 tmux 面板关联的通知发到守护进程的私有 Unix socket，并以退出码报告结果',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`corral-notify "<body>" [--title T] [--level info|success|warning|error] [--session REF] [--socket PATH] [--request-id ID]\`, or \`corral-notify --stdin [options]\`. Options may come before or after the body, as \`--name value\` or \`--name=value\`; \`--\` ends the options; \`--help\` or \`-h\` prints the usage and exits 0.
- Environment: \`CORRAL_SESSION_REF\`, \`TMUX\`, \`TMUX_PANE\`, \`CORRAL_NOTIFY_SOCKET\`, \`AGENTMIRROR_STATE_DIR\`.

**State / Branches**
- Exactly one positional body, or \`--stdin\` (which reads at most 16385 bytes); both or neither → exit 2.
- An unknown option, including the removed \`--agent-name\` in either spelling, or an option without its value → exit 2, stderr starting with \`corral-notify: usage:\`.
- Pane link: \`--session\`, else \`CORRAL_SESSION_REF\`, else built from \`TMUX\` and \`TMUX_PANE\`. The socket is \`TMUX\` with its last two comma-separated fields removed, symlinks resolved, and on macOS a leading \`/private/tmp/\` shortened to \`/tmp/\`. The ref is that socket, the byte 0x1f, then \`TMUX_PANE\`. With no link, stderr gets \`warning: no session link; notification will remain readable without a pane target\` and the notification is still sent.
- Socket: \`--socket\`, else \`CORRAL_NOTIFY_SOCKET\`, else derived from the state directory (\`AGENTMIRROR_STATE_DIR\`, else the pairing token directory): \`<dir>/notify.sock\`, or \`<temp dir>/corral-notify-<first 16 hex digits of sha256(dir)>.sock\` when that path would be 100 bytes or longer. No resolvable state directory → exit 3.
- The request \`{request_id, title, body, session_ref, level}\` is sent as \`POST http://localhost/v1/notifications\` over the socket with a 3 s timeout, and never carries \`agent_name\`. Transport error → exit 3 (\`daemon unavailable\`); timeout or a reply that is not JSON → exit 5 (\`outcome_unknown\`); status other than 200 or \`accepted:false\` → exit 4 (\`not_accepted: <error>\`); otherwise the reply JSON is printed on stdout and the exit code is 0.

**Boundary Rules**
- Body: non-empty, not only whitespace, valid UTF-8, at most 16384 bytes, no control characters other than newline, carriage return and tab; otherwise exit 2.
- Title: default \`Agent 任务通知\`, at most 256 bytes, same character rules. Level: default \`success\`, otherwise one of \`info\`, \`success\`, \`warning\`, \`error\`. Violations exit 2.
- \`--request-id\`: at most 128 bytes, no NUL, CR or LF, otherwise exit 2; when absent a fresh UUID v4 is used, so a deliberate retry must pass the same id.
- The daemon side of the socket is private: its directory is created with mode 0700 and the socket file is set to 0600. The publish route exists only on this socket, never on the LAN or tailnet handler.

**Expected Output / Refusal**
- On macOS, \`TMUX=/private/tmp/tmux-notify/default,123,0\` and \`TMUX_PANE=%7\` give the ref \`/tmp/tmux-notify/default\` + 0x1f + \`%7\`.
- With \`TMUX\` pointing at a symlink to the socket, \`CORRAL_SESSION_REF\` empty and \`CORRAL_NOTIFY_SOCKET\` set, \`corral-notify 极简通知 --title 完成 --level success\` exits 0 with empty stderr; the request's \`session_ref\` is the resolved socket + 0x1f + \`%7\`, and it has no \`agent_name\` key.
- \`body --agent-name spoof\` and \`body --agent-name=spoof\` are refused, and the usage text does not mention \`agent-name\`.

**Primary witness**: TestMinimalNotificationDerivesTMUXRefWithoutAgentName (runs the real entry point against a fake HTTP server on a Unix socket), TestAgentNameOptionRemoved and TestTMUXSocketAlias (main_test.go). All are GREEN in both ledger runs; TestTMUXSocketAlias skips on hosts other than macOS, and the ledger host is macOS. Exit codes 3, 4 and 5, the \`--stdin\` path, the body and title limits, and the socket modes are not driven by any test.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`corral-notify "<正文>" [--title T] [--level info|success|warning|error] [--session REF] [--socket PATH] [--request-id ID]\`，或 \`corral-notify --stdin [选项]\`。选项可以写在正文之前或之后，形式为 \`--name value\` 或 \`--name=value\`；\`--\` 结束选项；\`--help\` 或 \`-h\` 打印用法并以 0 退出。
- 环境变量：\`CORRAL_SESSION_REF\`、\`TMUX\`、\`TMUX_PANE\`、\`CORRAL_NOTIFY_SOCKET\`、\`AGENTMIRROR_STATE_DIR\`。

**状态与分支**
- 恰好一个位置参数作为正文，或使用 \`--stdin\`（最多读取 16385 字节）；两者都有或都没有 → 退出码 2。
- 未知选项（包括已移除的 \`--agent-name\`，两种写法都算），或选项缺少取值 → 退出码 2，stderr 以 \`corral-notify: usage:\` 开头。
- 面板关联：取 \`--session\`，否则取 \`CORRAL_SESSION_REF\`，否则由 \`TMUX\` 与 \`TMUX_PANE\` 构造。socket 是 \`TMUX\` 去掉最后两个逗号分隔字段后的部分，解析符号链接，并在 macOS 上把开头的 \`/private/tmp/\` 缩短为 \`/tmp/\`。引用由该 socket、字节 0x1f、\`TMUX_PANE\` 三者相连。没有关联时，stderr 输出 \`warning: no session link; notification will remain readable without a pane target\`，通知仍会发送。
- socket：取 \`--socket\`，否则取 \`CORRAL_NOTIFY_SOCKET\`，否则由状态目录推导（\`AGENTMIRROR_STATE_DIR\`，否则为配对令牌目录）：\`<目录>/notify.sock\`；该路径达到 100 字节或更长时，改用 \`<临时目录>/corral-notify-<sha256(目录) 的前 16 个十六进制字符>.sock\`。无法确定状态目录 → 退出码 3。
- 请求 \`{request_id, title, body, session_ref, level}\` 以 \`POST http://localhost/v1/notifications\` 经该 socket 发送，超时 3 秒，从不携带 \`agent_name\`。传输错误 → 退出码 3（\`daemon unavailable\`）；超时或回复不是 JSON → 退出码 5（\`outcome_unknown\`）；状态码不是 200 或 \`accepted:false\` → 退出码 4（\`not_accepted: <error>\`）；否则把回复 JSON 打印到 stdout，退出码 0。

**边界约束**
- 正文：非空、不能只有空白、合法 UTF-8、最多 16384 字节、除换行、回车、制表符外不含控制字符；否则退出码 2。
- 标题：默认 \`Agent 任务通知\`，最多 256 字节，字符规则相同。级别：默认 \`success\`，否则只能是 \`info\`、\`success\`、\`warning\`、\`error\`。违反时退出码 2。
- \`--request-id\`：最多 128 字节，不含 NUL、CR、LF，否则退出码 2；未提供时使用新的 UUID v4，所以有意的重试必须传入同一个 id。
- socket 的守护进程一侧是私有的：其目录以 0700 创建，socket 文件设为 0600。发布入口只存在于这个 socket 上，绝不出现在局域网或 tailnet 处理器上。

**预期输出与拒收条件**
- 在 macOS 上，\`TMUX=/private/tmp/tmux-notify/default,123,0\` 与 \`TMUX_PANE=%7\` 得到引用 \`/tmp/tmux-notify/default\` + 0x1f + \`%7\`。
- \`TMUX\` 指向 socket 的一个符号链接、\`CORRAL_SESSION_REF\` 为空、设置了 \`CORRAL_NOTIFY_SOCKET\` 时，\`corral-notify 极简通知 --title 完成 --level success\` 以 0 退出且 stderr 为空；请求中的 \`session_ref\` 是解析后的 socket + 0x1f + \`%7\`，且没有 \`agent_name\` 键。
- \`body --agent-name spoof\` 与 \`body --agent-name=spoof\` 都被拒绝，用法文本不提及 \`agent-name\`。

**主见证**：main_test.go 中的 TestMinimalNotificationDerivesTMUXRefWithoutAgentName（对接 Unix socket 上的假 HTTP 服务器运行真实入口）、TestAgentNameOptionRemoved 与 TestTMUXSocketAlias，两次账本运行中均为绿；TestTMUXSocketAlias 在 macOS 以外的主机上跳过，账本主机是 macOS。退出码 3、4、5，\`--stdin\` 路径，正文与标题上限，以及 socket 权限，没有任何测试驱动。`,
  },
  scripts: [t0],
} satisfies L2;
