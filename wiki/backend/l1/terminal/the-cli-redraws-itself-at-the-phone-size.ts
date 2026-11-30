import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Resizing tells tmux the phone's size so the CLI redraws itself, and the phone gets the redrawn screen",
    zh: "调整尺寸时把手机的行列数告诉 tmux，让 CLI 自己重画，手机拿到重画后的屏幕",
  },
  text: {
    en: `Realises ${native}.

- A resize request on a watched session sets the pane to the phone's columns and rows; the daemon reads back the size tmux actually applied and uses it to decide whether a fresh screen is needed. No size or acknowledgement is sent back for a resize.
- While the CLI redraws, the daemon holds back half-drawn output and then sends a fresh snapshot at the new size; a resize that changes nothing sends no extra snapshot.
- When the last viewer leaves, the pane returns to the size it had before any phone watched it.`,
    zh: `落实 ${native}。

- 对已订阅会话的尺寸请求把面板设为手机的列数和行数；守护进程读回 tmux 实际生效的尺寸，并据此决定是否需要一份新屏幕。调整尺寸不会回送尺寸或确认。
- CLI 重画期间，守护进程扣下画到一半的输出，随后按新尺寸发送一份新快照；尺寸没有变化的请求不额外发送快照。
- 最后一个观看者离开时，面板恢复到任何手机观看之前的尺寸。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [11, 16] },
  ],
} satisfies L1;
