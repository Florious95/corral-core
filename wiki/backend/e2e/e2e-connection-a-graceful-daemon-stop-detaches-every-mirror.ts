import paired from '@native/backend/l1/connection/only-a-paired-client-is-served';
import { NewServer } from '@repo/server/internal/api/server.go';
import { teardownSubscription } from '@repo/server/internal/api/ws_conn.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Stopping the API server gracefully detaches the output pipe of every pane a client was mirroring',
    zh: '优雅停止 API 服务器时，客户端正在镜像的每个面板的输出管道都被拆除',
  },
  text: {
    en: `Validates ${paired}.

**Executor**: a white-box journey in the api package, TestCloseDrainsSubscriptions, GREEN in both ledger runs. It runs a real tmux server on a scratch socket with one pane running cat, the real API handler on a local HTTP test server, and a real WebSocket client. No black-box script exists for this scenario.

**Code this scenario drives that no import can name**: the server's Close method and the per-connection drain it calls are methods, so they are named here. The per-subscription teardown is a plain function and is imported.

**What a pass requires**: while the client is subscribed, tmux reports \`#{pane_pipe}\` = 1 for the pane; within 3 s after the server is closed, tmux reports \`#{pane_pipe}\` = 0.

**What this track cannot prove**: the daemon's signal handling that calls Close at exit, a SIGKILL exit (where the bridge's detach-first subscribe heals the pipe on the next subscribe instead), and what the client sees on its socket after the drain. This journey checks only the pane side.`,
    zh: `验证 ${paired}。

**执行者**：api 包内的白盒旅程 TestCloseDrainsSubscriptions，两次账本运行中均为绿。它在临时 socket 上运行一个真实 tmux 服务器（一个运行 cat 的面板），在本地 HTTP 测试服务器上运行真实 API 处理器，并使用真实 WebSocket 客户端。本场景没有黑盒脚本。

**本场景驱动、但无法用导入表达的代码**：服务器的 Close 方法以及它调用的每连接排空都是方法，因此在这里写出名字；单个订阅的拆除是普通函数，已导入。

**通过条件**：客户端订阅期间，tmux 报告该面板的 \`#{pane_pipe}\` 为 1；服务器关闭后 3 秒内，tmux 报告 \`#{pane_pipe}\` 为 0。

**本轨道无法证明的内容**：守护进程退出时调用 Close 的信号处理；SIGKILL 退出（那时由 bridge 的「先拆后挂」订阅在下次订阅时修复管道）；排空之后客户端在连接上看到什么。本旅程只检查面板一侧。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server on a scratch socket with one 80x24 pane running cat, and start the API server with a catalog that holds only that pane.',
      zh: '在临时 socket 上启动隔离的 tmux 服务器，其中一个 80x24 的面板运行 cat；启动 API 服务器，其目录只包含这个面板。',
    },
    {
      en: 'Connect, authenticate with the token, subscribe to the pane with 24 rows and 80 columns, and read the first binary frame.',
      zh: '连接并用令牌认证，以 24 行 80 列订阅该面板，读取第一帧二进制消息。',
    },
    {
      en: 'Poll tmux display-message -p "#{pane_pipe}" for the pane until it prints 1 (positive control, at most 3 s).',
      zh: '对该面板轮询 tmux display-message -p "#{pane_pipe}"，直到输出 1（正向对照，最多 3 秒）。',
    },
    {
      en: 'Close the API server, then poll the same tmux format until it prints 0; the scenario fails if it still prints 1 after 3 s.',
      zh: '关闭 API 服务器，然后轮询同一个 tmux 格式，直到输出 0；3 秒后仍输出 1 则场景失败。',
    },
  ],
  drives: [NewServer, teardownSubscription],
} satisfies Scenario;
