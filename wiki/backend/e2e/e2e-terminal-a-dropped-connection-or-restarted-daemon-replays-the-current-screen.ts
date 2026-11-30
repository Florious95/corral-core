import opening from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import play0 from '@repo/e2e/harness/layer3_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { teardownSubscription } from '@repo/server/internal/api/ws_conn.go';
import { nextReflowEpoch, observeReflowEpoch } from '@repo/server/internal/api/reflow_gate.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'After a dropped connection or a daemon restart, reconnecting and subscribing again replays the current screen and input works again',
    zh: '连接断开或守护进程重启后，重新连接并再次订阅即重放当前屏幕，输入恢复可用',
  },
  text: {
    en: `Tentative: its only black-box driver does not build at f41ed2682, and no white-box journey reconnects on a new connection after an abrupt drop or a daemon restart. Validates ${opening}.

**Executor**: the black-box harness, TestLayer3Aging with subtests daemon_restart_aging and connection_drop_aging (20 rounds each), against the daemon binary built from the pinned commit and two isolated tmux panes. RED in the witness ledger: the harness module fails to compile. History is not proof: no pass of this driver exists in this lineage.

**Partial white-box evidence (GREEN in both runs)**: TestIncident13839ResubscribeMustDeliverNewPTYOutput unsubscribes and subscribes again on the same connection after a resize and then receives new output as deltas; TestAbnormalTeardownRestoresPaneGeometry closes the client without a close handshake and sees the subscription torn down (pane back to 80x24); TestCloseDrainsSubscriptions closes the server and sees the pipe detached (\`#{pane_pipe}\` 0). None of them reconnects on a new connection.

**What a pass requires**: after every restart or drop the new connection's listing still holds both workspaces with seq ≥ 1, the subscribe answer is a non-empty snapshot for the same ref, and an input is acknowledged ok while its marker shows up in the stream.

**What this track cannot prove**: phone-side state (the App is not in the loop), real network changes such as Wi-Fi to cellular, that the two snapshots are byte-identical (the harness only logs a difference), and command execution: the harness sends the text \`echo <marker>\` without Enter, which under passthrough input only drafts the command, so the marker it waits for is the draft echo.

**Code this scenario drives that no import can name** (methods): the connection's read loop, teardown, subscribe and unsubscribe handlers, and the server's close drain.`,
    zh: `待定：唯一的黑盒驱动在 f41ed2682 上无法编译，也没有任何白盒旅程在异常断开或守护进程重启后用新连接重连。验证 ${opening}。

**执行者**：黑盒夹具 TestLayer3Aging，子用例 daemon_restart_aging 与 connection_drop_aging（各 20 轮），对象是由固定提交构建的守护进程二进制和两个隔离的 tmux 面板。见证账本中为红：夹具模块编译失败。历史不是证明：本谱系中没有该驱动通过的记录。

**部分白盒证据（两次运行均为绿）**：TestIncident13839ResubscribeMustDeliverNewPTYOutput 在一次 resize 之后于同一连接上退订再订阅，随后以增量收到新输出；TestAbnormalTeardownRestoresPaneGeometry 不做关闭握手直接关客户端，观察到订阅被拆除（面板回到 80x24）；TestCloseDrainsSubscriptions 关闭服务端，观察到管道被卸下（\`#{pane_pipe}\` 为 0）。它们都没有用新连接重连。

**通过条件**：每次重启或断开之后，新连接的列表仍含两个工作区且 seq ≥ 1，subscribe 的答复是同一 ref 的非空快照，一次输入得到 ok 回执且其标记出现在流中。

**本轨道无法证明的内容**：手机端状态（App 不在回路中）、Wi-Fi 切蜂窝这类真实网络变化、两次快照是否逐字节相同（夹具只记录差异），以及命令是否被执行：夹具发送不带回车的文本 \`echo <marker>\`，在直通输入下这只会把命令打成草稿，它等到的标记是草稿回显。

**本场景驱动、但无法用导入表达的代码**（方法）：连接的读循环、拆除、订阅与退订处理器，以及服务端关闭时的排空。`,
  },
  steps: [
    {
      en: 'Start two isolated tmux panes under two scratch working directories and the daemon built from the pinned commit; list and pick the session ref under the second directory.',
      zh: '在两个临时工作目录下启动两个隔离的 tmux 面板，并启动由固定提交构建的守护进程；发送列表请求，选出第二个目录下的会话 ref。',
    },
    {
      en: 'Stop the daemon and start it again with the same token; reconnect, authenticate and list: both workspaces are present and seq is at least 1.',
      zh: '停止守护进程，再用同一令牌启动；重新连接、认证并列表：两个工作区都在，seq 至少为 1。',
    },
    {
      en: 'Subscribe to the ref at 80x24: a non-empty snapshot for that ref arrives; send the input text "echo E2E_AGE_R<n>": the input_ack is ok and the marker appears in the stream.',
      zh: '以 80x24 订阅该 ref：收到该 ref 的非空快照；发送输入文本 "echo E2E_AGE_R<n>"：input_ack 为 ok，标记出现在流中。',
    },
    {
      en: 'Connect, subscribe and read the snapshot, then close the connection without a close handshake; reconnect and subscribe again: a non-empty snapshot arrives and an input round trip succeeds.',
      zh: '连接、订阅并读取快照，然后不做关闭握手直接断开；重新连接并再次订阅：收到非空快照，一次输入往返成功。',
    },
    {
      en: 'Repeat each loop 20 times; on any failed round copy daemon.log into the artifacts directory.',
      zh: '每个循环重复 20 次；任何一轮失败都把 daemon.log 复制到产物目录。',
    },
  ],
  script: play0,
  drives: [run, NewServer, teardownSubscription, nextReflowEpoch, observeReflowEpoch],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [14, 15] },
    { file: 'wiki/sources/2026-08-09-stateless-client.md', lines: [13, 14] },
  ],
} satisfies Scenario;
