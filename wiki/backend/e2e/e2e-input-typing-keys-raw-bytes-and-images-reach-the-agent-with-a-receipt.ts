import injected from '@native/backend/l1/input/every-input-frame-reaches-the-pane-with-one-receipt';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { runTmux, classifyTmuxError } from '@repo/server/internal/bridge/tmux.go';
import { isControlByte } from '@repo/server/internal/bridge/inject_raw.go';
import { newBufferName } from '@repo/server/internal/bridge/stream.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A message sent whole, named keys, raw terminal bytes and an image path sent from the phone reach the agent pane, and every input frame gets a receipt',
    zh: '手机整条发送的消息、具名键、原始终端字节与图片路径都送达 agent 面板，每个输入帧都得到回执',
  },
  text: {
    en: `Validates ${injected}.

Tentative: no driver runs the ruled message step at f41ed2682. The journey that covers text, TestPassthroughNoEnter, is GREEN but asserts the overturned behaviour: the text stays a draft until a separate empty frame submits it. The key, raw-byte and image steps are run by GREEN journeys.

**Executor**: white-box journeys inside the server module: an isolated tmux server whose pane runs \`cat\` or \`bash\`, the real API server on an in-process HTTP listener, and a real WebSocket client. The black-box scenario script exists but does not build.

**Driver**: the scenario script, subtests input_echo_ack and upload_image_path_inject of TestLayer1, is RED at f41ed2682 (the harness module fails to compile). The journeys that run, all GREEN in both ledger runs: TestInputKeysInjectsNamedKey and TestInputAlwaysAcks (server/internal/api/api_tmux_test.go); TestRawBytesControlByteReachesPtyAPI, TestMixedInputOrderOnWire, TestDesktopSgrWheelInputIsOneAtomicSendKeys and TestRawBytesTooLargeRejected (server/internal/api/raw_bytes_api_test.go); TestInputWithoutMatchingPreviewFallsBackToFullPaste and TestInputWithMatchingPreviewSkipsRepaste (server/internal/api/attach_preview_api_test.go). TestPassthroughCompatTextStillAcks in the same raw-bytes file checks only the mirror, despite its name.

**What a pass requires**: one text frame holding a whole message runs it once and is acknowledged with \`ok\` true, with no further frame; a two-line message lands as two lines and is submitted once; a named key \`esc\` echoes as \`^[\` and is acknowledged; raw bytes \`ESC [ A\` echo as \`^[[A\` and \`X ESC Y\` as \`X^[Y\`, each acknowledged; a desktop wheel report \`\\x1b[<64;1;1M\` reaches tmux as one \`send-keys -H\` carrying all ten bytes; bytes over the server cap get \`ok\` false with reason \`too_large\`; an image path and its caption reach the pane, with or without an earlier preview, and the input is acknowledged after the settle wait.

**Code this scenario drives that no import can name**: the WebSocket input and attach-preview handlers, and the pane's typed-key, named-key, whole-message, raw-byte, atomic raw-byte, paste-preview and attachment methods.

**What this track cannot prove**: that a real Claude Code pane inlines the pasted path as an image (the attachment code comments say this was checked by a manual probe), keyboard and IME behaviour on a phone, and latency over a real link.`,
    zh: `验证 ${injected}。

待定：f41ed2682 上没有任何驱动运行裁定后的消息步骤。覆盖文本的旅程 TestPassthroughNoEnter 为绿，但断言的是被推翻的行为：文本一直是草稿，直到单独的空帧提交它。具名键、原始字节与图片步骤由绿色旅程运行。

**执行者**：服务端模块内的白盒旅程：一个隔离的 tmux 服务器（面板运行 \`cat\` 或 \`bash\`）、跑在进程内 HTTP 监听上的真实 API 服务器、真实 WebSocket 客户端。黑盒场景脚本存在，但无法构建。

**驱动**：场景脚本中 TestLayer1 的子用例 input_echo_ack 与 upload_image_path_inject 在 f41ed2682 上为红（夹具模块编译失败）。实际运行的旅程，两次账本运行均为绿：TestInputKeysInjectsNamedKey 与 TestInputAlwaysAcks（server/internal/api/api_tmux_test.go）；TestRawBytesControlByteReachesPtyAPI、TestMixedInputOrderOnWire、TestDesktopSgrWheelInputIsOneAtomicSendKeys 与 TestRawBytesTooLargeRejected（server/internal/api/raw_bytes_api_test.go）；TestInputWithoutMatchingPreviewFallsBackToFullPaste 与 TestInputWithMatchingPreviewSkipsRepaste（server/internal/api/attach_preview_api_test.go）。同一个裸字节文件中的 TestPassthroughCompatTextStillAcks 虽名为"仍有回执"，却只检查镜像。

**通过条件**：一个装着整条消息的文本帧使其执行一次，并以 \`ok\` 为真确认，无需后续帧；两行的消息以两行落入并只提交一次；具名键 \`esc\` 回显为 \`^[\` 并得到确认；原始字节 \`ESC [ A\` 回显为 \`^[[A\`、\`X ESC Y\` 回显为 \`X^[Y\`，均得到确认；桌面滚轮报告 \`\\x1b[<64;1;1M\` 以一次携带全部十个字节的 \`send-keys -H\` 到达 tmux；超过服务器上限的字节得到 \`ok\` 为假、reason 为 \`too_large\`；图片路径与说明文字送达面板（无论之前是否预贴过），并在沉降等待之后得到确认。

**本场景驱动、但无法用导入命名的代码**：WebSocket 的输入与图片预贴处理，以及面板的逐字键入、具名键、整条消息、裸字节、原子裸字节、预贴与带附件注入方法。

**本轨道无法证明的内容**：真实 Claude Code 面板会把粘贴的路径内联成图片（附件代码注释称这一点由人工探针检查过）、手机上的键盘与输入法行为，以及真实链路上的延迟。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with a bash pane, wire the API server to it, connect an authenticated WebSocket client and subscribe to the pane ref.',
      zh: '启动隔离的 tmux 服务器，其中一个面板运行 bash；把 API 服务器接到它，连接已认证的 WebSocket 客户端并订阅该面板引用。',
    },
    {
      en: 'Send one text input "echo NOENTER_MARK_059"; expect the output line NOENTER_MARK_059 and an input_ack with ok true for that req_id, with no further frame. On a cat pane, send one text input holding the two lines MULTI_A_1 and MULTI_B_2; expect both lines and one input_ack with ok true.',
      zh: '发送一条文本输入 "echo NOENTER_MARK_059"；预期出现输出行 NOENTER_MARK_059，并收到该 req_id 的 input_ack，ok 为真，无需后续帧。在运行 cat 的面板上发送一条装着 MULTI_A_1 与 MULTI_B_2 两行的文本输入；预期两行都出现，并收到一个 ok 为真的 input_ack。',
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
