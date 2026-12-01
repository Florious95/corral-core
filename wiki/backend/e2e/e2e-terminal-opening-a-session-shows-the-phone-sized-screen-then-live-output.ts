import opening from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import redraw from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { snapshotFromCapture, mouseModePrefix, validateCapturedGeometry } from '@repo/server/internal/api/ws_handler.go';
import { newReflowGate } from '@repo/server/internal/api/reflow_gate.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { parseCapturedPane } from '@repo/server/internal/bridge/capture_state.go';
import { subscribe } from '@repo/server/internal/bridge/stream.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Opening a session on the phone shows the CLI already redrawn at phone size, then its live output',
    zh: '在手机上打开会话，先看到已按手机尺寸重画好的 CLI，随后看到它的实时输出',
  },
  text: {
    en: `Validates ${opening} and ${redraw}.

**Executor**: two tracks.
- White-box journeys in the api package, each with a real isolated tmux server, the real API server behind an httptest listener and a real WebSocket client: TestSubscribeSnapshotThenDelta, TestSubscribeSnapshotPrefixesActiveMouseMode, TestInitialSubscribeReflowBarrier, TestInitialReflowTwoStageFirstFrame and TestInitialSubscribeSmallSynchronizedReflowAvoidsBudget, all GREEN in both ledger runs. A white-box journey cannot be a scenario script, so they are named here; they are the drivers that make this scenario a requirement.
- The black-box harness (the daemon binary built from the pinned commit, isolated tmux, a WebSocket client), subtests subscribe_first_frame and input_echo_ack of TestLayer1. RED at f41ed2682: the harness module does not compile.

**What a pass requires**: the first binary frame after subscribe is a snapshot (kind 1) for the subscribed ref; the pane has been resized to the requested columns and rows and the CLI's redraw has finished before the capture; the snapshot equals the pane's \`capture-pane -e\` content with trailing line breaks removed, starts with the mouse-tracking modes the pane has on, and ends with a cursor-position escape matching the pane's real cursor; text typed afterwards reaches the phone as delta frames (kind 2), and none of the drained redraw bytes do.

**What this track cannot prove**: the 200 ms first-frame target on a real phone and network (the black-box subtest that measures it does not build; the white-box bounds are 400 ms on loopback), how the phone's terminal engine renders the bytes, and behaviour with a real agent CLI (the sources are \`cat\`, \`bash\` and small Python redraw programs).

**Code this scenario drives that no import can name** (methods): the connection's subscribe handler, relay and reflow publisher, the reflow gate's route, wait and capture-and-publish steps, and the bridge pane's capture, resize and pipe subscription.`,
    zh: `验证 ${opening} 与 ${redraw}。

**执行者**：两条轨道。
- api 包中的白盒旅程，每个都用真实的隔离 tmux 服务器、挂在 httptest 监听上的真实 API 服务器和真实的 WebSocket 客户端：TestSubscribeSnapshotThenDelta、TestSubscribeSnapshotPrefixesActiveMouseMode、TestInitialSubscribeReflowBarrier、TestInitialReflowTwoStageFirstFrame 与 TestInitialSubscribeSmallSynchronizedReflowAvoidsBudget，两次账本运行均为绿。白盒旅程不能作为场景脚本，因此在此列名；正是它们让本场景成为 requirement。
- 黑盒夹具（由固定提交构建的守护进程二进制、隔离 tmux、WebSocket 客户端），TestLayer1 的子用例 subscribe_first_frame 与 input_echo_ack。在 f41ed2682 上为红：夹具模块无法编译。

**通过条件**：subscribe 之后的第一帧二进制是该 ref 的快照（kind 1）；截图之前面板已被改为请求的列行数，CLI 的重画也已完成；快照等于面板的 \`capture-pane -e\` 内容去掉结尾换行，以面板当前开启的鼠标跟踪模式开头，以与面板真实游标一致的游标定位序列结尾；之后打的字以增量帧（kind 2）到达手机，被排空的重画字节一个也不到达。

**本轨道无法证明的内容**：真实手机与网络上的 200 ms 首帧目标（测它的黑盒子用例无法编译；白盒界限是回环上的 400 ms）、手机终端引擎如何渲染这些字节，以及真实 agent CLI 下的表现（源程序是 \`cat\`、\`bash\` 和小型 Python 重画程序）。

**本场景驱动、但无法用导入表达的代码**（方法）：连接的订阅处理器、中继与重排发布器，重排闸门的路由、等待与截图发布步骤，以及桥接面板的截图、改尺寸与管道订阅。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with an 80x24 pane running a program that, on SIGWINCH, writes more than 2 MiB of redraw bytes and then a final marker line.',
      zh: '启动一个隔离的 tmux 服务器，其 80x24 面板运行一个程序：收到 SIGWINCH 时写出超过 2 MiB 的重画字节，然后写一行最终标记。',
    },
    {
      en: 'Start the API server wired to that one pane, connect a WebSocket client and authenticate with the token.',
      zh: '启动只接到这一个面板的 API 服务器，连接 WebSocket 客户端并用令牌认证。',
    },
    {
      en: 'Send subscribe with rows 42 and cols 46. Expect the pane to report 46x42 and the first binary frame to be a snapshot that contains the final marker, while fewer than 150 KiB in total cross the wire.',
      zh: '发送 rows 42、cols 46 的 subscribe。预期面板报告 46x42，第一帧二进制是包含最终标记的快照，且线上总量少于 150 KiB。',
    },
    {
      en: 'Compare the snapshot with capture-pane -e and the pane cursor: the bodies are equal after trimming trailing line breaks, and the snapshot ends with ESC[row;colH, 1-based.',
      zh: '把快照与 capture-pane -e 和面板游标对比：去掉结尾换行后正文相同，快照以 1 起始的 ESC[行;列H 结尾。',
    },
    {
      en: 'Type a marker with an input frame, then submit it with an empty input frame; expect the marker in delta frames for the same ref.',
      zh: '用一个 input 帧打出标记，再用一个空 input 帧提交；预期同一 ref 的增量帧中出现该标记。',
    },
  ],
  script: play0,
  drives: [run, NewServer, snapshotFromCapture, mouseModePrefix, validateCapturedGeometry, newReflowGate, NewPane, parseCapturedPane, subscribe],
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [11, 12] },
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [15, 16] },
  ],
} satisfies Scenario;
