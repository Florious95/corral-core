import host from '@native/vision/host-is-the-only-runtime';

export default {
  title: {
    en: 'All state lives on the host; the client can be killed at any time and loses nothing',
    zh: '状态只在主机：客户端随时可被杀而不丢任何东西',
  },
  text: {
    en: `The source of truth is the host (${host}); the link is only a projection of it. Switching networks, a killed app or a dropped tunnel cost nothing: reconnecting replays the current screen and the user is back exactly where they were.`,
    zh: `事实源在主机（${host}），链路只是它的投影。切换网络、App 被杀、隧道闪断都不丢东西：重连后重放当前屏幕，用户回到被打断前一模一样的位置。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [14, 15] },
    { file: 'wiki/sources/2026-08-09-stateless-client.md', lines: [13, 14] },
  ],
} satisfies Vision;
