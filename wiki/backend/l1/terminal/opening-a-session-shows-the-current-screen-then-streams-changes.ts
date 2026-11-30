import native from '@native/vision/talking-to-an-agent-feels-native';
import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Opening a session shows the current screen at once and then streams every change",
    zh: "打开会话立即显示当前屏幕，随后持续推送每一处变化",
  },
  text: {
    en: `Realises ${native}, ${state}.

- Subscribing to a session first sends a snapshot of the pane's current screen, then the live output that follows it, with no gap and no duplicate between the two.
- Several clients watching the same pane share one live output stream from tmux, each receives all of it, and each subscription takes its own first snapshot.
- Reconnecting and subscribing again replays the current screen, so nothing is lost when the link drops.`,
    zh: `落实 ${native}、${state}。

- 订阅会话时先发送面板当前屏幕的快照，再发送其后的实时输出，两者之间无缺口、无重复。
- 多个客户端观看同一面板时共享 tmux 的同一路实时输出流，每个客户端都收到完整的流，每次订阅各自获取自己的首帧快照。
- 断线后重连并重新订阅即重放当前屏幕，链路中断不会丢失任何东西。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [11, 12] },
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [14, 15] },
  ],
} satisfies L1;
