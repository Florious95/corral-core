import injected from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { runTmux, classifyTmuxError } from '@repo/server/internal/bridge/tmux.go';
import { isControlByte } from '@repo/server/internal/bridge/inject_raw.go';
import { newBufferName } from '@repo/server/internal/bridge/stream.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A message sent whole, named keys, raw terminal bytes and an image path sent from the phone reach the agent pane, and every input frame gets a receipt',
    zh: '手机整条发送的消息、具名键、原始终端字节与图片路径都送达 agent 面板，每个输入帧都得到回执',
  },
  text: {
    en: `Validates ${injected}.

The message step is run by TestWholeMessageTextRunsOnceFromOneFrame and TestWholeMessageBytesReachThePaneExactly (server/internal/api/whole_message_input_test.go), GREEN on the integrated tree 48e1c16fd and RED at f41ed2682, where the text stays an unsubmitted draft. TestPassthroughNoEnter, which asserted that draft, is retired. The key, raw-byte and image steps are run by the GREEN journeys below.

**Executor**: white-box journeys inside the server module: an isolated tmux server whose pane runs \`cat\` or \`bash\`, the real API server on an in-process HTTP listener, and a real WebSocket client. The black-box scenario script exists but does not build.

**Driver**: the scenario script, subtests input_echo_ack and upload_image_path_inject of TestLayer1, is RED at f41ed2682 (the harness module fails to compile). The journeys that run, all GREEN in both ledger runs and on the integrated tree 48e1c16fd: TestInputKeysInjectsNamedKey and TestInputAlwaysAcks (server/internal/api/api_tmux_test.go); TestRawBytesControlByteReachesPtyAPI, TestMixedInputOrderOnWire, TestDesktopSgrWheelInputIsOneAtomicSendKeys and TestRawBytesTooLargeRejected (server/internal/api/raw_bytes_api_test.go); TestInputWithoutMatchingPreviewFallsBackToFullPaste and TestInputWithMatchingPreviewSkipsRepaste (server/internal/api/attach_preview_api_test.go). TestTextPathStillAcksBesideRawBytes in the same raw-bytes file checks both the message in the mirror and its ack.

**What a pass requires**: one text frame holding a whole message runs it once and is acknowledged with \`ok\` true, with no further frame; a two-line message arrives as one bracketed paste of the two lines followed by exactly one Enter; a named key \`esc\` echoes as \`^[\` and is acknowledged; raw bytes \`ESC [ A\` echo as \`^[[A\` and \`X ESC Y\` as \`X^[Y\`, each acknowledged; a desktop wheel report \`\\x1b[<64;1;1M\` reaches tmux as one \`send-keys -H\` carrying all ten bytes; bytes over the server cap get \`ok\` false with reason \`too_large\`; an image path and its caption reach the pane, with or without an earlier preview, and the input is acknowledged after the settle wait.

**Code this scenario drives that no import can name**: the WebSocket input and attach-preview handlers, and the pane's named-key, whole-message, raw-byte, atomic raw-byte, paste-preview and attachment methods.

**What this track cannot prove**: that a real Claude Code pane inlines the pasted path as an image (the attachment code comments say this was checked by a manual probe), keyboard and IME behaviour on a phone, and latency over a real link.`,
    zh: `验证 ${injected}。

消息步骤由 TestWholeMessageTextRunsOnceFromOneFrame 与 TestWholeMessageBytesReachThePaneExactly（server/internal/api/whole_message_input_test.go）运行；它们在集成树 48e1c16fd 上为绿，在 f41ed2682 上为红（文本一直是未提交的草稿）。断言该草稿的 TestPassthroughNoEnter 已退役。具名键、原始字节与图片步骤由下列绿色旅程运行。

**执行者**：服务端模块内的白盒旅程：一个隔离的 tmux 服务器（面板运行 \`cat\` 或 \`bash\`）、跑在进程内 HTTP 监听上的真实 API 服务器、真实 WebSocket 客户端。黑盒场景脚本存在，但无法构建。

**驱动**：场景脚本中 TestLayer1 的子用例 input_echo_ack 与 upload_image_path_inject 在 f41ed2682 上为红（夹具模块编译失败）。实际运行的旅程，在两次账本运行与集成树 48e1c16fd 上均为绿：TestInputKeysInjectsNamedKey 与 TestInputAlwaysAcks（server/internal/api/api_tmux_test.go）；TestRawBytesControlByteReachesPtyAPI、TestMixedInputOrderOnWire、TestDesktopSgrWheelInputIsOneAtomicSendKeys 与 TestRawBytesTooLargeRejected（server/internal/api/raw_bytes_api_test.go）；TestInputWithoutMatchingPreviewFallsBackToFullPaste 与 TestInputWithMatchingPreviewSkipsRepaste（server/internal/api/attach_preview_api_test.go）。同一个裸字节文件中的 TestTextPathStillAcksBesideRawBytes 同时检查镜像中的消息与它的回执。

**通过条件**：一个装着整条消息的文本帧使其执行一次，并以 \`ok\` 为真确认，无需后续帧；两行的消息作为一次括号粘贴送达，随后恰好一次回车；具名键 \`esc\` 回显为 \`^[\` 并得到确认；原始字节 \`ESC [ A\` 回显为 \`^[[A\`、\`X ESC Y\` 回显为 \`X^[Y\`，均得到确认；桌面滚轮报告 \`\\x1b[<64;1;1M\` 以一次携带全部十个字节的 \`send-keys -H\` 到达 tmux；超过服务器上限的字节得到 \`ok\` 为假、reason 为 \`too_large\`；图片路径与说明文字送达面板（无论之前是否预贴过），并在沉降等待之后得到确认。

**本场景驱动、但无法用导入命名的代码**：WebSocket 的输入与图片预贴处理，以及面板的具名键、整条消息、裸字节、原子裸字节、预贴与带附件注入方法。

**本轨道无法证明的内容**：真实 Claude Code 面板会把粘贴的路径内联成图片（附件代码注释称这一点由人工探针检查过）、手机上的键盘与输入法行为，以及真实链路上的延迟。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with a bash pane, wire the API server to it, connect an authenticated WebSocket client and subscribe to the pane ref.',
      zh: '启动隔离的 tmux 服务器，其中一个面板运行 bash；把 API 服务器接到它，连接已认证的 WebSocket 客户端并订阅该面板引用。',
    },
    {
      en: 'Send one text input "echo NOENTER_MARK_059"; expect the output line NOENTER_MARK_059 and an input_ack with ok true for that req_id, with no further frame. On a pane whose program turns bracketed paste on and records the bytes it receives, send one text input holding MULTI_A_1, CR LF, MULTI_B_2; expect exactly ESC [200~ MULTI_A_1 CR MULTI_B_2 ESC [201~ followed by one CR, and one input_ack with ok true.',
      zh: '发送一条文本输入 "echo NOENTER_MARK_059"；预期出现输出行 NOENTER_MARK_059，并收到该 req_id 的 input_ack，ok 为真，无需后续帧。在一个其程序打开括号粘贴并记录收到字节的面板上，发送一条装着 MULTI_A_1、CR LF、MULTI_B_2 的文本输入；预期恰好收到 ESC [200~ MULTI_A_1 CR MULTI_B_2 ESC [201~ 再加一个 CR，并收到一个 ok 为真的 input_ack。',
    },
    {
      en: 'On a cat pane, send keys ["esc"]; expect ^[ in the mirror and an input_ack with ok true.',
      zh: '在运行 cat 的面板上发送 keys ["esc"]；预期镜像中出现 ^[，并收到 ok 为真的 input_ack。',
    },
    {
      en: 'Send bytes ESC [ A, then bytes X ESC Y; expect ^[[A and X^[Y in the mirror and an acknowledged input_ack for each.',
      zh: '发送字节 ESC [ A，再发送字节 X ESC Y；预期镜像中出现 ^[[A 与 X^[Y，且各自的 input_ack 均为成功。',
    },
    {
      en: 'Send bytes \\x1b[<64;1;1M with a recording tmux wrapper on the path; expect exactly one send-keys call ending in -H -- 1b 5b 3c 36 34 3b 31 3b 31 4d.',
      zh: '在 PATH 上放一个记录调用的 tmux 包装器，发送字节 \\x1b[<64;1;1M；预期恰好一次 send-keys 调用，以 -H -- 1b 5b 3c 36 34 3b 31 3b 31 4d 结尾。',
    },
    {
      en: 'Lower the server input cap to 16 bytes and send 17 bytes; expect an input_ack with ok false and reason too_large.',
      zh: '把服务器输入上限降为 16 字节并发送 17 个字节；预期 input_ack 的 ok 为假，reason 为 too_large。',
    },
    {
      en: 'Send a text with an attachment_path that no preview announced; expect the path in the mirror and an acknowledged input_ack after the settle wait. Then send an attach_preview for a path, followed by an input with the same path and a caption; expect the caption in the mirror and an acknowledged input_ack.',
      zh: '发送一条带 attachment_path、且之前没有预贴过的文本；预期镜像中出现该路径，并在沉降等待后收到成功的 input_ack。再对某个路径发送 attach_preview，随后发送带同一路径与说明文字的输入；预期镜像中出现说明文字并收到成功的 input_ack。',
    },
  ],
  script: play0,
  drives: [run, NewPane, runTmux, classifyTmuxError, isControlByte, newBufferName],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [11, 13] },
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [21, 22] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [4, 4] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [7, 10] },
  ],
} satisfies Scenario;
