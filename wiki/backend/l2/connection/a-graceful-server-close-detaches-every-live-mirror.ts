import parent from '@native/backend/l1/connection/only-a-paired-client-is-served';
import scenario from '@native/backend/e2e/e2e-connection-a-graceful-daemon-stop-detaches-every-mirror';
import t0 from '@repo/server/internal/api/close_drain_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A graceful server close detaches the output pipe of every live mirror on every connection',
    zh: '优雅关闭服务器时，拆除每条连接上每个在线镜像的输出管道',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The API server is closed gracefully (the daemon closes it after its listeners stop accepting) while one or more connections hold live subscriptions to tmux panes.

**State / Branches**
- A connection with live subscriptions: every subscription is torn down (its relay is cancelled and the pane's output pipe is detached). The connection itself is not closed by this step, unless it is waiting for a catalog result; such a connection is terminated.
- A connection with no subscriptions: nothing is detached.
- The background scan loop, the inventory sampler and the scoped workspace scanner are stopped before the drain, and an injected overlay capturer, if any, is stopped.
- Close is safe to call twice, and safe to run while a connection is tearing itself down: each subscription is released at most once.

**Boundary Rules**
- The drain runs over a snapshot of the tracked connections, taken under the tracker lock and processed outside it.
- Only graceful close is covered. After a SIGKILL nothing runs; the next subscribe to the same pane detaches any stale pipe before attaching its own (bridge behaviour, outside this contract).

**Expected Output / Refusal**
- One 80x24 pane running cat on an isolated tmux server, subscribed with 24 rows and 80 columns: before close, tmux \`display-message -p "#{pane_pipe}"\` prints 1; within 3 s after close it prints 0.
- The contract fails if \`#{pane_pipe}\` still prints 1 three seconds after close.

**Primary witness**: TestCloseDrainsSubscriptions (real tmux server, real WebSocket client, a positive control that the pipe was attached before close), GREEN in both ledger runs. Idempotence, the catalog-waiter termination and the order of the stop steps come from the code; no test asserts them.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 在一条或多条连接持有 tmux 面板的在线订阅时，优雅关闭 API 服务器（守护进程在监听器停止接受连接之后关闭它）。

**状态与分支**
- 有在线订阅的连接：每个订阅都被拆除（取消转发，拆除面板的输出管道）。这一步不关闭连接本身，除非该连接正在等待目录结果；这样的连接会被终结。
- 没有订阅的连接：没有东西需要拆除。
- 排空之前，后台扫描循环、清点采样器和按工作区的扫描器都会停止；如果注入了浮层抓屏器，也会被停止。
- Close 调用两次是安全的，与连接自身的拆除并发运行也是安全的：每个订阅最多释放一次。

**边界约束**
- 排空针对受跟踪连接的一份快照进行：快照在跟踪锁内取得，处理在锁外进行。
- 只覆盖优雅关闭。SIGKILL 之后什么都不会运行；下一次订阅同一面板时，会先拆除残留的管道再挂上自己的管道（bridge 的行为，不在本契约内）。

**预期输出与拒收条件**
- 隔离 tmux 服务器上一个运行 cat 的 80x24 面板，以 24 行 80 列订阅：关闭前 tmux \`display-message -p "#{pane_pipe}"\` 输出 1；关闭后 3 秒内输出 0。
- 关闭 3 秒后 \`#{pane_pipe}\` 仍输出 1，即违反本契约。

**主见证**：TestCloseDrainsSubscriptions（真实 tmux 服务器、真实 WebSocket 客户端，并有「关闭前管道已挂上」的正向对照），两次账本运行中均为绿。幂等性、等待目录结果的连接被终结以及各停止步骤的顺序来自代码，没有测试断言。`,
  },
  scripts: [t0],
} satisfies L2;
