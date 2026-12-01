import network from '@native/vision/one-app-carries-its-own-network';
import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Only a client that presents the pairing token is served, over one versioned and strictly validated wire protocol",
    zh: "只服务出示配对令牌的客户端，所用的线协议有版本且校验严格",
  },
  text: {
    en: `Realises ${network}, ${state}.

- A connection must authenticate with the pairing token before any other request: a well-formed frame sent before authentication is refused as unauthorized, a frame that cannot be decoded gets a codec error first, and a wrong token is refused and the connection closed.
- Control messages are versioned text frames and terminal output travels in versioned binary frames; a frame with an unknown type, a wrong version or an invalid field is answered with a precise error and never half-applied.
- A connection that stops reading is cut off rather than allowed to grow memory without bound.
- When the daemon shuts down gracefully it detaches every live mirror before it closes the connections.`,
    zh: `落实 ${network}、${state}。

- 连接必须先用配对令牌认证，才能发出其他请求：认证前发送的格式正确的帧以未认证拒绝，无法解码的帧先得到编解码错误，令牌错误即被拒绝并断开连接。
- 控制消息是带版本的文本帧，终端输出走带版本的二进制帧；类型未知、版本不对或字段非法的帧都会得到精确的错误答复，绝不被执行一半。
- 不再读取数据的连接会被断开，而不是任其内存无限增长。
- 守护进程正常关闭时，先解除所有活动镜像，再关闭连接。`,
  },
} satisfies L1;
