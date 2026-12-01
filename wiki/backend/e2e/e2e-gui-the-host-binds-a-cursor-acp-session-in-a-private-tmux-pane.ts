import structured from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import { OpenStore } from '@repo/server/internal/cursorprovider/store.go';
import { NewTmuxTransport } from '@repo/server/internal/cursorprovider/tmux_transport.go';
import { Start } from '@repo/server/internal/cursorprovider/adapter.go';
import { NewClient } from '@repo/server/internal/cursoracp/client.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'The host binds a Cursor agent acp session in a private tmux pane and opens or loads it only with a proven identity',
    zh: '主机在私有 tmux 面板中绑定 Cursor 的 agent acp 会话，只在身份得到证明后打开或加载',
  },
  text: {
    en: `Tentative: at f41ed2682 no daemon route, CLI command or client reaches the Cursor provider (no product file outside its own package imports it); only host-seam fixture tests drive it, and none composes the tmux transport with the handshake. Validates ${structured}.

**Executor**: white-box tests, no real Cursor agent, no login, no model.
- TestNativeTmuxRawPipeNoEchoLongUTF8AndCleanup, TestNativeControlSharedPerSocketWithoutResizeOwnership and TestNativeExitAndForeignPipeAreNotHiddenOrHijacked: a real tmux server on a private socket, a shell-script fixture as the agent executable. GREEN in both ledger runs.
- TestAdapterHostLoginAndLoadIdentityFailClosed and the four CL-01 acceptance cases: the provider's handshake over an in-memory pipe against a fixture ACP peer. GREEN in both ledger runs.

**What a pass requires**: the pane runs the given executable with the single argument acp on a raw, no-echo tty with stderr separated; the handshake sends initialize, authenticate with cursor_login and either session/new or session/load, and reaches Ready only when the native identity is proven; a failed load never falls back to session/new; releasing the binding leaves the agent's pane alive with its original terminal settings.

**Code this scenario drives that no import can name**: the transport's Read, Write and Close methods, the adapter's State and Manifest methods, and the client's Call and FlushNotifications methods.

**What this track cannot prove**: the real Cursor agent's handshake, login and replay behaviour, any phone or desktop path (none exists at f41ed2682), and the network budgets a future host integration must apply.`,
    zh: `待定：在 f41ed2682 上，没有任何守护进程路由、命令行或客户端能到达 Cursor 提供者（本包之外没有产品文件导入它）；只有主机接口层的夹具测试驱动它，而且没有一个测试把 tmux 传输与握手组合起来。验证 ${structured}。

**执行者**：白盒测试，不需要真实的 Cursor 代理、登录或模型。
- TestNativeTmuxRawPipeNoEchoLongUTF8AndCleanup、TestNativeControlSharedPerSocketWithoutResizeOwnership 与 TestNativeExitAndForeignPipeAreNotHiddenOrHijacked：私有 socket 上的真实 tmux 服务器，以 shell 脚本夹具充当代理可执行文件。两次账本运行均为绿。
- TestAdapterHostLoginAndLoadIdentityFailClosed 与四个 CL-01 验收用例：提供者通过内存管道对夹具 ACP 对端完成握手。两次账本运行均为绿。

**通过条件**：面板以唯一参数 acp 运行给定的可执行文件，终端为原始、无回显模式，stderr 单独分离；握手依次发送 initialize、以 cursor_login 认证，以及 session/new 或 session/load 之一，只有原生身份得到证明才进入就绪；加载失败绝不退回 session/new；释放绑定后代理面板仍然存活，终端设置恢复原样。

**本场景驱动、但无法通过导入命名的代码**：传输的 Read、Write、Close 方法，适配器的 State、Manifest 方法，以及客户端的 Call、FlushNotifications 方法。

**本轨道无法证明的内容**：真实 Cursor 代理的握手、登录与回放行为，任何手机或桌面路径（f41ed2682 上不存在），以及未来主机集成必须施加的网络预算。`,
  },
  steps: [
    {
      en: 'Open a private archive with OpenStore on an absolute directory; expect records and blobs subdirectories with mode 0700 and an exclusive owner lock.',
      zh: '用 OpenStore 在一个绝对路径目录上打开私有归档；预期出现权限为 0700 的 records 与 blobs 子目录，并持有独占的所有者锁。',
    },
    {
      en: 'Create the transport with NewTmuxTransport, giving an explicit tmux socket, session, absolute working directory, absolute agent executable and a private scratch directory; expect a new window "Cursor ACP" running the executable with the argument acp, its tty in raw no-echo mode, and the pane option @corral_acp_binding set.',
      zh: '用 NewTmuxTransport 创建传输，显式给出 tmux socket、会话、绝对工作目录、绝对的代理可执行文件与私有临时目录；预期出现名为 "Cursor ACP" 的新窗口，以参数 acp 运行该可执行文件，其终端处于原始无回显模式，并设置了面板选项 @corral_acp_binding。',
    },
    {
      en: 'Call Start with that transport and options carrying a UUID session id, an absolute workspace, either NewSession or a native session id, the store and a disclosure policy; expect initialize with protocolVersion 1, authenticate with methodId cursor_login, then session/new or session/load, and a state of Ready with reason handshake_ok.',
      zh: '以该传输调用 Start，选项中带 UUID 会话 id、绝对工作区、NewSession 或原生会话 id 之一、归档与披露策略；预期依次发送 protocolVersion 为 1 的 initialize、methodId 为 cursor_login 的 authenticate，再发送 session/new 或 session/load，状态为 Ready，原因为 handshake_ok。',
    },
    {
      en: 'Repeat a load against a peer that echoes a different sessionId; expect Start to fail, the state Terminated with reason startup_failed, and no session/new on the wire.',
      zh: '对一个回显不同 sessionId 的对端重复加载；预期 Start 失败，状态为 Terminated、原因为 startup_failed，线上没有任何 session/new。',
    },
    {
      en: 'Close the adapter and then the transport; expect the agent pane still alive with its original terminal settings and the private scratch directory removed.',
      zh: '先关闭适配器再关闭传输；预期代理面板仍然存活，终端设置恢复原样，私有临时目录已被删除。',
    },
  ],
  drives: [OpenStore, NewTmuxTransport, Start, NewClient],
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
  ],
} satisfies Scenario;
