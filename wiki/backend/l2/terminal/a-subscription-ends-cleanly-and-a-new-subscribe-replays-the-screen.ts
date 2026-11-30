import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-a-dropped-connection-or-restarted-daemon-replays-the-current-screen';
import t0 from '@repo/server/internal/api/api_tmux_test.go';
import t1 from '@repo/server/internal/api/incident13839_resubscribe_diagnostic_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-subscription-ends-cleanly-and-a-new-subscribe-replays-the-screen.md',
  title: {
    en: 'A subscription ends silently on unsubscribe or connection close and visibly when its pipe dies, and subscribing again on the same connection replays the screen and resumes live output',
    zh: '订阅在退订或连接关闭时静默结束、在管道失效时明示结束；在同一连接上再次订阅即重放屏幕并恢复实时输出',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`unsubscribe\` with a \`ref\`; a later \`subscribe\` for the same ref on the same connection; the connection closing (normally or abruptly); the pane's pipe stream ending while the subscription is live (pane gone, or the pipe taken over by another \`pipe-pane\`).

**State / Branches**
- \`unsubscribe\` for a subscribed ref: the relay stops, the pipe is detached, the subscription leaves the table; no reply frame.
- \`unsubscribe\` for a ref that is not subscribed, or not known at all: no reply and no error.
- Connection closes: every subscription it held is torn down by the same route as \`unsubscribe\`, including the pane-size release.
- Pipe stream ends while the subscription is neither cancelled nor aborted: one \`error\` frame, code \`session_not_found\`, reason "mirror closed: pipe displaced or pane gone"; the subscription is then removed, so a later \`input\` on that ref is answered \`not_subscribed\`.
- \`subscribe\` again after \`unsubscribe\` (or after a resize epoch): a new snapshot, then deltas of output produced after it.

**Boundary Rules**
- Teardown of one subscription, whatever route triggers it: leave the presence set, cancel the relay, release the first-frame latch, detach the pipe, release the pane geometry at most once. Routes that race on the same subscription are idempotent.
- Stream generations: each subscribe and each real resize opens a generation numbered above every stale threshold already recorded for that ref on the connection (one process-wide monotonic counter), so the writer never discards a new subscription's deltas as stale.
- Voluntary endings (unsubscribe, close) stay silent; only an unexpected pipe end produces a frame.

**Expected Output / Refusal**
- \`unsubscribe\` of a ref never subscribed: no text frame within 300 ms.
- subscribe 80x24 → resize to 81 cols (snapshot) → input "LIVE_BEFORE_RESUBSCRIBE" (ack ok, delta) → unsubscribe → subscribe at 81x24: a snapshot arrives; then input "LIVE_AFTER_RESUBSCRIBE_13839" plus an empty submit yields input_ack req_id 502 ok and the marker in delta frames within 3 s.
- A stale threshold of 7 recorded for a ref, then a fresh gate opened and its epoch recorded: a delta tagged with that epoch is not classified stale.

**Primary witness**: TestIncident13839ResubscribeMustDeliverNewPTYOutput (real tmux, real WebSocket), TestIncident13839NewGateEpochMustSurviveOldStaleThreshold and TestUnsubscribeIdempotent, GREEN in both ledger runs. The connection-close route is witnessed through its pane-size effect in the geometry contract (TestAbnormalTeardownRestoresPaneGeometry); a graceful server close is a separate contract of the connection pillar. The pipe-loss error frame has no witness in this package (folded attachment).`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 带 \`ref\` 的 \`unsubscribe\`；之后在同一连接上对同一 ref 再次 \`subscribe\`；连接关闭（正常或异常）；订阅仍在时面板管道流结束（面板消失，或管道被另一个 \`pipe-pane\` 抢走）。

**状态与分支**
- 对已订阅 ref 的 \`unsubscribe\`：中继停止、管道卸下、订阅离开订阅表；不回任何帧。
- 对未订阅或根本未知的 ref 的 \`unsubscribe\`：不回帧，也不报错。
- 连接关闭：它持有的每个订阅都按与 \`unsubscribe\` 相同的路径拆除，包括面板尺寸释放。
- 订阅既未被取消也未被中止时管道流结束：一帧 \`error\`，code \`session_not_found\`，reason "mirror closed: pipe displaced or pane gone"；随后订阅被移除，之后对该 ref 的 \`input\` 得到 \`not_subscribed\`。
- 退订之后（或一次 resize 重排之后）再次 \`subscribe\`：一帧新快照，然后是快照之后产生的输出的增量。

**边界约束**
- 无论哪条路径触发，单个订阅的拆除顺序都是：离开在场集合、取消中继、松开首帧闩、卸下管道、释放面板尺寸至多一次。竞争同一订阅的多条路径是幂等的。
- 流代次：每次订阅和每次真实 resize 都开启一个新代次，其编号高于该连接上该 ref 已记录的所有过期门槛（进程级单调计数器），因此写端绝不会把新订阅的增量当作过期丢弃。
- 主动结束（退订、关闭）保持静默；只有管道意外结束才发帧。

**预期输出与拒收条件**
- 对从未订阅的 ref 发 \`unsubscribe\`：300 ms 内没有文本帧。
- 以 80x24 订阅 → resize 到 81 列（收到快照）→ 输入 "LIVE_BEFORE_RESUBSCRIBE"（ack ok、有增量）→ 退订 → 以 81x24 再订阅：收到快照；随后输入 "LIVE_AFTER_RESUBSCRIBE_13839" 并空输入提交，3 秒内得到 req_id 502 的 ok 回执，且增量帧中出现该标记。
- 对某 ref 记录过期门槛 7，再开启新闸门并记录其代次：带该代次的增量不被判为过期。

**主见证**：TestIncident13839ResubscribeMustDeliverNewPTYOutput（真实 tmux、真实 WebSocket）、TestIncident13839NewGateEpochMustSurviveOldStaleThreshold 与 TestUnsubscribeIdempotent，两次账本运行均为绿。连接关闭路径通过其面板尺寸效果在尺寸契约中见证（TestAbnormalTeardownRestoresPaneGeometry）；服务端优雅关闭是连接支柱的另一份契约。管道丢失的错误帧在本包中没有见证（见折叠附件）。`,
  },
  scripts: [t0, t1],
} satisfies L2;
