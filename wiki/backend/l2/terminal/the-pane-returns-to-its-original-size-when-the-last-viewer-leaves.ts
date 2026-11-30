import parent from '@native/backend/l1/terminal/the-cli-redraws-itself-at-the-phone-size';
import scenario from '@native/backend/e2e/e2e-terminal-resizing-the-phone-redraws-the-cli-and-leaving-restores-the-pane';
import t0 from '@repo/server/internal/api/host_pane_geometry_red_test.go';
import t1 from '@repo/server/internal/api/api_tmux_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-pane-returns-to-its-original-size-when-the-last-viewer-leaves.md',
  title: {
    en: 'The first subscriber of a pane records its original size, later subscribers never replace it, and the pane gets it back when the last subscriber leaves by any route',
    zh: '面板的第一个订阅者记录其原始尺寸，后来的订阅者绝不替换它；最后一个订阅者以任何方式离开时面板恢复该尺寸',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`subscribe\` for a pane ref, and every route that ends a subscription: \`unsubscribe\`, the connection closing (normally or abruptly), the pipe stream ending, a server close, and a first subscribe that fails after the pipe was attached.
- Optional per-subscribe field \`retain_pane_size\`; server switch \`--retain-pane-size\` / environment \`AGENTMIRROR_RETAIN_PANE_SIZE\` (default false).

**State / Branches**
- First subscriber of a pane (no live subscriber, no recorded size): the current \`#{pane_width}x#{pane_height}\` is recorded as the original size, then the pane is resized to the subscriber's grid.
- Later subscribers on any connection: only the count grows; the recorded size is not touched, even though the pane is now at a phone size.
- A subscriber leaves while others remain: only the count drops; the pane keeps its current size.
- The last subscriber leaves: the record is cleared and the pane is resized back to the original size, unless the server switch is on or the leaving subscription asked for \`retain_pane_size: true\` (then the record is cleared without a resize).
- The original size could not be read at the first subscribe: nothing is restored later.

**Boundary Rules**
- The record lives per pane ref on the server, independent of any connection.
- Each subscription releases at most once, whichever routes race.
- The restore runs with its own lifetime, so it still happens after the connection that triggered it has been cancelled; a restore failure is only logged.

**Expected Output / Refusal**
- A pane at 80x24: subscribe at 108x96 → the pane reports 108x96 (first entry always resizes).
- Subscribe at 108x96, then close the client without a close handshake → the pane reports 80x24.
- Client A at 108x96, client B at 60x40, A closes abruptly, B unsubscribes → 80x24, not 108x96.
- A at 108x96 resizes to 100x40, B subscribes at 70x30 and resizes to 60x20, A resizes to 90x35; then A closes and B unsubscribes, or B unsubscribes and A closes → 80x24 in both orders; B's input after A left is still acknowledged ok.
- Subscribe at 50x12 → the pane reports 50x12; unsubscribe → 80x24 within 5 s.

**Primary witness**: TestFirstEntryResizesPane, TestAbnormalTeardownRestoresPaneGeometry, TestSecondSubscriberDoesNotRebase, TestMultipleSubscribersAlternateResizeRestoresOriginalPaneSize and TestUnsubscribeRestoresOriginalPaneSize (real tmux, real WebSocket), GREEN in both ledger runs. The release after a failed first subscribe is witnessed in the first-snapshot failure contract. \`retain_pane_size\`, the server switch and the unreadable-size branch have no witness.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 对某面板 ref 的 \`subscribe\`，以及结束订阅的每一条路径：\`unsubscribe\`、连接关闭（正常或异常）、管道流结束、服务端关闭、已挂上管道后失败的首次订阅。
- 可选的订阅字段 \`retain_pane_size\`；服务端开关 \`--retain-pane-size\` / 环境变量 \`AGENTMIRROR_RETAIN_PANE_SIZE\`（默认 false）。

**状态与分支**
- 面板的第一个订阅者（没有活订阅者，也没有记录）：把当前 \`#{pane_width}x#{pane_height}\` 记为原始尺寸，然后把面板改为该订阅者的网格。
- 之后任何连接上的订阅者：只增加计数；记录不变，即便面板此时已是手机尺寸。
- 还有其他订阅者时有人离开：只减少计数；面板保持当前尺寸。
- 最后一个订阅者离开：清除记录，把面板改回原始尺寸；除非服务端开关打开，或离开的这个订阅带了 \`retain_pane_size: true\`（此时只清除记录、不改尺寸）。
- 第一次订阅时读不出原始尺寸：之后不做任何恢复。

**边界约束**
- 记录按面板 ref 存在服务端，与任何连接无关。
- 无论多少路径竞争，每个订阅至多释放一次。
- 恢复使用独立的生命周期，因此即便触发它的连接已被取消，恢复仍会执行；恢复失败只记日志。

**预期输出与拒收条件**
- 80x24 的面板：以 108x96 订阅 → 面板报告 108x96（第一次进入总会改尺寸）。
- 以 108x96 订阅，再不做关闭握手直接关客户端 → 面板报告 80x24。
- 客户端 A 以 108x96、客户端 B 以 60x40 订阅，A 异常断开，B 退订 → 80x24，而不是 108x96。
- A 以 108x96 订阅后改到 100x40，B 以 70x30 订阅后改到 60x20，A 再改到 90x35；随后 A 断开、B 退订，或 B 退订、A 断开 → 两种顺序都回到 80x24；A 离开后 B 的输入仍得到 ok 回执。
- 以 50x12 订阅 → 面板报告 50x12；退订 → 5 秒内回到 80x24。

**主见证**：TestFirstEntryResizesPane、TestAbnormalTeardownRestoresPaneGeometry、TestSecondSubscriberDoesNotRebase、TestMultipleSubscribersAlternateResizeRestoresOriginalPaneSize 与 TestUnsubscribeRestoresOriginalPaneSize（真实 tmux、真实 WebSocket），两次账本运行均为绿。首次订阅失败后的释放在首帧失败契约中见证。\`retain_pane_size\`、服务端开关与读不出尺寸的分支没有见证。`,
  },
  scripts: [t0, t1],
} satisfies L2;
