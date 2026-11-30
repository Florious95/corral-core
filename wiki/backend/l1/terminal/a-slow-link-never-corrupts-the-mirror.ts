import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A slow or stalled link never corrupts the mirror: overflow is recovered with a fresh snapshot",
    zh: "慢速或卡住的链路绝不会让镜像错乱：溢出后用一份新快照恢复",
  },
  text: {
    en: `Realises ${state}.

- Each connection has a bounded send queue. When output arrives faster than the client reads, the daemon drops the backlog for that session and recovers it with a new snapshot instead of sending a stream with holes.
- Queue pressure and recoveries are counted so they can be inspected.`,
    zh: `落实 ${state}。

- 每个连接都有有界的发送队列。当输出到达速度超过客户端读取速度时，守护进程丢弃该会话的积压，并用一份新快照恢复，而不是发送有缺口的流。
- 队列压力与恢复次数会被计数，便于检查。`,
  },
} satisfies L1;
