import opening from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { getSharedPipe, openFIFO } from '@repo/server/internal/bridge/stream.go';
import { parseCapturedPane } from '@repo/server/internal/bridge/capture_state.go';
import { snapshotFromCapture, mouseModePrefix } from '@repo/server/internal/api/ws_handler.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Two phones open the same agent: each sees the current screen first, both receive every change, and one leaving does not cut the other',
    zh: '两部手机打开同一个 agent：各自先看到当前屏幕，都收到每一处变化，其中一部离开不会切断另一部',
  },
  text: {
    en: `Validates ${opening}.

**Executor**: white-box journeys inside the server module: an isolated tmux server with a \`cat\` pane, the real API server on an in-process HTTP listener, and one or two real WebSocket clients; the discoverer is fixed to the one isolated pane. No phone and no built daemon binary are involved.

**Drivers that run**: TestFanoutTwoSubscribersStillReceiveAPI and TestFanoutFirstDisconnectDoesNotKickSecondAPI (server/internal/api/fanout_test.go) and TestSubscribeSnapshotThenDelta (server/internal/api/api_tmux_test.go), all GREEN in both ledger runs. They are white-box journeys, so none of them can be this scenario's script; no root e2e script drives two clients at f41ed2682.

**What a pass requires**: each client's first binary frame for the ref is a snapshot (kind 1), and the single-client journey checks that it ends in a cursor-position escape; text typed by one client and submitted with a bare Enter appears in the delta frames of both clients; after the first client's connection closes, the second client's own input still echoes in its mirror. That both clients share one tmux pipe (\`#{pane_pipe}\` = 1) is checked only by the bridge unit witness.

**Code this scenario drives that no import can name**: the WebSocket connection's subscribe handler and per-subscription relay, the pane's one-group capture and subscribe-with-loss methods, and the shared pipe's fan-out loop and owner-checked teardown.

**What this track cannot prove**: rendering on a real phone, two real network links, a phone that stops reading (the slow-link scenario covers it), and the redraws of a real agent CLI.`,
    zh: `验证 ${opening}。

**执行者**：服务端模块内的白盒旅程：一个隔离的 tmux 服务器（面板运行 \`cat\`）、跑在进程内 HTTP 监听上的真实 API 服务器、一到两个真实 WebSocket 客户端；发现器固定为这一个隔离面板。不涉及手机，也不涉及构建出的守护进程二进制。

**实际运行的驱动**：TestFanoutTwoSubscribersStillReceiveAPI 与 TestFanoutFirstDisconnectDoesNotKickSecondAPI（server/internal/api/fanout_test.go）以及 TestSubscribeSnapshotThenDelta（server/internal/api/api_tmux_test.go），两次账本运行均为绿。它们是白盒旅程，不能作为本场景的脚本；f41ed2682 上没有任何根目录 e2e 脚本驱动两个客户端。

**通过条件**：每个客户端针对该引用收到的第一个二进制帧都是快照（kind 1），单客户端旅程还检查它以光标定位序列结尾；一个客户端键入并以裸回车提交的文本出现在两个客户端的增量帧中；第一个客户端断开后，第二个客户端自己的输入仍回显在它的镜像里。两个客户端共用一条 tmux 管道（\`#{pane_pipe}\` = 1）只由桥接层单元见证检查。

**本场景驱动、但无法用导入命名的代码**：WebSocket 连接的订阅处理与逐订阅中继、面板的单组采集与带丢失信号的订阅方法、共享管道的扇出循环与带归属检查的拆除。

**本轨道无法证明的内容**：真实手机上的渲染、两条真实网络链路、停止读取的手机（由慢链路场景覆盖），以及真实 agent CLI 的重画。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with one 80x24 session running cat, wire the API server to that pane, and connect and authenticate two WebSocket clients A and B.',
      zh: '启动一个隔离的 tmux 服务器，其中一个 80x24 会话运行 cat；把 API 服务器接到该面板，连接并认证两个 WebSocket 客户端 A 与 B。',
    },
    {
      en: 'A subscribes to the pane ref at 80 columns by 24 rows; expect its first binary frame to be a snapshot (kind 1) for that ref, ending in a cursor-position escape.',
      zh: 'A 以 80 列 24 行订阅该面板引用；预期它的第一个二进制帧是该引用的快照（kind 1），以光标定位序列结尾。',
    },
    {
      en: 'B subscribes to the same ref; expect its first binary frame to be a snapshot as well.',
      zh: 'B 订阅同一个引用；预期它的第一个二进制帧同样是快照。',
    },
    {
      en: 'A sends a text input carrying a marker, then an empty text (a bare Enter); expect the marker in the delta frames of both A and B.',
      zh: 'A 发送一条带标记的文本输入，再发送一条空文本（裸回车）；预期 A 与 B 的增量帧中都出现该标记。',
    },
    {
      en: "Close A's connection; B sends another marker and a bare Enter; expect that marker in B's delta frames.",
      zh: '关闭 A 的连接；B 发送另一个标记和一个裸回车；预期该标记出现在 B 的增量帧中。',
    },
  ],
  drives: [run, NewPane, getSharedPipe, openFIFO, parseCapturedPane, snapshotFromCapture, mouseModePrefix],
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [11, 12] },
  ],
} satisfies Scenario;
