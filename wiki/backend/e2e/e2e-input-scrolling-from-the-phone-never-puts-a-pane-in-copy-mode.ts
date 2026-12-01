import injected from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { runTmux } from '@repo/server/internal/bridge/tmux.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Scrolling from the phone never puts a pane into tmux copy mode: a mouse-tracking program gets wheel events, and a plain pane keeps its mode',
    zh: '在手机上滚动从不让面板进入 tmux 复制模式：追踪鼠标的程序收到滚轮事件，普通面板的模式保持不变',
  },
  text: {
    en: `Validates ${injected}.

The journey that realises this scenario is GREEN on the integrated tree 48e1c16fd and RED at f41ed2682, where the plain pane is paged through copy mode and the client receives \`pane_mode_changed\` with \`in_copy_mode\` true at step 2. The earlier journeys that asserted copy-mode scrolling are retired.

**Executor**: the white-box journey TestScrollFromPhoneNeverEntersCopyModeJourney (server/internal/api/scroll_from_phone_journey_test.go): an isolated tmux server whose 40x10 pane printed 160 numbered rows, a second pane running \`vim -c 'set mouse=a'\`, a third pane never subscribed, the real API server on an in-process HTTP listener, a real WebSocket client, a recording tmux wrapper on the path, and tmux's own \`#{pane_in_mode}\` read independently. No black-box scenario script exists, so no script is attached.

**What a pass requires**: scrolling the plain pane leaves \`#{pane_in_mode}\` at 0 and sends no \`pane_mode_changed\`; scrolling the \`vim\` pane delivers SGR wheel reports and leaves its mode at 0; the \`vim\` pane put into copy mode at the desk stays in mode 1 when scrolled; a message typed after scrolling reaches the prompt with no mode to leave; history above the screen is read through \`scrollback\` requests; a scroll on a ref the client has not subscribed gets \`error\` with code \`session_not_found\`.

**Code this scenario drives that no import can name**: the WebSocket scroll-wheel and input handlers, and the pane's scroll and mode methods.

**What this track cannot prove**: scrolling inside a real Claude Code pane, the phone's local scrolling of the fetched history, and the feel of the gesture over a real link. The server sends no reply to a wheel frame on a plain pane; no ruling says whether it should answer with an error instead, so a pass does not check it.`,
    zh: `验证 ${injected}。

实现本场景的旅程在集成树 48e1c16fd 上为绿，在 f41ed2682 上为红：普通面板经由复制模式翻页，客户端在第 2 步收到 \`in_copy_mode\` 为真的 \`pane_mode_changed\`。先前断言复制模式滚动的旅程已退役。

**执行者**：白盒旅程 TestScrollFromPhoneNeverEntersCopyModeJourney（server/internal/api/scroll_from_phone_journey_test.go）：一个隔离的 tmux 服务器，其中 40x10 的面板已输出 160 行编号内容，第二个面板运行 \`vim -c 'set mouse=a'\`，第三个面板从不订阅；跑在进程内 HTTP 监听上的真实 API 服务器；真实 WebSocket 客户端；PATH 上记录调用的 tmux 包装器；独立读取 tmux 自己的 \`#{pane_in_mode}\`。没有黑盒场景脚本，因此不挂载脚本。

**通过条件**：滚动普通面板后 \`#{pane_in_mode}\` 保持 0，且不发送 \`pane_mode_changed\`；滚动 \`vim\` 面板时送达 SGR 滚轮报告，其模式保持 0；由桌面端置于复制模式的 \`vim\` 面板被滚动时保持模式 1；滚动之后输入的消息直接到达提示行，没有需要退出的模式；屏幕之上的历史经由 \`scrollback\` 请求读取；对未订阅的引用滚动得到 code 为 \`session_not_found\` 的 \`error\`。

**本场景驱动、但无法用导入命名的代码**：WebSocket 的滚轮与输入处理，以及面板的滚动与模式方法。

**本轨道无法证明的内容**：在真实 Claude Code 面板内的滚动、手机对已拉取历史的本地滚动，以及真实链路上的手势手感。服务端对普通面板上的滚轮帧不作任何回复；是否应改为回报错误没有裁定，因此通过条件不检查这一点。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with a pane that prints 160 numbered rows and then waits, and a pane running vim -c \'set mouse=a\'; wire the API server to it and subscribe a WebSocket client to both panes at 40 columns by 10 rows.',
      zh: '启动隔离的 tmux 服务器，一个面板输出 160 行编号内容后等待，另一个面板运行 vim -c \'set mouse=a\'；把 API 服务器接到它，并让 WebSocket 客户端以 40 列 10 行订阅这两个面板。',
    },
    {
      en: 'Send scroll_wheel with delta -1, then -3, for the plain pane; expect tmux to report #{pane_in_mode} 0 after each, and no pane_mode_changed frame.',
      zh: '对普通面板发送 delta 为 -1、再为 -3 的 scroll_wheel；预期每次之后 tmux 报告 #{pane_in_mode} 为 0，且没有 pane_mode_changed 帧。',
    },
    {
      en: 'Send scroll_wheel with delta -2 for the vim pane; expect one send-keys -H carrying two ESC [ < 64 ; 1 ; 1 M reports, and #{pane_in_mode} 0.',
      zh: '对 vim 面板发送 delta 为 -2 的 scroll_wheel；预期一次携带两份 ESC [ < 64 ; 1 ; 1 M 报告的 send-keys -H，且 #{pane_in_mode} 为 0。',
    },
    {
      en: 'Put the vim pane into copy mode with a tmux command; tmux reports #{mouse_any_flag} 1 and #{pane_in_mode} 1. Send scroll_wheel with delta -2, then 2, for it; expect #{pane_in_mode} to stay 1 after each, and no pane_mode_changed frame.',
      zh: '用 tmux 命令把 vim 面板置于复制模式；tmux 报告 #{mouse_any_flag} 为 1、#{pane_in_mode} 为 1。对它发送 delta 为 -2、再为 2 的 scroll_wheel；预期每次之后 #{pane_in_mode} 保持 1，且没有 pane_mode_changed 帧。',
    },
    {
      en: 'Send scrollback for the plain pane with from_line -20 and count 10; expect a page reporting from_line -20 and 10 lines whose bytes equal tmux\'s own capture of those history rows, all numbered rows.',
      zh: '对普通面板发送 from_line 为 -20、count 为 10 的 scrollback；预期收到一页报告 from_line 为 -20、10 行的历史，其字节等于 tmux 自己截取的这些历史行，且全部是编号行。',
    },
    {
      en: 'Send a text input "x" to the plain pane; expect an input_ack with ok true and no pane_mode_changed frame.',
      zh: '向普通面板发送文本输入 "x"；预期收到 ok 为真的 input_ack，且没有 pane_mode_changed 帧。',
    },
    {
      en: 'Without subscribing, send scroll_wheel for a third pane ref; expect an error frame with code session_not_found.',
      zh: '在未订阅的情况下对第三个面板引用发送 scroll_wheel；预期收到 code 为 session_not_found 的 error 帧。',
    },
  ],
  drives: [run, NewPane, runTmux],
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [16, 19] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [4, 4] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [11, 14] },
  ],
} satisfies Scenario;
