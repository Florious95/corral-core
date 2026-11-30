import structured from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import { Start } from '@repo/server/internal/cursorprovider/adapter.go';
import { NewMapper } from '@repo/server/internal/cursorprovider/mapper.go';
import { NewInteractions } from '@repo/server/internal/cursorprovider/interactions.go';
import { OpenStore } from '@repo/server/internal/cursorprovider/store.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A Cursor turn becomes thinking, tool, approval, question and fallback cards and closes only on native evidence',
    zh: 'Cursor 的一个回合变成思考、工具、审批、提问与降级卡片，并且只由原生证据关闭',
  },
  text: {
    en: `Tentative: at f41ed2682 no daemon route, CLI command or client reaches the Cursor provider; only host-seam fixture tests drive it, so no user can take this journey yet. Validates ${structured}.

**Executor**: white-box tests of the provider over an in-memory pipe against a fixture ACP peer that never runs a model: TestAdapterHandshakeToolThinkingAndDurableIdempotency, TestAdapterPermissionReplyAndTypedNativeResult, TestAdapterQuestionnaireWireAndLegacyObserver, TestAdapterCancellationNeedsNativeCancelledResult, TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt and TestAdapterDoesNotRebindQueuedThoughtToNextTurn. All GREEN in both ledger runs.

**What a pass requires**: one durable operation per prompt that is never resent; a thinking card sealed at each boundary; a tool card whose status follows the output's evidence, not the word completed; a two-choice approval that stays pending until a correlated tool result confirms it; a questionnaire answered with mapped native option ids while an old reader only sees a read-only downgrade; a turn closed only by the native prompt result; native loss turning the operation unknown and the thinking interrupted.

**Code this scenario drives that no import can name**: the adapter's BeginPrompt, Cancel, Decide, Operation and ProjectForCapabilities methods, the mapper's tool and thinking projections, and the interaction owner's Handle, Submit and Confirm methods.

**What this track cannot prove**: the real Cursor agent's update shapes beyond fixtures, the extension methods cursor/update_todos, cursor/task and cursor/generate_image (no case), and any phone rendering or network delivery (no route exists).`,
    zh: `待定：在 f41ed2682 上，没有任何守护进程路由、命令行或客户端能到达 Cursor 提供者；只有主机接口层的夹具测试驱动它，因此还没有用户能走这条旅程。验证 ${structured}。

**执行者**：提供者的白盒测试，通过内存管道连接一个从不运行模型的夹具 ACP 对端：TestAdapterHandshakeToolThinkingAndDurableIdempotency、TestAdapterPermissionReplyAndTypedNativeResult、TestAdapterQuestionnaireWireAndLegacyObserver、TestAdapterCancellationNeedsNativeCancelledResult、TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt 与 TestAdapterDoesNotRebindQueuedThoughtToNextTurn。两次账本运行均为绿。

**通过条件**：每次提示一个持久操作，且从不重发；思考卡片在每个边界被封闭；工具卡片的状态取决于输出中的证据，而不是 completed 这个词；二选一审批在相关工具结果确认之前保持待处理；问卷以映射后的原生选项 id 作答，旧版读者只看到只读降级；回合只由原生提示结果关闭；原生连接丢失时操作变为未知、思考变为中断。

**本场景驱动、但无法通过导入命名的代码**：适配器的 BeginPrompt、Cancel、Decide、Operation 与 ProjectForCapabilities 方法，映射器的工具与思考投影，以及交互所有者的 Handle、Submit 与 Confirm 方法。

**本轨道无法证明的内容**：真实 Cursor 代理在夹具之外的更新形状，扩展方法 cursor/update_todos、cursor/task 与 cursor/generate_image（没有用例），以及任何手机渲染或网络投递（不存在路由）。`,
  },
  steps: [
    {
      en: 'With a Ready adapter, call BeginPrompt with the current instance id, a UUID operation id and a text; expect a TurnOperation in phase "pending" and, at the first update of the turn, a state of Streaming with reason turn_started.',
      zh: '在就绪的适配器上，以当前实例 id、一个 UUID 操作 id 与一段文本调用 BeginPrompt；预期得到阶段为 "pending" 的 TurnOperation，并在该回合第一条更新到达时状态变为 Streaming、原因为 turn_started。',
    },
    {
      en: 'Let the peer send agent_thought_chunk, then tool_call in_progress, then tool_call_update completed with rawOutput {"exitCode":7}; expect a ThinkingCard that is sealed completed with tool_boundary, and a ToolExecutionCard that ends failed with exit_code 7.',
      zh: '让对端依次发送 agent_thought_chunk、状态为 in_progress 的 tool_call，以及状态为 completed、rawOutput 为 {"exitCode":7} 的 tool_call_update；预期一张以 tool_boundary 封闭为 completed 的 ThinkingCard，以及一张最终为 failed、exit_code 为 7 的 ToolExecutionCard。',
    },
    {
      en: 'Let the peer send session/request_permission with one allow_once and one reject_once option; expect an ApprovalDialog in state "pending" with choices allow_once and deny and awaiting_approval true. Decide allow_once; expect the card still "pending", the peer receiving the selected opaque option id, and the card turning "allow_once" once the tool result shows exitCode 0.',
      zh: '让对端发送带一个 allow_once 与一个 reject_once 选项的 session/request_permission；预期一张状态为 "pending"、选项为 allow_once 与 deny 的 ApprovalDialog，且 awaiting_approval 为 true。以 allow_once 作出决定；预期卡片仍为 "pending"，对端收到所选的不透明选项 id，工具结果显示 exitCode 为 0 后卡片变为 "allow_once"。',
    },
    {
      en: 'Let the peer send cursor/ask_question with a single-choice and a multiple-choice question; expect a QuestionnaireCard and awaiting_input true; project it for a reader without the questionnaire capability and expect a FallbackRawCard while the peer still waits; answer it and expect state "answered", native_delivery "pending", and the peer receiving its own question and option ids.',
      zh: '让对端发送含一道单选题与一道多选题的 cursor/ask_question；预期一张 QuestionnaireCard，且 awaiting_input 为 true；为不具备问卷能力的读者投影，预期得到 FallbackRawCard，而对端仍在等待；作答后预期状态为 "answered"、native_delivery 为 "pending"，对端收到它自己的问题与选项 id。',
    },
    {
      en: 'Let the peer answer the prompt with stopReason "end_turn"; expect the operation "completed", the state Ready with reason turn_finished, and a repeated BeginPrompt with the same operation id returning that operation without a second native prompt.',
      zh: '让对端以 stopReason "end_turn" 答复提示；预期操作为 "completed"，状态为 Ready、原因为 turn_finished，以相同操作 id 再次调用 BeginPrompt 时返回该操作，且不产生第二次原生提示。',
    },
    {
      en: 'Start another turn and call Cancel; expect session/cancel on the wire only after the prompt, the turn still active until the peer answers with stopReason "cancelled", and then the thinking card sealed "cancelled" with user_cancel.',
      zh: '开始另一个回合并调用 Cancel；预期 session/cancel 只在提示之后出现在线上，回合在对端以 stopReason "cancelled" 答复之前保持活动，之后思考卡片以 user_cancel 封闭为 "cancelled"。',
    },
    {
      en: 'Start a turn and make the peer exit after one public thought; expect the instance to terminate with reason exited, the stored operation to read "unknown", the thinking card to end "interrupted", and no second prompt on the wire.',
      zh: '开始一个回合，让对端在发出一段公开思考后退出；预期实例终止、原因为 exited，存储的操作读出为 "unknown"，思考卡片以 "interrupted" 结束，线上没有第二次提示。',
    },
  ],
  drives: [Start, NewMapper, NewInteractions, OpenStore],
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
  ],
} satisfies Scenario;
