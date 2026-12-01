import native from '@native/vision/talking-to-an-agent-feels-native';
import isolation from '@native/vision/mirroring-never-depends-on-interpretation';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/every-input-frame-reaches-the-pane-with-one-receipt.md',
  title: {
    en: "A message written on the phone is delivered whole and submitted once when Send is pressed, every input frame gets one receipt, and no input puts the pane into copy mode",
    zh: "手机上写好的消息在按下发送时整条送达、只提交一次；每个输入帧得到一个回执；任何输入都不会让面板进入复制模式",
  },
  text: {
    en: `Realises ${native}, ${isolation}.

Tentative: at this commit the live input route still types a message into the pane without pressing Enter and submits it with a separate empty frame, and a pane whose program does not track the mouse is scrolled through tmux copy mode. Both differ from the ruled behaviour below; receipts, keys, raw bytes and mouse-wheel events for mouse-tracking programs already work as described.

- The message is written in the phone's own input box, where Enter adds a line break. Only pressing Send delivers it: the whole message, its line breaks included, enters the agent's input in one piece and is submitted with one Enter. Its line breaks stay line breaks and do not submit it early, and the message does not reach the pane key by key while it is being written.
- Each input frame is answered with one acknowledgement that says whether it was delivered and, if not, why.
- Named special keys and raw bytes are delivered as the terminal expects them. A mouse-wheel gesture reaches a program that tracks the mouse as mouse events.
- The server does not use tmux copy mode: it does not put a pane into copy mode and does not scroll a pane through it. History is read from the host's scrollback page by page instead.
- Input to a session the client is not watching, or that no longer exists, is refused with a reason.`,
    zh: `落实 ${native}、${isolation}。

待定：在本提交中，实时输入路由仍把消息不按回车地打进面板，再由单独的空帧提交；对不追踪鼠标的程序所在的面板，滚动仍经由 tmux 复制模式。两者都与下面的裁定行为不符；回执、特殊键、原始字节以及对追踪鼠标的程序发送的滚轮事件已按下述方式工作。

- 消息在手机自己的输入框里书写，回车只换行。只有按下发送才送出：整条消息连同其中的换行一次性进入 agent 的输入并以一次回车提交。消息里的换行仍是换行，不会提前提交；书写过程中消息不会逐键送进面板。
- 每个输入帧都得到一个回执，说明是否送达、未送达时说明原因。
- 具名特殊键与原始字节按终端期望的方式送达。滚轮手势对追踪鼠标的程序以鼠标事件送达。
- 服务端不使用 tmux 复制模式：既不让面板进入复制模式，也不经由复制模式滚动面板。历史改为从主机的回滚缓冲按页读取。
- 向客户端未订阅或已不存在的会话输入会被拒绝并给出原因。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [11, 13] },
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [16, 16] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [4, 4] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [7, 14] },
  ],
} satisfies L1;
