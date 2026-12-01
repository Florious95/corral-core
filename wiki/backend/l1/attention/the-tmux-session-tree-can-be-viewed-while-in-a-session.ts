import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'tentative',
  title: {
    en: "While inside a session the user can open a live view of the tmux session tree",
    zh: "在会话内可以打开 tmux 会话树的实时视图",
  },
  text: {
    en: `Realises ${fleet}.

Tentative: at this commit the overlay is archived. An overlay subscription is accepted without error, but no capture starts and no overlay frame is ever sent; the capture code that remains has no production caller.

- Intended capability: a client subscribes to an overlay for the session it is in and receives the tmux session tree as rendered frames, refreshed while the subscription lasts and stopped when it ends.`,
    zh: `落实 ${fleet}。

待定：在本提交中浮层功能已归档。浮层订阅会被无错误地接受，但不会启动任何采集，也从不发送浮层帧；残留的采集代码没有任何生产调用方。

- 预期能力：客户端为当前所在会话订阅浮层，以渲染帧的形式收到 tmux 会话树，订阅期间持续刷新，订阅结束即停止。`,
  },
} satisfies L1;
