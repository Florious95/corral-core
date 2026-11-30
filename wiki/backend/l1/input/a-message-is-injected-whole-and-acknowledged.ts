import native from '@native/vision/talking-to-an-agent-feels-native';
import isolation from '@native/vision/mirroring-never-depends-on-interpretation';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A message is injected into the pane in one piece and answered with a receipt; keys, raw bytes and scrolling are supported",
    zh: "消息一次性整条注入面板并得到回执；同时支持特殊键、原始字节与滚动",
  },
  text: {
    en: `Realises ${native}, ${isolation}.

- A text input is delivered to the pane as a whole and confirmed with an acknowledgement that says whether it was delivered and, if not, why.
- Named special keys, raw bytes and mouse-wheel scrolling are delivered as the terminal expects them.
- Input to a session the client is not watching, or that no longer exists, is refused with a reason.`,
    zh: `落实 ${native}、${isolation}。

- 文本输入作为一个整体送入面板，并以回执确认是否送达、未送达时说明原因。
- 具名特殊键、原始字节与鼠标滚轮滚动都按终端期望的方式送达。
- 向客户端未订阅或已不存在的会话输入会被拒绝并给出原因。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [11, 13] },
  ],
} satisfies L1;
