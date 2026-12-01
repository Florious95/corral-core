import daemon from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { acquirePidfile, resolveStateDir } from '@repo/server/cmd/agentmirrord/pidfile.go';
import { Load } from '@repo/server/internal/config/config.go';
import { New } from '@repo/server/internal/tsnetd/tsnetd.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A daemon started on a scratch state directory serves its LAN port, a second daemon on the same directory is refused, and a terminate signal frees the port',
    zh: '在临时状态目录上启动的守护进程开始服务其局域网端口，同一目录上的第二个守护进程被拒绝，终止信号释放端口',
  },
  text: {
    en: `Validates ${daemon}.

**Executor**: a white-box journey that builds the real daemon binary from the pinned commit and runs it as a child process with an isolated environment; no phone, no tmux session and no tailnet are needed.

**Driver**: TestUploadDaemonE2E in the unit file upload_e2e_test.go beside the daemon entry point, GREEN in both ledger runs. It lives outside every e2e folder and reaches internals, so it cannot be this scenario's script; it is named here instead. Its upload steps belong to the upload scenario; this scenario uses its start, second-instance and stop steps.

**What a pass requires**: the first daemon accepts TCP connections on its port within 15 s; a second daemon pointed at the same state directory exits with a non-zero status within 8 s; after SIGTERM the first daemon's port refuses connections within 3 s.

**What this track cannot prove**:
- The exit status of the first daemon after SIGTERM: the journey waits for the process but does not assert that it exited 0.
- Anything about the tailnet: the journey strips TS_AUTHKEY, so the listener group is always LAN-only here, and no driver at f41ed2682 brings up a real embedded node.
- Two daemons with different state directories: the lock is per state directory, so such daemons coexist; the journey never tries it.
- Portability: the daemon refuses to start unless its status-probe capability verifies, which at f41ed2682 needs a darwin/arm64 host carrying one specific probe binary, so this journey is green only on such a host (the ledger ran on one).`,
    zh: `验证 ${daemon}。

**执行者**：白盒旅程，由固定提交构建真实守护进程二进制，并在隔离环境中作为子进程运行；不需要手机、tmux 会话或 tailnet。

**驱动**：守护进程入口旁单元文件 upload_e2e_test.go 中的 TestUploadDaemonE2E，两次账本运行均为绿。它不在任何 e2e 目录下且触及内部实现，因此不能作为本场景的脚本，只在此处点名。其中的上传步骤属于上传场景；本场景使用它的启动、第二实例与停止步骤。

**通过条件**：第一个守护进程在 15 秒内在其端口上接受 TCP 连接；指向同一状态目录的第二个守护进程在 8 秒内以非零状态退出；发送 SIGTERM 后，第一个守护进程的端口在 3 秒内拒绝连接。

**本轨道无法证明的内容**：
- 第一个守护进程收到 SIGTERM 后的退出状态：旅程等待进程结束，但不断言其退出码为 0。
- 任何 tailnet 行为：旅程清除了 TS_AUTHKEY，监听器组在这里总是只有局域网，而且 f41ed2682 上没有任何驱动拉起真实的内嵌节点。
- 不同状态目录上的两个守护进程：锁按状态目录生效，这样的两个守护进程可以共存，旅程从未尝试。
- 可移植性：守护进程在状态探针能力校验不通过时拒绝启动，而在 f41ed2682 上校验需要 darwin/arm64 主机和一个特定的探针二进制，因此该旅程只在这样的主机上为绿（账本正是在这样的主机上运行的）。`,
  },
  steps: [
    {
      en: 'Build agentmirrord from the pinned commit, pick a free loopback port other than 9900, a scratch state directory and a scratch HOME, and remove TS_AUTHKEY, TS_CONTROL_URL, XDG_CONFIG_HOME and every AGENTMIRROR_ variable from the environment.',
      zh: '由固定提交构建 agentmirrord，选一个不是 9900 的空闲回环端口、一个临时状态目录和一个临时 HOME，并从环境中移除 TS_AUTHKEY、TS_CONTROL_URL、XDG_CONFIG_HOME 以及所有 AGENTMIRROR_ 变量。',
    },
    {
      en: 'Start it with -listen 127.0.0.1:<port> -host 127.0.0.1 -token <token> -state-dir <dir> -list-interval 1h -log-level error and wait until the port accepts TCP connections, for at most 15 s.',
      zh: '以 -listen 127.0.0.1:<端口> -host 127.0.0.1 -token <令牌> -state-dir <目录> -list-interval 1h -log-level error 启动它，等待端口可以接受 TCP 连接，最多 15 秒。',
    },
    {
      en: 'Start a second agentmirrord with the same -state-dir and another free port; expect it to exit with a non-zero status within 8 s.',
      zh: '用同一个 -state-dir 和另一个空闲端口启动第二个 agentmirrord；预期它在 8 秒内以非零状态退出。',
    },
    {
      en: 'Send SIGTERM to the first daemon (it is killed if still alive after 5 s); expect its port to refuse TCP connections within 3 s.',
      zh: '向第一个守护进程发送 SIGTERM（5 秒后仍存活则强制结束）；预期其端口在 3 秒内拒绝 TCP 连接。',
    },
  ],
  drives: [run, acquirePidfile, resolveStateDir, Load, New],
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [11, 13] },
  ],
} satisfies Scenario;
