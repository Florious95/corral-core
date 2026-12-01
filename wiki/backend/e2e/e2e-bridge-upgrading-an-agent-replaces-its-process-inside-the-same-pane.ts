import agents from '@native/backend/l1/agents/agents-are-created-and-closed-from-the-phone';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { ReplacePaneProcess, RememberManagedCWD } from '@repo/server/internal/bridge/replace_pane.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'Upgrading a managed agent from the phone replaces its process inside the same tmux pane, and a failed upgrade leaves the pane visible',
    zh: '从手机升级托管 agent 时在同一个 tmux 面板内替换其进程，升级失败时面板保持可见',
  },
  text: {
    en: `Tentative: no driver at f41ed2682 runs this journey, at any layer. Validates ${agents}.

**Executor**: none exists. A future driver would need a real daemon, an isolated tmux server and a managed worker process that reports its session identity over its control socket.

**Driver**: none. No test in the bridge or API packages calls the in-place replacement or the saved-directory option (bounded search), and the conversation-mode upgrade handler that uses them has no test either.

**What a pass would require**: after the upgrade, the pane id, socket and working directory are unchanged and the new worker runs in the same pane; the old process had fully exited (pane dead, process gone, old IPC socket removed) before the new one was started; when the old worker does not exit within 8 s the request fails and the pane stays in place, never deleted.

**Code this scenario drives that no import can name**: the WebSocket conversation-mode upgrade handler.

**What this track cannot prove**: nothing is proven by this track at f41ed2682.`,
    zh: `待定：f41ed2682 上没有任何层次的驱动运行这一旅程。验证 ${agents}。

**执行者**：不存在。将来的驱动需要真实守护进程、隔离的 tmux 服务器，以及能通过控制 socket 报告会话身份的托管工作进程。

**驱动**：无。bridge 与 api 包的测试中（有界检索）没有用例调用原地替换或保存目录选项，使用它们的会话模式升级处理也没有测试。

**通过所需的条件**：升级后面板 id、socket 与工作目录不变，新工作进程在同一面板中运行；启动新进程之前旧进程已彻底退出（面板已死、进程不存在、旧 IPC socket 已删除）；旧工作进程 8 秒内未退出时请求失败，面板留在原处，绝不被删除。

**本场景驱动、但无法用导入命名的代码**：WebSocket 的会话模式升级处理。

**本轨道无法证明的内容**：在 f41ed2682 上本轨道什么也证明不了。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with a managed worker pane and the daemon wired to it; record the pane id, socket and working directory.',
      zh: '启动隔离的 tmux 服务器，其中有一个托管工作进程面板，并把守护进程接到它；记录面板 id、socket 与工作目录。',
    },
    {
      en: 'Request the upgrade from a WebSocket client; expect the pane to show the new worker under the same pane id, socket and working directory, and remain-on-exit restored to its original value.',
      zh: '从 WebSocket 客户端请求升级；预期面板以相同的面板 id、socket 与工作目录显示新工作进程，remain-on-exit 恢复为原值。',
    },
    {
      en: 'Repeat with a worker that ignores SIGTERM; expect the upgrade to fail after about 8 s and the pane to stay in place.',
      zh: '换一个忽略 SIGTERM 的工作进程重复上述操作；预期约 8 秒后升级失败，面板留在原处。',
    },
  ],
  drives: [run, ReplacePaneProcess, RememberManagedCWD],
} satisfies Scenario;
