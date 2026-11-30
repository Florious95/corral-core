import native from '@native/vision/talking-to-an-agent-feels-native';
import isolation from '@native/vision/mirroring-never-depends-on-interpretation';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/every-input-frame-reaches-the-pane-with-one-receipt.md',
  title: {
    en: "Every input frame is delivered to the pane and answered with one receipt: text is typed without Enter, an empty frame is Enter, and keys, raw bytes and scrolling are supported",
    zh: "每个输入帧送入面板并得到一个回执：文本不带回车地键入，空帧即回车；同时支持特殊键、原始字节与滚动",
  },
  text: {
    en: `Realises ${native}, ${isolation}.

- Each input frame is answered with one acknowledgement that says whether it was delivered and, if not, why. Text is typed into the pane as it is, without pressing Enter; an empty text frame presses Enter, so a message is drafted first and submitted by a separate frame.
- Named special keys and raw bytes are delivered as the terminal expects them. Mouse-wheel scrolling reaches an application that tracks the mouse as mouse events; on a plain pane it scrolls through tmux copy mode, and every scroll or exit is mirrored as a fresh screen.
- Input to a session the client is not watching, or that no longer exists, is refused with a reason.`,
    zh: `落实 ${native}、${isolation}。

- 每个输入帧都得到一个回执，说明是否送达、未送达时说明原因。文本按原样键入面板而不按回车；空文本帧按下回车，因此消息先起草、再由单独的帧提交。
- 具名特殊键与原始字节按终端期望的方式送达。鼠标滚轮滚动对追踪鼠标的应用以鼠标事件送达；在普通面板上则经由 tmux 复制模式滚动，每次滚动或退出都以一份新屏幕镜像出来。
- 向客户端未订阅或已不存在的会话输入会被拒绝并给出原因。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [13, 13] },
  ],
} satisfies L1;
