import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A slow or stalled link never leaves a mirror with holes: on overflow the connection is closed and the next subscribe starts from a fresh snapshot",
    zh: "慢速或卡住的链路绝不会留下有缺口的镜像：溢出时关闭连接，下一次订阅从一份新快照开始",
  },
  text: {
    en: `Realises ${state}.

- Each connection has a bounded send queue. When output arrives faster than the client reads and the queue is full, or a subscriber loses pipe output, the daemon closes the whole connection with a mirror-loss reason instead of sending a stream with holes; the client reconnects and subscribes again, which starts from a fresh snapshot.
- Queue pressure and those aborts are logged per connection when it closes, so they can be inspected.`,
    zh: `落实 ${state}。

- 每个连接都有有界的发送队列。当输出到达速度超过客户端读取速度而队列已满，或某个订阅者丢失了管道输出时，守护进程以镜像丢失为原因关闭整个连接，而不是发送有缺口的流；客户端重连并重新订阅，从一份新快照开始。
- 队列压力与这些中止会在连接关闭时按连接记录日志，便于检查。`,
  },
} satisfies L1;
