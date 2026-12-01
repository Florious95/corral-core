import isolation from '@native/vision/mirroring-never-depends-on-interpretation';
import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A Cursor agent session can be hosted in a private tmux pane and its turns projected into structured cards, but no daemon route uses it yet',
    zh: 'Cursor agent 会话可以托管在私有 tmux 面板中，其回合可投射为结构化卡片，但尚无任何守护进程路由使用它',
  },
  text: {
    en: `Realises ${isolation}, ${native}.

Tentative: at this commit the Cursor provider is reached only by its own tests; no daemon route, WebSocket frame or command constructs it, so a phone cannot use any of it.

- The host side binds one authorized Cursor agent session in a private tmux pane over the agent's native line-delimited protocol, becomes ready only after login and a proven native session identity, and releases the pane without killing the agent.
- A turn is admitted once and closed only by its native result; tool calls, file diffs, public thinking, permission and plan requests, and questions each become one typed card whose status comes only from native evidence.
- Content the provider does not recognise becomes a read-only fallback card unless the disclosure policy denies it, and a decision is accepted once, rechecked when it is written and confirmed only by native evidence.`,
    zh: `落实 ${isolation}、${native}。

待定：在本提交中，Cursor 提供方只被它自己的测试触达；没有任何守护进程路由、WebSocket 帧或命令构造它，因此手机无法使用其中任何能力。

- 主机侧在私有 tmux 面板中通过 agent 原生的按行分隔协议绑定一个已授权的 Cursor agent 会话，只在登录完成并证明原生会话身份之后才就绪，释放面板时不终止 agent。
- 一个回合只被接纳一次，只由其原生结果关闭；工具调用、文件差异、公开思考、权限与计划请求以及提问各自成为一张有类型的卡片，其状态只来自原生证据。
- 提供方无法识别的内容成为只读的降级卡片，除非披露策略拒绝；决定只被接受一次，写入时再次核对，并且只由原生证据确认。`,
  },
} satisfies L1;
