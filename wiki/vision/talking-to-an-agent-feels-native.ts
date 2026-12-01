import state from '@native/vision/state-lives-on-the-host';

export default {
  title: {
    en: 'Talking to an agent from the phone feels native',
    zh: '在手机上与 agent 对话的体验像原生应用一样',
  },
  text: {
    en: `Typing never waits on the network, a sent message either arrives or fails loudly, a session opens at once, history scrolls like a native list, and the agent's own CLI draws its screen for the phone's size. It rests on ${state}.`,
    zh: `打字从不等网络；发出的消息要么送达、要么明确报错；会话一点即开；历史像原生列表一样滚动；屏幕由 agent 自己的 CLI 按手机尺寸重画。它以 ${state} 为基础。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [11, 13] },
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [11, 19] },
    { file: 'wiki/sources/2026-08-09-cli-repaints-itself.md', lines: [11, 16] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [4, 4] },
    { file: 'wiki/sources/2026-11-30-whole-message-send-no-copy-mode-tailnet-degrade.md', lines: [7, 14] },
  ],
} satisfies Vision;
