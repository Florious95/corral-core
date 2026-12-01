import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-a-dropped-connection-or-restarted-daemon-replays-the-current-screen';
import t0 from '@repo/server/internal/bridge/restart_pipe_test.go';
import t1 from '@repo/server/internal/api/fanout_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-displaced-or-crash-left-pipe-ends-the-stream-visibly-and-the-next-subscribe-reattaches.md',
  title: {
    en: 'A pipe cut from outside ends every stream with a visible error, and the next subscribe clears any leftover pipe and attaches again within a bounded wait',
    zh: '从外部被切断的管道以可见错误结束所有流；下一次订阅会清除任何残留管道，并在有限等待内重新挂上',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The pane's pipe stops delivering: someone ran a bare \`pipe-pane -t <pane>\`, the pane died, or the FIFO read failed.
- A subscribe arrives when no pipe is attached or the previous one died, including when a killed daemon's \`cat\` is still attached to the pane.

**State / Branches**
- The FIFO read reaches end of file or fails: the pipe is marked dead and every subscriber's data channel is closed without a loss cause (subscribers stay registered until they detach).
- The WebSocket relay sees its data channel close without a loss cause while the subscription is still wanted: it sends \`error\` with code \`session_not_found\` and reason \`mirror closed: pipe displaced or pane gone\`. A voluntary unsubscribe or a connection close cancels first and stays silent.
- Attach (first subscriber, or first after death): close the old reader and remove the old FIFO; wait at most 4 s for the old generation's reader to finish, else fail with \`bridge: previous pipe fanout stuck\`; create a new FIFO; run a bare \`pipe-pane -t <pane>\` to drop whatever pipe is attached; run \`pipe-pane -o -t <pane> "cat >> '<fifo>'"\`; open the FIFO for reading.
- No writer connects to the FIFO within 3 s: undo (\`pipe-pane -t <pane>\`, FIFO removed) and fail with \`bridge: fifo <path>: no writer connected within 3s\`.
- FIFO creation fails: \`bridge: create fifo <path>: …\`. The \`pipe-pane -o\` call times out: \`tmux: command timed out\`; other tmux failures use the bridge error classes.

**Boundary Rules**
- The FIFO open wait is bounded by 3 s, so a subscribe whose pipe never gets a writer fails instead of blocking, and teardown stays reachable.
- Every attach uses a fresh FIFO path.
- The pre-attach removal runs only on an attach, never while live subscribers share a healthy pipe. It does not check who owns the pipe it removes.

**Expected Output / Refusal**
- With a stale \`pipe-pane -o\` \`cat\` already holding another FIFO on the pane (\`#{pane_pipe}\` = 1), a subscribe succeeds and an injected marker arrives on the new stream.
- After such a subscribe, detaching closes the data channel within 3 s.
- Opening a FIFO that never gets a writer fails within 4 s with an error containing \`no writer\`.
- On a subscribed WebSocket client, an external bare \`pipe-pane -t <pane>\` yields an \`error\` frame with a non-empty reason before the connection ends.

**Primary witness**: TestSubscribeRecoversAfterCrashedPipe, TestSubscribeTeardownNotBlockedAfterCrashedPipe and TestOpenFIFOTimesOut (restart_pipe_test.go), and TestFanoutDisplacedSendsError (api fanout_test.go), all GREEN in both ledger runs. No case covers the "previous pipe fanout stuck" branch.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 面板的管道停止输出：有人执行了无参 \`pipe-pane -t <pane>\`、面板死亡，或 FIFO 读取失败。
- 在没有挂管道或上一条管道已死亡时到来的订阅，包括被杀守护进程的 \`cat\` 仍挂在面板上的情形。

**状态与分支**
- FIFO 读到文件结束或读取失败：管道被标记为死亡，每个订阅者的数据通道被关闭，不带丢失原因（订阅者在解除订阅前仍保持登记）。
- WebSocket 中继在订阅仍有效时看到数据通道关闭且没有丢失原因：发送 \`error\`，code 为 \`session_not_found\`，reason 为 \`mirror closed: pipe displaced or pane gone\`。主动退订或连接关闭会先取消，因此保持静默。
- 挂载（第一个订阅者，或死亡后的第一个）：关闭旧读端并删除旧 FIFO；至多等待 4 秒让旧一代读端结束，否则以 \`bridge: previous pipe fanout stuck\` 失败；创建新 FIFO；执行无参 \`pipe-pane -t <pane>\` 去掉已挂的任何管道；执行 \`pipe-pane -o -t <pane> "cat >> '<fifo>'"\`；以读方式打开 FIFO。
- 3 秒内没有写端连上 FIFO：回滚（\`pipe-pane -t <pane>\`，删除 FIFO），以 \`bridge: fifo <path>: no writer connected within 3s\` 失败。
- 创建 FIFO 失败：\`bridge: create fifo <path>: …\`。\`pipe-pane -o\` 调用超时：\`tmux: command timed out\`；其他 tmux 失败沿用桥接错误分类。

**边界约束**
- 打开 FIFO 的等待以 3 秒为上限，因此一条永远等不到写端的订阅会失败而不是阻塞，拆除始终可达。
- 每次挂载都使用新的 FIFO 路径。
- 挂载前的清除只在挂载时执行，绝不在存活订阅者共享健康管道时执行。它不检查被清除的管道归谁所有。

**预期输出与拒收条件**
- 面板上已有一个持有另一个 FIFO 的残留 \`pipe-pane -o\` \`cat\`（\`#{pane_pipe}\` = 1）时，订阅成功，注入的标记出现在新流中。
- 这样订阅之后，解除订阅会在 3 秒内关闭数据通道。
- 打开一个永远没有写端的 FIFO，在 4 秒内失败，错误中含 \`no writer\`。
- 对已订阅的 WebSocket 客户端，外部执行无参 \`pipe-pane -t <pane>\` 后，客户端在连接结束前收到 reason 非空的 \`error\` 帧。

**主见证**：TestSubscribeRecoversAfterCrashedPipe、TestSubscribeTeardownNotBlockedAfterCrashedPipe 与 TestOpenFIFOTimesOut（restart_pipe_test.go），以及 TestFanoutDisplacedSendsError（api 的 fanout_test.go），两次账本运行均为绿。没有用例覆盖"previous pipe fanout stuck"分支。`,
  },
  scripts: [t0, t1],
} satisfies L2;
