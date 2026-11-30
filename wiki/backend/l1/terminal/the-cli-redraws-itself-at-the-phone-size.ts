import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Resizing tells tmux the phone's size so the CLI redraws itself, and the phone gets the redrawn screen",
    zh: "调整尺寸时把手机的行列数告诉 tmux，让 CLI 自己重画，手机拿到重画后的屏幕",
  },
  text: {
    en: `Realises ${native}.

- A resize request sets the pane to the phone's columns and rows; the daemon reads back the size tmux actually applied and reports it.
- While the CLI redraws, the daemon holds back half-drawn output and then sends a fresh snapshot at the new size; a resize that changes nothing sends no extra snapshot.`,
    zh: `落实 ${native}。

- 尺寸请求把面板设为手机的列数和行数；守护进程读回 tmux 实际生效的尺寸并上报。
- CLI 重画期间，守护进程扣下画到一半的输出，随后按新尺寸发送一份新快照；尺寸没有变化的请求不额外发送快照。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [11, 16] },
  ],
} satisfies L1;
