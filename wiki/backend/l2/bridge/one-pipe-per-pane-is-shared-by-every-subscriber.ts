import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-bridge-two-phones-mirror-one-agent-and-each-keeps-its-own-stream';
import t0 from '@repo/server/internal/bridge/fanout_test.go';
import t1 from '@repo/server/internal/api/fanout_test.go';
import t2 from '@repo/server/internal/bridge/bridge_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "One pipe-pane per pane feeds every subscriber in the daemon, and a subscriber leaving never cuts the others' stream",
    zh: '每个面板只有一条 pipe-pane，供守护进程内的所有订阅者共享；某个订阅者离开绝不切断其他订阅者的流',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A subscribe on a pane, through any handle for the same socket and pane id (handles are rebuilt on every catalog scan), joins one daemon-wide table entry keyed by socket + pane id.
- The first live subscriber, or the first one after the previous pipe died, creates the FIFO \`<TMPDIR>/agentmirror-<pid>-<seq>-<pane id with every non-alphanumeric character as _>.fifo\` with mode \`0600\` and runs \`pipe-pane -o -t <pane> "cat >> '<fifo>'"\` (the path single-quoted for \`/bin/sh\`).
- Each subscriber gets its own data channel and a detach function.

**State / Branches**
- A later subscriber while the pipe is live reuses it: no new FIFO, no pipe-pane call.
- Each read from the FIFO (buffer 65536 bytes) is copied as one chunk to every open subscriber, in read order.
- A detach removes only its own subscriber. Calling the same detach again does nothing.
- The last detach tears the pipe down: \`pipe-pane -t <pane>\` (only when this generation still owns the FIFO and the pipe is still alive), close the reader, remove the FIFO, then drop the table entry if nobody joined meanwhile.

**Boundary Rules**
- At most one pipe-pane per pane: with two subscribers tmux reports \`#{pane_pipe}\` = 1.
- A pipe that already died, or was replaced by a newer generation, is never detached by teardown.
- Every subscriber sees the bytes in the order tmux wrote them.
- A slow subscriber's queue limit and the dead-pipe path are separate contracts (overflow; broken mirror).

**Expected Output / Refusal**
- Two subscribers on a \`cat\` pane both receive an injected marker; after the first detaches, the second still receives the next marker.
- Subscribing twice and detaching both returns without error.
- At the WebSocket layer, two clients subscribed to one ref: the second client's first binary frame is a snapshot (kind 1); text typed by the first client and submitted with a bare Enter appears in both mirrors; after the first client's connection is closed, input from the second client still echoes in its own mirror.

**Primary witness**: TestFanoutTwoSubscribersStillReceive, TestFanoutFirstDetachDoesNotKickSecond and TestFanoutSinglePipeAfterTwoSubscribers (bridge fanout_test.go); TestFanoutTwoSubscribersStillReceiveAPI and TestFanoutFirstDisconnectDoesNotKickSecondAPI (api fanout_test.go); TestInjectEchoAppearsInStream and TestSubscribeIdempotent (bridge_test.go). All GREEN in both ledger runs. TestSubscribeIdempotent asserts only that the calls return without error.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 对某个面板的订阅，无论通过哪个指向同一 socket 与面板 id 的句柄（句柄在每次目录扫描时重建），都加入守护进程范围内以 socket + 面板 id 为键的同一表项。
- 第一个存活订阅者（或上一条管道死亡后的第一个订阅者）创建 FIFO \`<TMPDIR>/agentmirror-<pid>-<seq>-<面板 id，非字母数字字符替换为 _>.fifo\`，权限 \`0600\`，并执行 \`pipe-pane -o -t <pane> "cat >> '<fifo>'"\`（路径按 \`/bin/sh\` 单引号转义）。
- 每个订阅者得到自己的数据通道与一个解除订阅函数。

**状态与分支**
- 管道存活期间的后续订阅者复用它：不新建 FIFO，不调用 pipe-pane。
- 每次从 FIFO 读到的数据（缓冲 65536 字节）作为一个块，按读取顺序复制给每个未关闭的订阅者。
- 解除订阅只移除自己。再次调用同一个解除函数不产生任何效果。
- 最后一个解除订阅时拆除管道：执行 \`pipe-pane -t <pane>\`（仅当本代仍持有该 FIFO 且管道仍存活），关闭读端，删除 FIFO；若期间无人加入，再删除表项。

**边界约束**
- 每个面板至多一条 pipe-pane：两个订阅者时 tmux 报告 \`#{pane_pipe}\` = 1。
- 已经死亡或已被更新一代取代的管道，拆除时绝不去解除它。
- 每个订阅者看到的字节顺序与 tmux 写入顺序一致。
- 慢订阅者的队列上限与管道死亡路径是另外的契约（溢出；镜像中断）。

**预期输出与拒收条件**
- \`cat\` 面板上的两个订阅者都收到注入的标记；第一个解除订阅后，第二个仍收到下一个标记。
- 订阅两次再解除两次，均无错误返回。
- 在 WebSocket 层，两个客户端订阅同一个引用：第二个客户端的第一个二进制帧是快照（kind 1）；第一个客户端键入并以裸回车提交的文本出现在两边的镜像中；第一个客户端的连接关闭后，第二个客户端的输入仍回显在它自己的镜像里。

**主见证**：TestFanoutTwoSubscribersStillReceive、TestFanoutFirstDetachDoesNotKickSecond 与 TestFanoutSinglePipeAfterTwoSubscribers（bridge 的 fanout_test.go）；TestFanoutTwoSubscribersStillReceiveAPI 与 TestFanoutFirstDisconnectDoesNotKickSecondAPI（api 的 fanout_test.go）；TestInjectEchoAppearsInStream 与 TestSubscribeIdempotent（bridge_test.go）。两次账本运行均为绿。TestSubscribeIdempotent 只断言调用无错误返回。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
