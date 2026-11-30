import tree from '@native/backend/l1/attention/the-tmux-session-tree-can-be-viewed-while-in-a-session';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'Inside a session the user opens the tmux session tree as a live overlay',
    zh: '在会话内打开 tmux 会话树的实时浮层',
  },
  text: {
    en: `Tentative: the overlay capture was archived on 2026-08-19 and is switched off at f41ed2682. The server accepts \`overlay_subscribe\` and does nothing else, so no driver can pass this journey. Validates ${tree}.

**Executor**: white-box journeys in the api package (overlay_test.go), with real tmux servers on scratch sockets, the real API handler and a real WebSocket client. All five are GREEN in both ledger runs, and every one of them asserts the opposite of this journey: after \`overlay_subscribe\` no \`overlay_frame\` arrives, no error arrives, no scratch session is created and no tmux client is attached.

**What a pass would require**: after \`overlay_subscribe\` with the socket of the current session, \`overlay_frame\` messages with \`seq\` ≥ 1 and non-empty \`text\` arrive, a new frame arrives when the tree changes, and frames stop after \`overlay_unsubscribe\`.

**What this track cannot prove**: anything about the overlay as the user sees it. The archived capturer package still has its own tests, but no product path constructs it.`,
    zh: `待定：浮层抓屏已于 2026-08-19 归档，在 f41ed2682 上处于关闭状态。服务器接受 \`overlay_subscribe\`，除此之外什么也不做，因此没有驱动能通过这段旅程。验证 ${tree}。

**执行者**：api 包内的白盒旅程（overlay_test.go），使用临时 socket 上的真实 tmux 服务器、真实 API 处理器和真实 WebSocket 客户端。五个用例在两次账本运行中均为绿，而且每一个断言的都与本旅程相反：发送 \`overlay_subscribe\` 之后不会收到 \`overlay_frame\`，也不会收到错误，不会创建 scratch 会话，也不会挂上 tmux 客户端。

**通过所需的条件**：用当前会话的 socket 发送 \`overlay_subscribe\` 之后，收到 \`seq\` ≥ 1、\`text\` 非空的 \`overlay_frame\`；会话树变化时收到新帧；发送 \`overlay_unsubscribe\` 之后不再收到帧。

**本轨道无法证明的内容**：用户眼中的浮层的任何方面。已归档的抓屏包仍有自己的测试，但没有任何产品路径构造它。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux server with one session on a scratch socket and an API server; connect and authenticate.',
      zh: '在临时 socket 上启动一个只有一个会话的隔离 tmux 服务器，以及 API 服务器；连接并认证。',
    },
    {
      en: 'Send overlay_subscribe with that socket path; expect overlay_frame messages carrying the session tree.',
      zh: '用该 socket 路径发送 overlay_subscribe；预期收到携带会话树的 overlay_frame。',
    },
    {
      en: 'Change the tree (for example open a new window) and expect a new overlay_frame with a higher seq.',
      zh: '改变会话树（例如新开一个窗口），预期收到 seq 更大的新 overlay_frame。',
    },
    {
      en: 'Send overlay_unsubscribe and expect no further overlay_frame.',
      zh: '发送 overlay_unsubscribe，预期不再收到 overlay_frame。',
    },
  ],
} satisfies Scenario;
