import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "While inside a session the user can open a live view of the tmux session tree",
    zh: "在会话内可以打开 tmux 会话树的实时视图",
  },
  text: {
    en: `Realises ${fleet}.

- A client subscribes to an overlay for the session it is in and receives the tmux session tree as rendered frames, refreshed while the subscription lasts and stopped when it ends.`,
    zh: `落实 ${fleet}。

- 客户端为当前所在会话订阅浮层，以渲染帧的形式收到 tmux 会话树，订阅期间持续刷新，订阅结束即停止。`,
  },
} satisfies L1;
