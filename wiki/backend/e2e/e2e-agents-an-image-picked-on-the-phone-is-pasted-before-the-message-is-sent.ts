import images from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import { NewServer } from '@repo/server/internal/api/server.go';
import { remainingSettleDelay } from '@repo/server/internal/api/attach_preview.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'An image path is pasted into the pane as soon as it is picked, and the later send only waits out what is left of the settle time',
    zh: '图片一选好就把路径贴进面板，随后发送时只等待剩余的沉降时间',
  },
  text: {
    en: `Validates ${images}.

**Executor**: white-box journeys in attach_preview_api_test.go, each against an isolated tmux server whose one pane runs cat, the real API handler on a local HTTP test server and a real WebSocket client. All eight cases are GREEN in both ledger runs. No phone, no image upload, no real agent CLI and no black-box script.

**Code this scenario drives that no import can name**: the attach-preview and input handlers, the per-server preview record and lookup, and the bridge's paste methods are methods.

**What a pass requires**: an attach_preview for an unsubscribed ref gets \`error\` code \`session_not_found\`; for a dead pane it gets an \`error\` frame; after a subscribe, the previewed path shows up in the mirror stream; an input whose \`attachment_path\` matches the preview gets \`input_ack\` ok, and so does one whose path was never previewed or differs from the previewed path (each pasted path appears in the mirror); when more than 2.2 s passed since the preview the ack arrives within 500 ms, and when the input follows the preview at once the ack takes at least the 2 s settle delay minus 300 ms.

**What this track cannot prove**: that the CLI turns the pasted path into an image placeholder (cat only echoes it), that a matching send does not paste the path a second time (the pane cannot show the difference, as the test itself notes), that a successful preview gets no reply frame, and the phone's picker and upload.`,
    zh: `验证 ${images}。

**执行者**：attach_preview_api_test.go 中的白盒旅程，每个都针对一个隔离 tmux 服务器（唯一的面板运行 cat）、本地 HTTP 测试服务器上的真实 API 处理器和真实 WebSocket 客户端。八个用例在两次账本运行中均为绿。不涉及手机、图片上传、真实 agent CLI，也没有黑盒脚本。

**本场景驱动、但无法用导入表达的代码**：预贴图片与输入的处理器、服务器上的预贴记录与查找，以及 bridge 的粘贴操作，都是方法。

**通过条件**：对未订阅引用的 attach_preview 收到 code 为 \`session_not_found\` 的 \`error\`；对已死面板收到一个 \`error\` 帧；订阅之后，预贴的路径出现在镜像流中；\`attachment_path\` 与预贴一致的 input 收到 ok 的 \`input_ack\`，从未预贴过或与预贴路径不同的 input 同样收到 ok（各自贴入的路径都出现在镜像中）；距预贴超过 2.2 秒再发送时，回执在 500 毫秒内到达；预贴后立即发送时，回执至少要等 2 秒沉降时间减 300 毫秒。

**本轨道无法证明的内容**：CLI 是否把贴入的路径变成图片占位符（cat 只会回显）；路径一致的发送是否没有再次粘贴（如测试自己所说，面板上看不出差别）；成功的预贴是否没有任何答复帧；手机端的选图与上传。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server whose one pane runs cat and an API server whose catalog holds only that pane; connect and authenticate.',
      zh: '启动一个隔离 tmux 服务器（唯一的面板运行 cat），以及目录只包含该面板的 API 服务器；连接并认证。',
    },
    {
      en: 'Without subscribing, send attach_preview with the pane ref and /host/img.png; expect error code session_not_found.',
      zh: '不订阅，直接发送引用为该面板、路径为 /host/img.png 的 attach_preview；预期收到 code 为 session_not_found 的错误。',
    },
    {
      en: 'Subscribe with 24 rows and 80 columns, send attach_preview with /host/PREVIEW_MARKER_1.png, and wait until PREVIEW_MARKER_1.png appears in the mirror. The server sends no reply to a successful preview, but the driver skips control frames while it waits, so it does not check that.',
      zh: '以 24 行 80 列订阅，发送路径为 /host/PREVIEW_MARKER_1.png 的 attach_preview，等待 PREVIEW_MARKER_1.png 出现在镜像中。服务器对成功的预贴不发送任何答复，但驱动在等待时跳过控制帧，因此并不检查这一点。',
    },
    {
      en: 'Preview /host/TIMING_COVERED_6.png, wait 2.2 s, then send input with req_id 1, a caption and that attachment_path; expect input_ack ok within 500 ms.',
      zh: '预贴 /host/TIMING_COVERED_6.png，等待 2.2 秒，再发送 req_id 为 1、带说明文字和该 attachment_path 的 input；预期 500 毫秒内收到 ok 的 input_ack。',
    },
    {
      en: 'Preview /host/TIMING_IMMEDIATE_7.png and send input with an empty text and that attachment_path at once; expect input_ack ok no sooner than 1.7 s.',
      zh: '预贴 /host/TIMING_IMMEDIATE_7.png 后立即发送 text 为空、带该 attachment_path 的 input；预期 ok 的 input_ack 不早于 1.7 秒到达。',
    },
    {
      en: 'Preview /host/OLD_MARKER_4.png, then send input whose attachment_path is /host/NEW_MARKER_5.png; expect NEW_MARKER_5.png to appear in the mirror and input_ack ok.',
      zh: '预贴 /host/OLD_MARKER_4.png，然后发送 attachment_path 为 /host/NEW_MARKER_5.png 的 input；预期 NEW_MARKER_5.png 出现在镜像中，并收到 ok 的 input_ack。',
    },
  ],
  drives: [NewServer, remainingSettleDelay],
} satisfies Scenario;
