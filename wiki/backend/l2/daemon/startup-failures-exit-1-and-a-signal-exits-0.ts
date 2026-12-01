import parent from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import scenario from '@native/backend/e2e/e2e-daemon-a-second-daemon-is-refused-and-a-signal-frees-the-port';
import t0 from '@repo/server/cmd/agentmirrord/main_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/startup-failures-exit-1-and-a-signal-exits-0.md',
  title: {
    en: 'The daemon starts in a fixed order, exits 1 when any non-optional step fails, keeps running when an optional one fails, and exits 0 after an interrupt or terminate signal',
    zh: '守护进程按固定顺序启动，任何必需步骤失败即以 1 退出，可选步骤失败仍继续运行，收到中断或终止信号后以 0 退出',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`agentmirrord <flags>\`, then SIGINT or SIGTERM.
- Separately, \`agentmirrord gui-worker <a> <b>\` or \`agentmirrord gui-worker <a> <b> <session>\`, which runs a managed-agent worker instead of a daemon.

**State / Branches**
- \`gui-worker\` with exactly 3 or 4 arguments: no configuration, lock, token or port is touched; exit 0 when the worker ends or is cancelled, 1 with \`structured agent stopped:\` on stderr otherwise.
- \`-h\` or \`--help\`: usage is printed and the exit code is 0.
- Steps in order, each failure logged and ending with exit 1: load the configuration (\`failed to load config\`); verify the status-probe capability (\`accepted nodeprobe capability unavailable; refusing startup\`); install the signal handler; resolve the state directory (\`failed to resolve state dir\`); take the single-instance lock (\`single-instance guard refused startup\`); resolve the pairing token (\`failed to resolve pairing token\`); resolve the host identity (\`failed to resolve host identity\`); build the listener group (\`failed to open listeners\`); open the notification IPC socket (\`failed to open notification IPC socket\`); print the pairing guide (\`failed to print pairing guide\`).
- Optional steps that only log and continue: notification storage (\`notification storage unavailable; disabling notifications\`, notifications switched off), DNS-SD registration (warning with code \`dns_sd_unavailable\`), and the tailnet node (see the listener-group contract of this area).
- Running: the LAN listener serves the HTTP handler; a serve error other than a normal close logs \`serve failed\` and exits 1.
- SIGINT or SIGTERM: \`shutting down\` is logged, the HTTP server is shut down, then the DNS-SD advertiser, the notification server and socket, the API server, the listener group and the lock are released, and the exit code is 0.

**Boundary Rules**
- The listener group always receives \`tsnet\` under the resolved state directory as the node state directory.
- The signal handler is installed before any control-plane work, so a terminate signal can cut a tailnet start short.
- The startup log line carries \`listen\`, \`qr_listen\`, \`token_source\` (\`explicit\` or \`auto\`), \`upload_dir\`, \`max_upload_mib\`, \`list_interval\` and \`retain_pane_size\`; never the token.
- The advertised port is taken from the bound LAN address: an address without a parsable port gives \`9900\`, and a port outside 1 to 65535 is advertised as 9900.

**Expected Output / Refusal**
- A start in-process with \`-listen 127.0.0.1:0\`, \`-state-dir D\`, \`-token pairing-test\`, \`TS_AUTHKEY\` set, and a listener-group builder that captures its options then fails: exit code 1, and the captured node state directory is \`D/tsnet\`.
- Port extraction: \`0.0.0.0:9901\` gives \`9901\`; \`garbage\` gives \`9900\`.
- SIGTERM to a running daemon: its port stops accepting connections (shown by the journey in the scenario).

**Primary witness**: TestRunPassesResolvedStateDirToTSNet and TestListenPort, GREEN in both ledger runs. The first runs the real start sequence up to the listener group, so it passes only on a host where the status-probe capability verifies; at f41ed2682 that means a darwin/arm64 host with one specific probe binary.

**Evidence outside the native graph**: no test drives the help exit, the capability refusal, the optional-step degradations or the exit code after a signal.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`agentmirrord <参数>\`，随后 SIGINT 或 SIGTERM。
- 另有 \`agentmirrord gui-worker <a> <b>\` 或 \`agentmirrord gui-worker <a> <b> <session>\`，运行一个托管 agent 的 worker 而不是守护进程。

**状态与分支**
- \`gui-worker\` 加恰好 3 或 4 个参数：不触碰配置、锁、令牌或端口；worker 结束或被取消时以 0 退出，否则向标准错误写 \`structured agent stopped:\` 并以 1 退出。
- \`-h\` 或 \`--help\`：打印用法，退出码为 0。
- 依次执行以下步骤，任何一步失败都记录日志并以 1 退出：加载配置（\`failed to load config\`）；校验状态探针能力（\`accepted nodeprobe capability unavailable; refusing startup\`）；安装信号处理；解析状态目录（\`failed to resolve state dir\`）；获取单实例锁（\`single-instance guard refused startup\`）；解析配对令牌（\`failed to resolve pairing token\`）；解析主机身份（\`failed to resolve host identity\`）；构建监听器组（\`failed to open listeners\`）；打开通知 IPC 套接字（\`failed to open notification IPC socket\`）；打印配对指引（\`failed to print pairing guide\`）。
- 只记录日志、继续运行的可选步骤：通知存储（\`notification storage unavailable; disabling notifications\`，通知被关闭）、DNS-SD 注册（代码为 \`dns_sd_unavailable\` 的告警），以及 tailnet 节点（见本域的监听器组契约）。
- 运行中：局域网监听器提供 HTTP 处理器；正常关闭以外的服务错误记录 \`serve failed\` 并以 1 退出。
- SIGINT 或 SIGTERM：记录 \`shutting down\`，关闭 HTTP 服务器，然后依次释放 DNS-SD 通告、通知服务器与套接字、API 服务器、监听器组与锁，退出码为 0。

**边界约束**
- 监听器组收到的节点状态目录总是解析后状态目录下的 \`tsnet\`。
- 信号处理在任何控制面操作之前安装，终止信号可以中断进行中的 tailnet 启动。
- 启动日志行包含 \`listen\`、\`qr_listen\`、\`token_source\`（\`explicit\` 或 \`auto\`）、\`upload_dir\`、\`max_upload_mib\`、\`list_interval\` 与 \`retain_pane_size\`；从不包含令牌。
- 对外通告的端口取自绑定后的局域网地址：地址中没有可解析端口时取 \`9900\`，端口不在 1 到 65535 之间时按 9900 通告。

**预期输出与拒收条件**
- 在进程内以 \`-listen 127.0.0.1:0\`、\`-state-dir D\`、\`-token pairing-test\` 启动，设置 \`TS_AUTHKEY\`，并用一个记录选项后即失败的监听器组构建器：退出码为 1，记录到的节点状态目录为 \`D/tsnet\`。
- 端口提取：\`0.0.0.0:9901\` 得到 \`9901\`；\`garbage\` 得到 \`9900\`。
- 向运行中的守护进程发送 SIGTERM：其端口不再接受连接（由场景中的旅程证明）。

**主见证**：TestRunPassesResolvedStateDirToTSNet 与 TestListenPort，两次账本运行中均为绿。前者真实执行启动序列直到监听器组，因此只在状态探针能力校验通过的主机上通过；在 f41ed2682 上，这意味着 darwin/arm64 主机加一个特定的探针二进制。

**原生图谱之外的证据**：没有测试驱动帮助退出、能力校验拒绝、可选步骤降级或收到信号后的退出码。`,
  },
  scripts: [t0],
} satisfies L2;
