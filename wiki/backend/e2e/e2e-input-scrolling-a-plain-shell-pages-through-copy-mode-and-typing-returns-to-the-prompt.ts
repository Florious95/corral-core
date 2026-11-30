import injected from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { runTmux } from '@repo/server/internal/bridge/tmux.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Scrolling a plain shell from the phone pages through tmux copy-mode with a fresh screen per notch, and typing returns the phone to the live prompt',
    zh: '在手机上滚动普通 shell 时通过 tmux copy-mode 翻页，每一格都推送新屏幕；一旦打字，手机回到实时提示行',
  },
  text: {
    en: `Validates ${injected}.

**Executor**: white-box journeys inside the server module: an isolated tmux server whose 40x10 pane printed 160 numbered rows (or runs \`sh\`), the real API server on an in-process HTTP listener, and a real WebSocket client. The expected bytes are captured independently from tmux's own copy-mode coordinates.

**Drivers that run**: TestScrollWheelPushesExactCopyModeWindow, TestScrollWheelDownRestoresNormalScreen and TestInputExitCopyModePushesNormalScreen (server/internal/api/scroll_visible_window_red_test.go) and TestScrollWheelEntersCopyModeAndInputExitsIt and TestScrollWheelUnsubscribedReturnsError (server/internal/api/scroll_api_test.go), all GREEN in both ledger runs. No root e2e script drives the scroll wheel at f41ed2682.

**What a pass requires**: each upward notch on a pane without mouse tracking yields a snapshot (kind 1) byte-equal to tmux's visible copy-mode window plus a cursor-position escape at the copy cursor, preceded on the first notch by \`pane_mode_changed\` with \`in_copy_mode\` true; scrolling down past the bottom leaves copy-mode and yields the normal screen; a text input sent while in copy-mode leaves copy-mode, sends \`pane_mode_changed\` with \`in_copy_mode\` false and the normal screen; a scroll on a ref the client has not subscribed gets \`error\` with code \`session_not_found\`.

**Code this scenario drives that no import can name**: the WebSocket scroll-wheel and input handlers and their scroll-snapshot step, and the pane's scroll, mode, exit-copy-mode and viewport-capture methods.

**What this track cannot prove**: scrolling inside a real Claude Code pane (the mouse-tracking branch is proven at unit level with \`vim\` and a fake tmux), the phone's indicator for copy-mode, and the feel of the gesture over a real link.`,
    zh: `验证 ${injected}。

**执行者**：服务端模块内的白盒旅程：一个隔离的 tmux 服务器（40x10 的面板已输出 160 行编号内容，或运行 \`sh\`）、跑在进程内 HTTP 监听上的真实 API 服务器、真实 WebSocket 客户端。预期字节按 tmux 自己的 copy-mode 坐标独立截取。

**实际运行的驱动**：TestScrollWheelPushesExactCopyModeWindow、TestScrollWheelDownRestoresNormalScreen 与 TestInputExitCopyModePushesNormalScreen（server/internal/api/scroll_visible_window_red_test.go），以及 TestScrollWheelEntersCopyModeAndInputExitsIt 与 TestScrollWheelUnsubscribedReturnsError（server/internal/api/scroll_api_test.go），两次账本运行均为绿。f41ed2682 上没有任何根目录 e2e 脚本驱动滚轮。

**通过条件**：在没有鼠标跟踪的面板上，每向上一格都得到一个快照（kind 1），其字节等于 tmux 当前可见的 copy-mode 窗口加上位于 copy 光标处的光标定位序列；第一格之前先收到 \`in_copy_mode\` 为真的 \`pane_mode_changed\`；向下滚过底部时退出 copy-mode 并得到正常屏幕；处于 copy-mode 时发送文本输入会退出 copy-mode，发出 \`in_copy_mode\` 为假的 \`pane_mode_changed\` 与正常屏幕；对未订阅的引用滚动得到 code 为 \`session_not_found\` 的 \`error\`。

**本场景驱动、但无法用导入命名的代码**：WebSocket 的滚轮与输入处理及其滚动快照步骤，以及面板的滚动、模式查询、退出 copy-mode 与视口截取方法。

**本轨道无法证明的内容**：在真实 Claude Code 面板内的滚动（鼠标跟踪分支只在单元层用 \`vim\` 与伪 tmux 证明）、手机上的 copy-mode 指示器，以及真实链路上的手势手感。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with a pane that prints 160 numbered rows and then waits, wire the API server to it, and subscribe a WebSocket client at 40 columns by 10 rows.',
      zh: '启动隔离的 tmux 服务器，其中一个面板输出 160 行编号内容后等待；把 API 服务器接到它，并让 WebSocket 客户端以 40 列 10 行订阅。',
    },
    {
      en: 'Send scroll_wheel with delta -1, then -3; after each, expect a snapshot equal to tmux capture-pane -e -p -S -<scroll_position> -E <9-scroll_position> followed by ESC[<copy_cursor_y+1>;<copy_cursor_x+1>H.',
      zh: '发送 delta 为 -1 的 scroll_wheel，再发送 -3；每次之后预期收到的快照等于 tmux capture-pane -e -p -S -<scroll_position> -E <9-scroll_position> 的结果，后接 ESC[<copy_cursor_y+1>;<copy_cursor_x+1>H。',
    },
    {
      en: 'With the pane five rows up in copy-mode, send scroll_wheel with delta 100; expect the pane to leave copy-mode and the snapshot to equal the normal screen with the normal cursor.',
      zh: '在面板处于 copy-mode 且上翻五行时，发送 delta 为 100 的 scroll_wheel；预期面板退出 copy-mode，快照等于正常屏幕与正常光标位置。',
    },
    {
      en: 'Put the pane back five rows up in copy-mode and send a text input "x"; expect the pane to leave copy-mode, a pane_mode_changed with in_copy_mode false, and a snapshot equal to the normal screen.',
      zh: '让面板重新处于 copy-mode 并上翻五行，然后发送文本输入 "x"；预期面板退出 copy-mode，收到 in_copy_mode 为假的 pane_mode_changed，以及等于正常屏幕的快照。',
    },
    {
      en: 'Without subscribing, send scroll_wheel for the pane ref; expect an error frame with code session_not_found.',
      zh: '在未订阅的情况下对该面板引用发送 scroll_wheel；预期收到 code 为 session_not_found 的 error 帧。',
    },
  ],
  drives: [run, NewPane, runTmux],
} satisfies Scenario;
