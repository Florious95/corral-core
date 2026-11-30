import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-resizing-the-phone-redraws-the-cli-and-leaving-restores-the-pane';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/every-viewer-of-a-pane-is-told-how-many-phones-and-desktops-watch-it.md',
  title: {
    en: 'Whenever a viewer starts or stops mirroring a pane, every remaining viewer of that pane receives the current count of mobile and desktop subscriptions',
    zh: '每当有观看者开始或停止镜像某个面板，该面板剩余的每个观看者都会收到当前手机端与桌面端订阅的数量',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}. Tentative: no test exercises the server's presence bookkeeping.

**Trigger / Input**
- A subscription becomes live (after its first snapshot has been queued) with \`client_type\` \`mobile\` or \`desktop\`.
- Any counted subscription for the same ref is torn down (unsubscribe, connection close, pipe end, server close).

**State / Branches**
- Admission: the subscription joins the ref's presence set and every connection holding a counted subscription for that ref, the newcomer included, receives one \`presence_update\`.
- Removal: the subscription leaves the set and every connection still in the set receives one \`presence_update\`; when the set becomes empty nobody is told.
- A subscription without \`client_type\` (older clients): never counted and never triggers a frame, neither on admission nor on removal.
- A teardown that races ahead of admission: the subscription is marked removed and is never admitted afterwards.

**Boundary Rules**
- \`presence_update\` payload: \`ref\`, \`has_mobile\`, \`mobile_count\`, \`desktop_count\`; \`has_mobile\` equals \`mobile_count\` > 0. \`desktop\` counts as desktop, any other accepted type as mobile.
- Counts are subscriptions, not devices; one connection holds at most one subscription per ref.
- Each subscription is admitted at most once and removed at most once.

**Expected Output / Refusal**
- A (mobile) subscribes: A receives \`{has_mobile: true, mobile_count: 1, desktop_count: 0}\`.
- B (desktop) subscribes to the same ref: A and B each receive \`{true, 1, 1}\`.
- A unsubscribes: B receives \`{false, 0, 1}\`; A receives nothing further for that ref.
- C subscribes without \`client_type\`: no \`presence_update\` is sent to anyone.

**Primary witness**: none. No test in the api package refers to presence; the codec's own validation of the frame does not exercise admission, removal or fan-out.`,
    zh: `细化 ${parent}，回答 ${scenario}。待定：没有任何测试触达服务端的在场记账。

**触发与输入**
- 一个带 \`client_type\`（\`mobile\` 或 \`desktop\`）的订阅成为活订阅（其首帧快照已入队之后）。
- 同一 ref 上任何被计数的订阅被拆除（退订、连接关闭、管道结束、服务端关闭）。

**状态与分支**
- 登记：订阅加入该 ref 的在场集合，持有该 ref 被计数订阅的每个连接（包括新加入者）各收到一帧 \`presence_update\`。
- 移除：订阅离开集合，仍在集合中的每个连接各收到一帧 \`presence_update\`；集合变空时不通知任何人。
- 不带 \`client_type\` 的订阅（老客户端）：从不计数，登记与移除时都不触发帧。
- 拆除抢在登记之前：订阅被标为已移除，之后也不会再被登记。

**边界约束**
- \`presence_update\` 负载：\`ref\`、\`has_mobile\`、\`mobile_count\`、\`desktop_count\`；\`has_mobile\` 等于 \`mobile_count\` > 0。\`desktop\` 计为桌面端，其他被接受的类型计为手机端。
- 计数的是订阅而不是设备；一个连接对同一 ref 至多一个订阅。
- 每个订阅至多登记一次、至多移除一次。

**预期输出与拒收条件**
- A（mobile）订阅：A 收到 \`{has_mobile: true, mobile_count: 1, desktop_count: 0}\`。
- B（desktop）订阅同一 ref：A 与 B 各收到 \`{true, 1, 1}\`。
- A 退订：B 收到 \`{false, 0, 1}\`；A 不再收到该 ref 的任何在场帧。
- C 不带 \`client_type\` 订阅：不向任何人发送 \`presence_update\`。

**主见证**：无。api 包中没有任何测试涉及在场；编解码器对该帧的校验不触达登记、移除与扇出。`,
  },
} satisfies L2;
