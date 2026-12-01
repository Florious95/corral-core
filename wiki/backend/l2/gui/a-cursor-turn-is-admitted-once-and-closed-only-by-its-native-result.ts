import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/adapter_test.go';
import t1 from '@repo/server/internal/cursorprovider/adapter_fence_test.go';
import t2 from '@repo/server/internal/cursorprovider/adapter_question_loss_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-cursor-turn-is-admitted-once-and-closed-only-by-its-native-result.md',
  title: {
    en: 'A Cursor turn is admitted once as a durable operation, never resent, cancelled only by its native result, and closed only after the native response and the notification barrier',
    zh: 'Cursor 的回合作为持久操作只受理一次、从不重发、只由原生结果确认取消，并且只在原生响应与通知屏障之后关闭',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route reaches the provider at f41ed2682.

**Trigger / Input**
- BeginPrompt(ctx, expectedInstanceID, operationID, text); Cancel(ctx, expectedInstanceID); Operation(id); the native session/prompt result and session/update notifications.

**State / Branches**
- BeginPrompt refuses with the invalid-message error a non-UUID operation id or a text that is empty, not valid UTF-8 or above 16 MiB; a closed instance gives the closed error; an expected instance that is not the current one gives the conflict error ("cursor provider: revision/instance/operation conflict").
- The same operation id again: the stored operation is returned and nothing is sent; with a different text digest or instance it is a conflict. A new operation while another turn is active, the state is not Ready, or the client has failed: conflict.
- Admission persists \`{operation_id, instance_id, turn_id, digest, phase:"pending"}\` before sending session/prompt with \`{"sessionId":<native>,"prompt":[{"type":"text","text":…}]}\`; the caller's context does not bound the native prompt.
- The first thought, message or tool update of the turn moves the state to Streaming (reason turn_started) and the phase to running.
- Native response: phase finishing, then the notification barrier must pass within 3 s and the turn must still be the active one. stopReason "end_turn", "cancelled", "max_tokens", "max_turn_requests" or "refusal" completes it (phase completed, stop_reason as given); any other stopReason also completes it but adds a fallback card with provider_type "cursor.stop_reason". A native RPC error gives phase failed, stop_reason "native_error", and a fallback "cursor.rpc_error". A response without stopReason makes the phase unknown and fails the binding. Then the state returns to Ready with reason turn_finished, or aborted for "cancelled".
- No terminal response, a failed barrier, a projection error or a replaced turn: phase unknown (not_executed when nothing proves the write started), an operation event, and the client is closed.
- Cancel admits one intent: phase cancelling, persisted. session/cancel \`{"sessionId":<native>}\` is sent only after every byte of the prompt request reached the transport and only if the same turn is still cancelling. Repeated Cancel is a no-op; Cancel after finishing, unknown or not_executed, or with no active turn, is a conflict. Only stopReason "cancelled" ends the turn as cancelled; it also cancels the turn's pending interactions.
- Native loss: pending, running, cancelling and finishing operations read back as unknown through Operation (also for an operation of a replaced instance); the state becomes Terminated with reason exited (EOF), protocol_failed (invalid message) or transport_lost; the active turn is cleared; the prompt is never resent.

**Boundary Rules**
- At most one active turn per instance. A notification still being committed for the old turn keeps the old turn active, so the next BeginPrompt is a conflict until it lands.
- Events go to a bounded host stream of 64; a full stream fails the binding with the backpressure error instead of dropping an event.
- Operation phases: pending, running, cancelling, finishing, completed, failed, unknown, not_executed. State words: Spawn, Handshake, Ready, Streaming, Terminated.

**Expected Output / Refusal**
- A turn with a thought, a tool call that ends with exit code 7, a message and stopReason "end_turn": operation completed with stop_reason "end_turn", no active turn, a completed ThinkingCard of that turn and a failed ToolExecutionCard with exit_code 7. BeginPrompt with the same id and text returns the same turn id and the peer saw one prompt; the same id with text "different" is a conflict.
- While the disclosure check of the old turn's thought is held, a second BeginPrompt is a conflict and the active turn is still the first; released, the turn completes and its thinking card keeps the first turn id.
- Cancel during a turn: the peer receives session/cancel, the turn is still active; after the peer answers stopReason "cancelled", stop_reason is "cancelled" and a ThinkingCard ends cancelled.
- The peer exits after one public thought: Done closes, Operation reads unknown, a ThinkingCard ends interrupted, the state is Terminated, and exactly one prompt was sent.

**Primary witness**: TestAdapterHandshakeToolThinkingAndDurableIdempotency, TestAdapterDoesNotRebindQueuedThoughtToNextTurn, TestAdapterCancellationNeedsNativeCancelledResult and TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt, all GREEN in both ledger runs. No case drives a native RPC error, an unknown stopReason, a missing stopReason, a failed barrier or a full event stream.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由能到达该提供者。

**触发与输入**
- BeginPrompt(ctx, expectedInstanceID, operationID, text)；Cancel(ctx, expectedInstanceID)；Operation(id)；原生的 session/prompt 结果与 session/update 通知。

**状态与分支**
- BeginPrompt 对非 UUID 的操作 id，或为空、不是合法 UTF-8、超过 16 MiB 的文本，以非法消息错误拒绝；实例已关闭时为已关闭错误；预期实例不是当前实例时为冲突错误（"cursor provider: revision/instance/operation conflict"）。
- 再次使用同一操作 id：返回已存的操作，不发送任何内容；文本摘要或实例不同则为冲突。已有回合在进行、状态不是 Ready 或客户端已失败时提交新操作：冲突。
- 受理时先持久化 \`{operation_id, instance_id, turn_id, digest, phase:"pending"}\`，再发送 session/prompt，参数为 \`{"sessionId":<原生 id>,"prompt":[{"type":"text","text":…}]}\`；调用方的上下文不限制原生提示的寿命。
- 本回合第一条思考、消息或工具更新使状态变为 Streaming（原因 turn_started），阶段变为 running。
- 原生响应到达：阶段变为 finishing，然后通知屏障必须在 3 秒内通过，且该回合仍是活动回合。stopReason 为 "end_turn"、"cancelled"、"max_tokens"、"max_turn_requests" 或 "refusal" 时完成（阶段 completed，stop_reason 照录）；其他 stopReason 同样完成，但另加一张 provider_type 为 "cursor.stop_reason" 的降级卡片。原生 RPC 错误使阶段为 failed、stop_reason 为 "native_error"，并加一张 "cursor.rpc_error" 降级卡片。不带 stopReason 的响应使阶段为 unknown 并让绑定失败。之后状态回到 Ready，原因为 turn_finished，"cancelled" 时为 aborted。
- 没有终态响应、屏障失败、投影出错或回合已被替换：阶段为 unknown（没有证据表明写出已开始时为 not_executed），发出一个操作事件，并关闭客户端。
- Cancel 只登记一次意图：阶段变为 cancelling 并持久化。session/cancel \`{"sessionId":<原生 id>}\` 只在提示请求的每个字节都到达传输之后、且同一回合仍处于 cancelling 时才发送。重复 Cancel 不做任何事；在 finishing、unknown 或 not_executed 之后，或没有活动回合时 Cancel，为冲突。只有 stopReason "cancelled" 才使回合以取消结束；它同时取消该回合待处理的交互。
- 原生连接丢失：处于 pending、running、cancelling、finishing 的操作经 Operation 读出为 unknown（被替换实例的操作也是如此）；状态变为 Terminated，原因为 exited（EOF）、protocol_failed（非法消息）或 transport_lost；清除活动回合；提示从不重发。

**边界约束**
- 每个实例最多一个活动回合。旧回合仍在提交的通知使旧回合保持活动，在它落定之前下一次 BeginPrompt 为冲突。
- 事件进入容量为 64 的主机流；流满时绑定以回压错误失败，而不是丢弃事件。
- 操作阶段：pending、running、cancelling、finishing、completed、failed、unknown、not_executed。状态词：Spawn、Handshake、Ready、Streaming、Terminated。

**预期输出与拒收条件**
- 一个回合包含一段思考、一次以退出码 7 结束的工具调用、一条消息与 stopReason "end_turn"：操作 completed、stop_reason 为 "end_turn"、没有活动回合，有一张该回合 completed 的 ThinkingCard 和一张 failed、exit_code 为 7 的 ToolExecutionCard。以同一 id 与文本再次 BeginPrompt 返回同一回合 id，对端只看到一次提示；同一 id 配文本 "different" 为冲突。
- 旧回合思考的披露检查被挂起期间，第二次 BeginPrompt 为冲突，活动回合仍是第一个；放行后回合完成，其思考卡片保留第一个回合的 id。
- 回合中 Cancel：对端收到 session/cancel，回合仍是活动的；对端答复 stopReason "cancelled" 后，stop_reason 为 "cancelled"，一张 ThinkingCard 以 cancelled 结束。
- 对端在一段公开思考后退出：Done 关闭，Operation 读出 unknown，一张 ThinkingCard 以 interrupted 结束，状态为 Terminated，且只发送过一次提示。

**主见证**：TestAdapterHandshakeToolThinkingAndDurableIdempotency、TestAdapterDoesNotRebindQueuedThoughtToNextTurn、TestAdapterCancellationNeedsNativeCancelledResult 与 TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt，两次账本运行中均为绿。没有用例驱动原生 RPC 错误、未知 stopReason、缺少 stopReason、屏障失败或事件流已满。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
