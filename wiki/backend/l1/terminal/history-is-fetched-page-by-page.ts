import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Terminal history is fetched page by page on demand",
    zh: "终端历史按需逐页拉取",
  },
  text: {
    en: `Realises ${native}.

- The client asks for a range of history lines above what it has; the daemon converges the request to the rows tmux actually holds and answers with the range it really returned and exactly those rows, so the client can tell from that range where history ends.
- Fetching history never changes what the live stream sends.`,
    zh: `落实 ${native}。

- 客户端请求它已有内容之上的一段历史行；守护进程把请求收敛到 tmux 实际保有的行，答复实际返回的范围以及恰好这些行，客户端据此范围即可判断历史在哪里结束。
- 拉取历史从不改变实时流的内容。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [16, 19] },
  ],
} satisfies L1;
