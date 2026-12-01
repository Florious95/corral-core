import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/interaction_race_test.go';
import t1 from '@repo/server/internal/cursorprovider/reply_guard_test.go';
import t2 from '@repo/server/internal/cursorprovider/interactions_test.go';
import t3 from '@repo/server/internal/cursorprovider/adapter_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-decision-is-accepted-once-rechecked-at-write-and-confirmed-only-by-native-evidence.md',
  title: {
    en: 'A human decision is accepted once under host authority, rechecked just before its reply is written, and recorded as delivered only on native evidence; transport loss turns unconfirmed deliveries into unknown',
    zh: '人的决定在主机授权下只受理一次，写出答复前再复核一次，只有原生证据才记为已送达；连接丢失时未确认的送达变为未知',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only. Building approvals and questionnaires, and mapping a decision to the native reply, are their own contracts.

**Trigger / Input**
- Decide(decision, authority): decision \`{operation_id, session_id, interaction_id, expected_instance_id, expected_revision, action, answers?}\`; authority \`{Input, Approve, CurrentWriter, Recheck}\` derived by the host, never from client JSON.
- The encoded native reply at the moment its first byte is about to be written; terminal tool results; the prompt's cancelled result; transport loss.

**State / Branches**
- Not the current writer, wrong session, wrong instance or a non-UUID operation id: the forbidden error. Recheck failing: its error (the adapter's Recheck also fails once the native client has failed). A questionnaire without Input, or an approval without Approve: forbidden. No owner yet (handshake not done): the conflict error.
- Idempotency: an operation id already used with the same decision digest and target returns the stored card (with the outcome-unknown error if that operation's decision is not the settled one); with a different digest or target it is a conflict.
- A new operation on an interaction that is no longer pending or already settled: "cursor provider: interaction resolved". expected_revision different from the card's revision: conflict. At or after expires_at: "cursor provider: interaction expired". An invalid answer: the invalid-answer error.
- Accepted: the operation is persisted, the interaction is settled exactly once (concurrent decisions: one wins, the rest get "interaction resolved"), the card gets a new revision and is published, and the native reply is released. A questionnaire shows its human state ("answered", "skipped", "cancelled") with native_delivery "pending"; an approval stays "pending".
- Write-time guard: just before the reply's first byte, an affirmative reply is refused when expires_at has passed ("interaction expired") or the decision's Recheck now fails; the write does not happen and the binding fails with delivery unknown. Replies whose outcome is "cancelled" or "rejected" are always allowed.
- Confirmation: a settled permission whose tool call later ends "completed" or "failed" with explicit evidence is confirmed (allow_once needs success or an exit code and no denial; deny needs denial evidence and no exit code); the approval becomes "allow_once" or "denied", a questionnaire's native_delivery becomes "confirmed". A native stopReason "cancelled" settles the turn's pending interactions as cancelled and confirmed.
- Transport loss: every pending or unconfirmed interaction gets native_delivery "unknown"; one that was not yet settled becomes "cancelled" (questionnaire resolution "stream_lost"); a settled human answer is kept; no reply is sent again.
- Timeout without a decision: the agent gets the cancelled outcome and the card becomes "expired".

**Boundary Rules**
- Writing a reply never counts as delivery; only the evidence above confirms it. Delivery states: not_sent, pending, unknown, confirmed.
- At most 16 interactions wait at once and 1024 may be unconfirmed; beyond that the request is answered cancelled and the owner records the resource-budget error. Through the adapter the 16-wait limit is never reached: the client's 16 reverse-request slots fail the whole binding on a 17th concurrent request first.

**Expected Output / Refusal**
- skip and cancel submitted concurrently on one questionnaire: exactly one succeeds and the other gets "interaction resolved"; the native reply is released; after transport loss the stored questionnaire has native_delivery "unknown" and a state other than "pending".
- An answered questionnaire whose reply is written after the clock moved 3 minutes ahead: the write returns 0 bytes with "interaction expired" and nothing reaches the destination; after transport loss native_delivery is "unknown".
- A plan approved with a Recheck that later starts failing: the affirmative reply is refused at write with the forbidden error, while a cancelled reply for the same id passes.
- A permission denied: the card says "pending"; repeating the same decision returns the same card_id; another operation with allow_once gets "interaction resolved"; confirming the delivery makes the approval "denied".
- Through the adapter: allow_once leaves the card "pending" until the tool's completed result with exitCode 0 arrives, then a card with state "allow_once" is published.

**Primary witness**: TestQuestionnaireCASAndTransportUnknown, TestDelayedQuestionAnswerRechecksDeadlineBeforeAnyWrite, TestReplyGuardRechecksAuthorityAndAllowsHostCancellation, TestPermissionOpaqueSelectionAndConfirmation and TestAdapterPermissionReplyAndTypedNativeResult, all GREEN in both ledger runs. No case covers the forbidden branches, a revision conflict, a deny confirmed by a tool result, the timeout, or turn cancellation of a pending interaction.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层。审批与问卷的构建、以及把决定映射为原生答复，各有自己的契约。

**触发与输入**
- Decide(decision, authority)：decision 为 \`{operation_id, session_id, interaction_id, expected_instance_id, expected_revision, action, answers?}\`；authority 为 \`{Input, Approve, CurrentWriter, Recheck}\`，由主机推导，从不来自客户端 JSON。
- 编码后的原生答复在第一个字节即将写出的那一刻；工具的终态结果；提示的取消结果；连接丢失。

**状态与分支**
- 不是当前写者、会话不对、实例不对或操作 id 不是 UUID：禁止错误。Recheck 失败：返回其错误（原生客户端失败后，适配器的 Recheck 也会失败）。问卷而无 Input、审批而无 Approve：禁止。还没有所有者（握手未完成）：冲突错误。
- 幂等：已用过的操作 id、决定摘要与目标都相同时返回已存的卡片（若该操作并非已结算的那个决定，另附结果未知错误）；摘要或目标不同则为冲突。
- 交互已不在等待中或已结算时提交新操作："cursor provider: interaction resolved"。expected_revision 与卡片的 revision 不同：冲突。到达或超过 expires_at："cursor provider: interaction expired"。答案非法：非法答案错误。
- 受理：持久化该操作，交互恰好结算一次（并发决定只有一个胜出，其余得到 "interaction resolved"），卡片获得新的 revision 并发布，原生答复被放行。问卷显示人的状态（"answered"、"skipped"、"cancelled"），native_delivery 为 "pending"；审批保持 "pending"。
- 写出时守卫：在答复第一个字节写出前，若 expires_at 已过（"interaction expired"）或该决定的 Recheck 此刻失败，肯定性答复被拒绝；不发生写入，绑定以送达未知失败。结果为 "cancelled" 或 "rejected" 的答复始终放行。
- 确认：已结算的权限，其工具调用之后以 "completed" 或 "failed" 结束并带明确证据时被确认（allow_once 需要成功或退出码且没有拒绝证据；deny 需要拒绝证据且没有退出码）；审批变为 "allow_once" 或 "denied"，问卷的 native_delivery 变为 "confirmed"。原生 stopReason "cancelled" 把该回合待处理的交互结算为已取消且已确认。
- 连接丢失：每个等待中或未确认的交互 native_delivery 变为 "unknown"；尚未结算的变为 "cancelled"（问卷 resolution 为 "stream_lost"）；已结算的人的答复保留；不会再次发送答复。
- 超时且无决定：代理得到取消结果，卡片变为 "expired"。

**边界约束**
- 写出答复从不算作送达；只有上述证据才能确认。送达状态：not_sent、pending、unknown、confirmed。
- 同时最多 16 个交互在等待，最多 1024 个未确认；超出时以取消答复该请求，所有者记录资源预算错误。经由适配器时永远到不了 16 个等待的上限：第 17 个并发反向请求到达时，客户端的 16 个反向请求槽位已满，整个绑定随即失败。

**预期输出与拒收条件**
- 对同一份问卷并发提交 skip 与 cancel：恰好一个成功，另一个得到 "interaction resolved"；原生答复被放行；连接丢失后存储的问卷 native_delivery 为 "unknown"，状态不是 "pending"。
- 时钟拨快 3 分钟后才写出的已作答问卷答复：写入返回 0 字节与 "interaction expired"，目的端没有收到任何内容；连接丢失后 native_delivery 为 "unknown"。
- 以之后会开始失败的 Recheck 批准一个计划：肯定性答复在写出时以禁止错误被拒绝，而同一 id 的取消答复可以通过。
- 拒绝一个权限：卡片显示 "pending"；重复同一决定返回同一个 card_id；另一个操作以 allow_once 提交得到 "interaction resolved"；确认送达后审批变为 "denied"。
- 经由适配器：allow_once 之后卡片保持 "pending"，直到工具以 exitCode 0 的 completed 结果到达，随后发布一张状态为 "allow_once" 的卡片。

**主见证**：TestQuestionnaireCASAndTransportUnknown、TestDelayedQuestionAnswerRechecksDeadlineBeforeAnyWrite、TestReplyGuardRechecksAuthorityAndAllowsHostCancellation、TestPermissionOpaqueSelectionAndConfirmation 与 TestAdapterPermissionReplyAndTypedNativeResult，两次账本运行中均为绿。没有用例覆盖禁止分支、revision 冲突、由工具结果确认的 deny、超时，或回合取消对待处理交互的影响。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
