import parent from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import scenario from '@native/backend/e2e/e2e-upload-a-tailnet-upload-goes-through-the-app-tunnel';
import t0 from '@repo/server/internal/tsnetd/tsnetd_test.go';
import t1 from '@repo/server/cmd/agentmirrord/daemon_tailnet_degrade_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-lan-listener-always-opens-and-the-tailnet-node-needs-a-key.md',
  title: {
    en: 'The LAN listener always opens; an embedded tailnet node is built only when a key is configured, starts only after the LAN serves, and a failed start leaves the LAN running',
    zh: '局域网监听始终打开；内嵌 tailnet 节点只在配置了密钥时构造，只在局域网开始服务后启动，启动失败时局域网继续运行',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Building the daemon's listener group from: the \`-listen\` address, the host name, the tailnet key (the option, or \`TS_AUTHKEY\` when the option is empty), a node state directory, and the control-plane URL (\`TS_CONTROL_URL\`, empty meaning the official one).
- Later, at daemon level only: bringing the node up and opening the tailnet listener.

**State / Branches**
- The LAN address cannot be bound: building fails with \`tsnetd: LAN listen on "<addr>"\` and nothing stays open.
- No key: a LAN-only group, a warning \`tailnet 未启用：未配置 TS authkey，仅 LAN 监听\`, no node state directory created; asking it to bring the node up or to open the tailnet listener returns \`tsnetd: tailnet disabled (no TS authkey)\` with no IP and no listener.
- Key present and \`TS_DEBUG_REGISTER\` set to a true value or to anything that is not a boolean: building is refused with \`tsnetd: TS_DEBUG_REGISTER must be disabled when a TS authkey is configured\` and the LAN listener is closed. A false value is allowed.
- Key present otherwise: the state directory is created with mode \`0700\` (nested paths included) and a node is configured with the host name, the key, that directory and the control URL, but not started; log \`tailnet 已启用\`.
- At daemon level, once the LAN listener is serving: the node is brought up in the background with a 60 s limit. On failure or timeout the daemon logs a warning with code \`tailnet_up_failed\` and keeps serving the LAN. On success, an IPv4 tailnet address joins the address set the identity proof may bind to, then the tailnet listener opens; if that fails, code \`tailnet_listen_failed\` and the LAN keeps serving; if it opens, log \`tailnet 已入网\` and the same handler serves it, a later serve error logging code \`tailnet_serve_failed\`.

**Boundary Rules**
- The tailnet listener uses the port number the LAN listener actually bound: \`-listen 127.0.0.1:0\` yields the kernel-chosen port on both.
- A key given as an option wins over \`TS_AUTHKEY\`.
- Every log line from the upstream node library is logged at debug level with each occurrence of the key replaced by \`[REDACTED]\`; errors from bringing the node up or opening its listener are redacted the same way.
- Closing the group is idempotent: the first close shuts the node only if a start was attempted, then the LAN listener; a later close returns the first result.
- Building alone never contacts a control plane.
- The tailnet never ends the process: a failed start, a failed tailnet listener and a later tailnet serve error each log one warning without the key, and the LAN listener keeps serving.

**Expected Output / Refusal**
- No key, \`-listen 127.0.0.1:0\`: a LAN listener that accepts a dialled connection, tailnet disabled, no node, no state directory.
- Key \`tskey-test-fake\`, host name \`agentmirror-host\`, state directory D: tailnet enabled, node configured with exactly those values; with control URL \`http://127.0.0.1:8090\` the node carries it.
- Option key \`tskey-test-option\` with \`TS_AUTHKEY=tskey-test-env\`: the node carries \`tskey-test-option\`; no option key: \`tskey-test-env\`.
- An upstream line containing the key: the logged text no longer contains it.
- \`TS_DEBUG_REGISTER=true\` with a key: refused, and the error text does not contain the key.
- After close: accepting on the LAN listener fails; a second close returns no error.
- With no node state directory option the default is \`agentmirror/tsnet\` under the user configuration directory; the daemon always passes \`tsnet\` under its state directory instead.
- Daemon with a key configured and a node whose start fails before any network contact (its state store cannot be opened), LAN on a loopback port: the LAN answers HTTP before and after the failure; exactly one WARN line with code \`tailnet_up_failed\`, without the key; the process keeps running; a later SIGTERM ends it with exit code 0.

**Primary witness**: the fifteen cases of the listener group's unit file, among them TestNewDegradedNoAuthkey, TestNewWithAuthkeyConstructsOnly, TestNewUsesActualLANPortForTailnet, TestNewRejectsRegisterDebugWithAuthKey, TestUpstreamLogRedactsAuthKey and TestCloseReleasesLAN, all GREEN in both ledger runs. At daemon level, TestRunTailnetStartFailureKeepsLANServing (daemon_tailnet_degrade_test.go) witnesses the failed-start degrade path; it is GREEN at f41ed2682, since the code already degraded there, and on the integrated tree 48e1c16fd.

**Evidence outside the native graph**: no test brings a real node onto a tailnet, so the 60 s limit, a failed tailnet listener (\`tailnet_listen_failed\`), serving the tailnet listener and a later tailnet serve error (\`tailnet_serve_failed\`) have no witness; the daemon-level witness covers only a start that fails. The no-key LAN-only path is witnessed by TestNewDegradedNoAuthkey and TestDegradedListenTailnetRejected.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 用以下输入构建守护进程的监听器组：\`-listen\` 地址、主机名、tailnet 密钥（选项值，选项为空时取 \`TS_AUTHKEY\`）、节点状态目录、控制面地址（\`TS_CONTROL_URL\`，为空表示官方控制面）。
- 之后仅在守护进程层面：拉起节点并打开 tailnet 监听器。

**状态与分支**
- 局域网地址无法绑定：构建失败，错误为 \`tsnetd: LAN listen on "<addr>"\`，不留任何打开的套接字。
- 没有密钥：只有局域网的监听器组，告警 \`tailnet 未启用：未配置 TS authkey，仅 LAN 监听\`，不创建节点状态目录；要求它拉起节点或打开 tailnet 监听器时返回 \`tsnetd: tailnet disabled (no TS authkey)\`，没有 IP 也没有监听器。
- 有密钥且 \`TS_DEBUG_REGISTER\` 为真值或不是布尔值：拒绝构建，错误为 \`tsnetd: TS_DEBUG_REGISTER must be disabled when a TS authkey is configured\`，并关闭局域网监听器。为假值时允许。
- 其他有密钥的情况：以 \`0700\` 权限创建状态目录（含多级路径），用主机名、密钥、该目录与控制面地址配置一个节点但不启动；日志 \`tailnet 已启用\`。
- 守护进程层面，局域网监听器开始服务后：在后台以 60 秒上限拉起节点。失败或超时时记录代码为 \`tailnet_up_failed\` 的告警，继续服务局域网。成功时，节点的 IPv4 tailnet 地址加入身份证明可绑定的地址集，然后打开 tailnet 监听器；打开失败记录代码 \`tailnet_listen_failed\`，局域网继续服务；打开成功记录 \`tailnet 已入网\`，由同一个处理器提供服务，之后的服务错误记录代码 \`tailnet_serve_failed\`。

**边界约束**
- tailnet 监听器使用局域网监听器实际绑定的端口号：\`-listen 127.0.0.1:0\` 时两者都用内核选定的端口。
- 以选项给出的密钥优先于 \`TS_AUTHKEY\`。
- 上游节点库的每行日志以调试级别记录，其中密钥的每次出现都替换为 \`[REDACTED]\`；拉起节点或打开其监听器的错误同样脱敏。
- 关闭监听器组是幂等的：第一次关闭时，只有尝试过启动的节点才会被关闭，随后关闭局域网监听器；之后的关闭返回第一次的结果。
- 仅构建从不接触控制面。
- tailnet 从不结束进程：拉起失败、tailnet 监听失败以及之后的 tailnet 服务错误都只记录一条不含密钥的告警，局域网监听器继续服务。

**预期输出与拒收条件**
- 无密钥、\`-listen 127.0.0.1:0\`：局域网监听器能接受一次拨入连接，tailnet 未启用，没有节点，也没有状态目录。
- 密钥 \`tskey-test-fake\`、主机名 \`agentmirror-host\`、状态目录 D：tailnet 已启用，节点恰好配置为这些值；控制面地址为 \`http://127.0.0.1:8090\` 时节点带有该地址。
- 选项密钥 \`tskey-test-option\` 加 \`TS_AUTHKEY=tskey-test-env\`：节点带 \`tskey-test-option\`；没有选项密钥时带 \`tskey-test-env\`。
- 含密钥的上游日志行：记录下来的文本不再包含密钥。
- 有密钥时 \`TS_DEBUG_REGISTER=true\`：拒绝构建，错误文本不含密钥。
- 关闭之后：在局域网监听器上接受连接失败；第二次关闭不返回错误。
- 没有给节点状态目录选项时默认取用户配置目录下的 \`agentmirror/tsnet\`；守护进程总是改为传入其状态目录下的 \`tsnet\`。
- 守护进程配置了密钥，节点在任何网络接触之前启动失败（无法打开其状态存储），局域网监听在回环端口上：失败前后局域网都应答 HTTP；恰好一条代码为 \`tailnet_up_failed\` 的 WARN 日志，不含密钥；进程继续运行；之后的 SIGTERM 以退出码 0 结束它。

**主见证**：监听器组单元文件中的十五个用例，其中包括 TestNewDegradedNoAuthkey、TestNewWithAuthkeyConstructsOnly、TestNewUsesActualLANPortForTailnet、TestNewRejectsRegisterDebugWithAuthKey、TestUpstreamLogRedactsAuthKey 与 TestCloseReleasesLAN，两次账本运行中均为绿。守护进程层面，TestRunTailnetStartFailureKeepsLANServing（daemon_tailnet_degrade_test.go）见证启动失败的降级路径；由于代码本就降级，它在 f41ed2682 上为绿，在集成树 48e1c16fd 上也为绿。

**原生图谱之外的证据**：没有任何测试让真实节点入网，因此 60 秒上限、tailnet 监听器打开失败（\`tailnet_listen_failed\`）、tailnet 监听器上的服务以及之后的 tailnet 服务错误（\`tailnet_serve_failed\`）都没有见证；守护进程层面的见证只覆盖启动失败。无密钥、只有局域网的路径由 TestNewDegradedNoAuthkey 与 TestDegradedListenTailnetRejected 见证。`,
  },
  scripts: [t0, t1],
} satisfies L2;
