import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursorprovider/tmux_transport_test.go';
import t1 from '@repo/server/internal/cursorprovider/control_test.go';
import t2 from '@repo/server/internal/cursorprovider/native_failure_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-native-agent-acp-pane-is-raw-private-and-released-without-killing-the-agent.md',
  title: {
    en: 'A native agent acp pane is created only on explicit request, runs on a raw no-echo tty with stderr kept apart, shares one control client per socket, makes loss visible, and is released without killing the agent',
    zh: '原生 agent acp 面板只在显式请求时创建，运行在原始无回显终端上且 stderr 单独分离，每个 socket 共用一个控制客户端，丢失时明确报告，释放时不杀代理',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route creates this transport at f41ed2682.

**Trigger / Input**
- NewTmuxTransport(ctx, {Socket, Session, CWD, Executable, PrivateRoot}); then Read, Write and Close on the transport.

**State / Branches**
- Preconditions, each a distinct error: Socket, CWD, Executable and PrivateRoot absolute ("cursor provider: native paths must be absolute"); Session non-empty ("cursor provider: native session required"); Socket an existing Unix socket ("cursor provider: explicit socket unavailable") whose tmux socket_path equals it ("cursor provider: socket identity mismatch"); Executable a regular file with an execute bit ("cursor provider: authorized executable unavailable"); PrivateRoot a directory without group or other permission bits ("cursor provider: scratch must be private").
- Creation, bounded at 15 s: a scratch directory "cursor-native-*" under PrivateRoot with a stderr FIFO (mode 0600); a new window "Cursor ACP" in the session and CWD running \`/bin/sh -c "exec 2><fifo>; printf ready ><file>; exec '<Executable>' acp"\`; the pane's tty is switched to raw no-echo before any input; the pane option @corral_acp_binding is set to a host UUID and pane_pid recorded; the pane must not already be piped ("cursor provider: native pipe already owned"); output comes from the shared pipe-pane fanout. Any failure kills only the new pane and removes the scratch.
- Write sends bytes through the socket's persistent control client as "send-keys -H -t %N -- <hex bytes>" commands of at most 512 bytes, each waiting at most 3 s for its acknowledgement; a missing acknowledgement or I/O error invalidates the control channel. Only pane ids of the form %<digits> are written.
- Read returns the original pipe-pane bytes; when the output ends it returns the bridge's loss error if one was reported, else io.EOF; after Close it returns os.ErrClosed.
- stderr is drained separately; only "stderr_bytes=<n>" lines are logged to stderr.log, rotated at 8 MiB keeping two older files; a logging failure is reported by the diagnostic flag while draining continues.
- Close: releases the control reference and the fanout; restores the original termios and unsets @corral_acp_binding only if the pane's binding, tty and pane_pid still match; waits up to 1 s for the stderr drain ("cursor provider: stderr cleanup timed out"); removes the scratch; never kills the agent's pane.

**Boundary Rules**
- One control client per socket: \`tmux -S <socket> -C attach-session -f ignore-size,no-output -t <session>\`, reference-counted across bindings and reaped when the last one closes; it never changes other panes' size.
- A pipe that another owner took over is not detached again; a native exit is surfaced as EOF after its final bytes.

**Expected Output / Refusal**
- A fixture agent that echoes stdin and writes "SYNTHETIC_STDERR_ONLY" to stderr: a JSON-RPC line padded with 1600 repetitions of "中文" (over 9001 bytes) is read back byte for byte; the stderr byte count becomes non-zero while stderr.log does not contain that text; after Close the scratch is gone, the pane's tty still opens, and its termios equals the original.
- Two transports on one socket share one control client; pane %0 keeps its size; closing the first leaves the second working ("x\\n" round-trips); closing the second reaps the control client and empties the registry entry.
- A fixture that echoes one line and exits: the final bytes are read, then Read fails. A foreign pipe-pane attached to the pane: Read fails, Close succeeds, and the pane is still piped.

**Primary witness**: TestNativeTmuxRawPipeNoEchoLongUTF8AndCleanup, TestNativeControlSharedPerSocketWithoutResizeOwnership and TestNativeExitAndForeignPipeAreNotHiddenOrHijacked (real tmux on a private socket, shell-script fixtures), all GREEN in both ledger runs. No case covers the precondition errors, an acknowledgement timeout or stderr rotation.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由会创建该传输。

**触发与输入**
- NewTmuxTransport(ctx, {Socket, Session, CWD, Executable, PrivateRoot})；之后对传输调用 Read、Write 与 Close。

**状态与分支**
- 前置条件，各对应一个错误：Socket、CWD、Executable 与 PrivateRoot 必须是绝对路径（"cursor provider: native paths must be absolute"）；Session 非空（"cursor provider: native session required"）；Socket 是已存在的 Unix socket（"cursor provider: explicit socket unavailable"），且 tmux 报告的 socket_path 与它相等（"cursor provider: socket identity mismatch"）；Executable 是带执行位的普通文件（"cursor provider: authorized executable unavailable"）；PrivateRoot 是没有组或其他用户权限位的目录（"cursor provider: scratch must be private"）。
- 创建，上限 15 秒：在 PrivateRoot 下建临时目录 "cursor-native-*"，内含 stderr FIFO（权限 0600）；在该会话与 CWD 中新建名为 "Cursor ACP" 的窗口，运行 \`/bin/sh -c "exec 2><fifo>; printf ready ><文件>; exec '<Executable>' acp"\`；在任何输入之前把面板终端切到原始无回显模式；把面板选项 @corral_acp_binding 设为一个主机 UUID 并记录 pane_pid；面板不得已被管道接管（"cursor provider: native pipe already owned"）；输出来自共享的 pipe-pane 分发。任何失败只杀掉新建的面板并删除临时目录。
- Write 经由该 socket 的常驻控制客户端发送字节，命令为 "send-keys -H -t %N -- <十六进制字节>"，每条最多 512 字节，每条最多等 3 秒确认；缺少确认或 I/O 错误使控制通道失效。只写入形如 %<数字> 的面板 id。
- Read 返回 pipe-pane 的原始字节；输出结束时，若桥接层报告了丢失错误则返回它，否则返回 io.EOF；Close 之后返回 os.ErrClosed。
- stderr 单独排空；stderr.log 只记录 "stderr_bytes=<n>" 行，达到 8 MiB 时轮转并保留两个旧文件；日志写入失败通过诊断标记报告，排空继续。
- Close：释放控制客户端引用与输出分发；只有面板的绑定值、终端与 pane_pid 都仍匹配时，才恢复原来的终端设置并清除 @corral_acp_binding；最多等 1 秒让 stderr 排空结束（"cursor provider: stderr cleanup timed out"）；删除临时目录；从不杀掉代理的面板。

**边界约束**
- 每个 socket 一个控制客户端：\`tmux -S <socket> -C attach-session -f ignore-size,no-output -t <会话>\`，在多个绑定之间引用计数，最后一个关闭时被回收；它从不改变其他面板的尺寸。
- 被其他所有者接管的管道不会被再次拆除；原生进程退出在其最后的字节之后以 EOF 呈现。

**预期输出与拒收条件**
- 夹具代理回显 stdin，并向 stderr 写 "SYNTHETIC_STDERR_ONLY"：一行以 1600 次 "中文" 填充（超过 9001 字节）的 JSON-RPC 被逐字节读回；stderr 字节计数变为非零，而 stderr.log 中不含该文本；Close 之后临时目录消失，面板终端仍能打开，其终端设置等于原始值。
- 同一 socket 上的两个传输共用一个控制客户端；面板 %0 尺寸不变；关闭第一个后第二个仍可用（"x\\n" 往返无误）；关闭第二个后控制客户端被回收，注册表条目清空。
- 回显一行后退出的夹具：最后的字节被读到，然后 Read 失败。面板被接上外来的 pipe-pane：Read 失败，Close 成功，面板仍处于被管道接管状态。

**主见证**：TestNativeTmuxRawPipeNoEchoLongUTF8AndCleanup、TestNativeControlSharedPerSocketWithoutResizeOwnership 与 TestNativeExitAndForeignPipeAreNotHiddenOrHijacked（私有 socket 上的真实 tmux，shell 脚本夹具），两次账本运行中均为绿。没有用例覆盖前置条件错误、确认超时或 stderr 轮转。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
