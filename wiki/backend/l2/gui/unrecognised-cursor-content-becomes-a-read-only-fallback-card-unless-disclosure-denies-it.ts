import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/mapper_test.go';
import t1 from '@repo/server/internal/cursorprovider/surface_test.go';
import t2 from '@repo/server/internal/cursorprovider/adapter_question_loss_test.go';
import t3 from '@repo/server/internal/cursorprovider/interactions_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/unrecognised-cursor-content-becomes-a-read-only-fallback-card-unless-disclosure-denies-it.md',
  title: {
    en: 'Unrecognised, invalid or oversized Cursor content becomes a read-only FallbackRawCard that keeps the exact bytes, a disclosure denial is an error rather than a card, and an older reader sees new card types downgraded without side effects',
    zh: '无法识别、非法或过大的 Cursor 内容成为保留原始字节的只读 FallbackRawCard，披露拒绝是错误而不是卡片，旧版读者看到新卡片类型的降级显示且没有副作用',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route reaches the provider at f41ed2682.

**Trigger / Input**
- A fallback request with a provider type, the raw bytes and a reason; the per-reader projection of a card with the reader's thinking and questionnaire capabilities.

**State / Branches**
- The disclosure policy is asked first with the provider type and the raw bytes; a denial returns "cursor provider: disclosure not authorized" and produces no card.
- reason must be one of "unsupported", "invalid", "oversized", "capability_unavailable", else the request fails.
- The raw bytes are archived exactly (media type "application/json" when they are valid JSON, else "application/octet-stream"); the card is a FallbackRawCard with summary "Provider content (read-only)", raw_resource pointing at the archive, and body \`{provider_type, reason, text_preview}\`.
- Where the adapter asks for one: a notification other than session/update and cursor/update_todos (provider type = the method); session/update params above 1 MiB ("cursor.session_update", oversized); an update that is not an object or has no sessionUpdate ("cursor.session_update", invalid); a message chunk without text content ("cursor.agent_message_chunk" or "cursor.user_message_chunk", unsupported); a thought chunk without text content or outside a turn ("cursor.agent_thought_chunk", unsupported); any other sessionUpdate kind ("cursor.<kind>", unsupported); a native RPC error or an unlisted stopReason at the end of a turn ("cursor.rpc_error", "cursor.stop_reason").
- Per-reader projection: a ThinkingCard for a reader without the thinking capability, or a QuestionnaireCard for a reader without the questionnaire capability, becomes a FallbackRawCard with the same card_id, locator, revision and session, provider_type "ThinkingCard" or "QuestionnaireCard", reason "capability_unavailable", text_preview the thinking text or "Read-only content requires a compatible client", and raw_resource the archived original card. Every other card, and every capable reader, gets the card unchanged. A card of another session is the forbidden error.

**Boundary Rules**
- text_preview is the first 4096 characters of the raw bytes; when the provider type is longer than 128 characters the preview starts with "Provider type: " and its first 1024 characters; an empty record reads "Provider returned an empty record". provider_type keeps the first 128 characters.
- The archive holds at most 64 MiB per blob; a projection error (denial, full archive) fails the binding instead of dropping the content.
- The per-reader projection never answers, cancels or changes a questionnaire or a thought segment, and leaks no 1.1 field (no segment_id).

**Expected Output / Refusal**
- 1 MiB plus one byte of "x" as provider type "future", reason "oversized": a FallbackRawCard whose archived blob equals the input byte for byte and whose preview is not empty.
- With a policy that denies everything, a fallback of "secret" is the disclosure error.
- A public thought projected for a reader without thinking: type FallbackRawCard, same card_id and revision, and no "segment_id" in its JSON.
- A pending questionnaire projected for a reader without questionnaires: a FallbackRawCard, while the native request is still unanswered (in the interaction owner and through the adapter).

**Primary witness**: TestFallbackIsLosslessAndDisclosureIsNotBypassed, TestThinkingTruthfulBoundariesAndDowngrade, TestQuestionnaireOldViewerDoesNotCancelAndAnswersValidate and TestAdapterQuestionnaireWireAndLegacyObserver, all GREEN in both ledger runs. No case asserts the adapter-level fallbacks for unknown notifications, unknown update kinds, RPC errors or unlisted stop reasons.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由能到达该提供者。

**触发与输入**
- 一次降级请求，带提供者类型、原始字节与原因；按读者的思考能力与问卷能力对某张卡片做的投影。

**状态与分支**
- 先以提供者类型与原始字节询问披露策略；拒绝时返回 "cursor provider: disclosure not authorized"，不产生卡片。
- reason 必须是 "unsupported"、"invalid"、"oversized"、"capability_unavailable" 之一，否则请求失败。
- 原始字节被原样归档（是合法 JSON 时媒体类型为 "application/json"，否则为 "application/octet-stream"）；卡片为 FallbackRawCard，summary 为 "Provider content (read-only)"，raw_resource 指向该归档，body 为 \`{provider_type, reason, text_preview}\`。
- 适配器请求降级的位置：session/update 与 cursor/update_todos 之外的通知（提供者类型即方法名）；超过 1 MiB 的 session/update 参数（"cursor.session_update"，oversized）；不是对象或缺少 sessionUpdate 的更新（"cursor.session_update"，invalid）；不含文本内容的消息块（"cursor.agent_message_chunk" 或 "cursor.user_message_chunk"，unsupported）；不含文本内容或不在回合内的思考块（"cursor.agent_thought_chunk"，unsupported）；其他任何 sessionUpdate 类型（"cursor.<类型>"，unsupported）；回合结束时的原生 RPC 错误或不在列表中的 stopReason（"cursor.rpc_error"、"cursor.stop_reason"）。
- 按读者投影：没有思考能力的读者看到的 ThinkingCard、没有问卷能力的读者看到的 QuestionnaireCard，变成 card_id、locator、revision 与会话都不变的 FallbackRawCard，provider_type 为 "ThinkingCard" 或 "QuestionnaireCard"，原因为 "capability_unavailable"，text_preview 为思考文本或 "Read-only content requires a compatible client"，raw_resource 为归档的原卡片。其他卡片、以及具备能力的读者，得到原卡片。其他会话的卡片为禁止错误。

**边界约束**
- text_preview 是原始字节的前 4096 个字符；提供者类型超过 128 个字符时，预览以 "Provider type: " 加其前 1024 个字符开头；空记录显示为 "Provider returned an empty record"。provider_type 保留前 128 个字符。
- 每个归档对象最多 64 MiB；投影出错（披露拒绝、归档已满）时绑定失败，而不是丢弃内容。
- 按读者投影从不回答、取消或修改问卷与思考段，也不泄露 1.1 的字段（没有 segment_id）。

**预期输出与拒收条件**
- 以提供者类型 "future"、原因 "oversized" 降级 1 MiB 加一个字节的 "x"：一张 FallbackRawCard，归档对象与输入逐字节相等，预览不为空。
- 策略拒绝一切时，降级 "secret" 得到披露错误。
- 为没有思考能力的读者投影一段公开思考：类型为 FallbackRawCard，card_id 与 revision 不变，其 JSON 中没有 "segment_id"。
- 为没有问卷能力的读者投影一份待处理问卷：得到 FallbackRawCard，而原生请求仍未被回答（在交互所有者层面与经由适配器都如此）。

**主见证**：TestFallbackIsLosslessAndDisclosureIsNotBypassed、TestThinkingTruthfulBoundariesAndDowngrade、TestQuestionnaireOldViewerDoesNotCancelAndAnswersValidate 与 TestAdapterQuestionnaireWireAndLegacyObserver，两次账本运行中均为绿。没有用例断言适配器层面对未知通知、未知更新类型、RPC 错误或不在列表中的 stopReason 的降级。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
