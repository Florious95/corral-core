import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/surface_test.go';
import t1 from '@repo/server/internal/cursorprovider/adapter_fence_test.go';
import t2 from '@repo/server/internal/cursorprovider/adapter_question_loss_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Only public thought chunks of an active turn create a ThinkingCard; each phase is one segment sealed once with a legal state and end reason, and EOF marks it interrupted',
    zh: '只有活动回合中的公开思考块才会生成 ThinkingCard；每个阶段是一个只封闭一次、状态与结束原因合法的段，EOF 时标为中断',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route reaches the provider at f41ed2682.

**Trigger / Input**
- session/update with sessionUpdate "agent_thought_chunk" and content \`{type:"text", text}\`, while a turn is active; turn boundaries from message chunks, tool calls, the prompt result and native loss.

**State / Branches**
- A thought chunk without text content, or with no active turn, is a FallbackRawCard "cursor.agent_thought_chunk", never thinking. An empty text creates no card. The disclosure policy is asked with "cursor.agent_thought_chunk" for every chunk.
- The first chunk of a phase opens a segment: a ThinkingCard with a new segment_id, the instance and turn ids, source "provider_public", state "streaming" and started_at. Later chunks of the same phase append to it (same card_id, higher revision).
- Sealing (only a streaming segment of that turn changes): an assistant message chunk → "completed"/"text_boundary"; the first tool_call of the turn → "completed"/"tool_boundary"; the prompt result → "completed"/"turn_finished"; stopReason "cancelled" → "cancelled"/"user_cancel"; a native RPC error → "failed"/"native_error"; native loss with an active turn → "interrupted"/"transport_lost".
- Sealing an already sealed segment returns it unchanged; a chunk after sealing opens a new segment with a new card_id.

**Boundary Rules**
- Legal pairs only: completed with text_boundary, tool_boundary or turn_finished; cancelled with user_cancel; interrupted with transport_lost, instance_replaced or timeout; failed with native_error. Any other pair, or a turn id that is not a UUID, is refused.
- text_preview holds the first 4096 characters; preview_complete is true only when the whole text fits, and otherwise content_resource points at the archived full text. A segment holds at most 64 MiB of text, else the resource-budget error. ended_at is never before started_at.
- A chunk queued for the old turn keeps the old turn's id even when its projection is slow; the next turn cannot start until it lands.

**Expected Output / Refusal**
- Empty chunk: no card. "public " then "thought": the same card with text_preview "public thought". Seal interrupted/transport_lost: state "interrupted". Seal completed/turn_finished afterwards: same revision, still "interrupted". A new chunk "new public phase": a different card_id. A 4097-character chunk on a new turn: preview_complete false and content_resource set.
- Through the adapter: a turn with one thought and a tool call ends with a completed ThinkingCard of that turn; a cancelled turn's thought ends "cancelled"; a peer exiting mid-turn leaves the committed thought "interrupted"; a slow thought of turn 1 still carries turn 1's id.

**Primary witness**: TestThinkingTruthfulBoundariesAndDowngrade, TestAdapterDoesNotRebindQueuedThoughtToNextTurn, TestAdapterCancellationNeedsNativeCancelledResult and TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt, all GREEN in both ledger runs. No case seals with failed/native_error or with text_boundary through a message chunk.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由能到达该提供者。

**触发与输入**
- 回合进行期间，sessionUpdate 为 "agent_thought_chunk"、内容为 \`{type:"text", text}\` 的 session/update；来自消息块、工具调用、提示结果与原生连接丢失的回合边界。

**状态与分支**
- 不含文本内容或不在活动回合中的思考块成为 "cursor.agent_thought_chunk" 降级卡片，绝不成为思考卡片。空文本不产生卡片。每个思考块都以 "cursor.agent_thought_chunk" 询问披露策略。
- 一个阶段的第一个块开启一个段：一张 ThinkingCard，带新的 segment_id、实例与回合 id、source 为 "provider_public"、state 为 "streaming" 以及 started_at。同一阶段的后续块追加到其中（card_id 不变，revision 更高）。
- 封闭（只有该回合正在 streaming 的段会改变）：助手消息块 → "completed"/"text_boundary"；回合的第一次 tool_call → "completed"/"tool_boundary"；提示结果 → "completed"/"turn_finished"；stopReason "cancelled" → "cancelled"/"user_cancel"；原生 RPC 错误 → "failed"/"native_error"；有活动回合时原生连接丢失 → "interrupted"/"transport_lost"。
- 封闭已经封闭的段时原样返回；封闭之后的新块开启一个 card_id 不同的新段。

**边界约束**
- 只允许合法组合：completed 配 text_boundary、tool_boundary 或 turn_finished；cancelled 配 user_cancel；interrupted 配 transport_lost、instance_replaced 或 timeout；failed 配 native_error。其他组合，或不是 UUID 的回合 id，都被拒绝。
- text_preview 保留前 4096 个字符；只有全文都放得下时 preview_complete 才为 true，否则 content_resource 指向归档的全文。一个段最多 64 MiB 文本，否则为资源预算错误。ended_at 不早于 started_at。
- 为旧回合排队的块即使投影缓慢也保留旧回合的 id；它落定之前下一个回合无法开始。

**预期输出与拒收条件**
- 空块：没有卡片。"public " 再 "thought"：同一张卡片，text_preview 为 "public thought"。以 interrupted/transport_lost 封闭：state 为 "interrupted"。之后再以 completed/turn_finished 封闭：revision 不变，仍为 "interrupted"。新块 "new public phase"：card_id 不同。新回合上 4097 个字符的块：preview_complete 为 false，设置了 content_resource。
- 经由适配器：一个含一段思考与一次工具调用的回合，以该回合 completed 的 ThinkingCard 结束；被取消回合的思考以 "cancelled" 结束；对端在回合中途退出时已提交的思考为 "interrupted"；第 1 回合缓慢的思考仍带第 1 回合的 id。

**主见证**：TestThinkingTruthfulBoundariesAndDowngrade、TestAdapterDoesNotRebindQueuedThoughtToNextTurn、TestAdapterCancellationNeedsNativeCancelledResult 与 TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt，两次账本运行中均为绿。没有用例以 failed/native_error 封闭，也没有用例经由消息块以 text_boundary 封闭。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
