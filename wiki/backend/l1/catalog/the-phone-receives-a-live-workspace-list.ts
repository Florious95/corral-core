import fleet from '@native/vision/the-fleet-is-navigated-by-project';
import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "An authenticated phone receives the workspace list on request and every later change as a delta",
    zh: "已认证的手机按请求取得工作区列表，之后的每次变化以增量送达",
  },
  text: {
    en: `Realises ${fleet}, ${state}.

- A list request returns the workspaces that hold at least one identified agent session, with their sessions and counts, in a stable order; panes the daemon does not identify as an agent are not listed.
- After that the daemon pushes only what changed; concurrent requests share one scan, and waiting for a scan is bounded.
- A catalog frame that cannot be encoded is dropped as a whole and never interrupts the terminal stream on the same connection.`,
    zh: `落实 ${fleet}、${state}。

- 列表请求返回至少含有一个已识别 agent 会话的工作区及其会话与计数，顺序稳定；守护进程未识别为 agent 的面板不会被列出。
- 此后守护进程只推送变化；并发请求共享同一次扫描，等待扫描的时间有上限。
- 无法编码的目录帧整帧丢弃，绝不打断同一连接上的终端流。`,
  },
} satisfies L1;
