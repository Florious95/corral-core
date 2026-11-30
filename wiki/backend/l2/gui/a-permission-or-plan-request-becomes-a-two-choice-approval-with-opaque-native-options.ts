import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/interactions_test.go';
import t1 from '@repo/server/internal/cursorprovider/adapter_test.go';
import t2 from '@repo/server/internal/cursorprovider/reply_guard_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A native permission or plan request becomes a two-choice ApprovalDialog, is answered with the native option it named or a plan outcome, and is never answered with method-not-found',
    zh: '原生权限或计划请求成为二选一的 ApprovalDialog，以它自己给出的原生选项或计划结果答复，绝不以"方法不存在"答复',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only. How a decision is accepted, rechecked and confirmed is the decision contract; this one covers turning the request into a card and a decision into the native reply.

**Trigger / Input**
- A reverse request "session/request_permission" with \`toolCall {toolCallId, title}\` and \`options [{optionId, kind}]\`, or "cursor/create_plan" with \`{name, plan}\`; optional sessionId and expiresAt.
- A decision with action "allow_once" or "deny".

**State / Branches**
- The disclosure policy is asked with the method name; a denial records the error and answers \`{"outcome":{"outcome":"cancelled"}}\`. Params above 1 MiB: a fallback card (oversized) and the cancelled answer.
- Permission: toolCallId is required; every optionId must be non-empty and unique; exactly one option of kind "allow_once" and exactly one of kind "reject_once" must exist (other kinds such as allow_always are ignored). Else a fallback card (invalid) and the cancelled answer.
- Plan: plan must be non-empty, else the same fallback and cancelled answer.
- A sessionId other than the bound native session: the request is refused (fallback, cancelled answer); at the adapter, a reverse request scoped to another session also fails the binding.
- The card: ApprovalDialog with a host UUID approval_id, choices exactly ["allow_once","deny"], state "pending", expires_at, and scope_text: the tool title (default "Tool permission request", first 1980 characters) plus " (full scope attached)", or for a plan "Approve this plan only (execution permissions unchanged): <name>" (first 2048 characters). The full request params are archived as raw_resource. While it waits, the instance reports awaiting_approval true and awaiting_input false.
- Native replies: permission allow_once → \`{"outcome":{"outcome":"selected","optionId":<the allow_once optionId>}}\`, deny → the reject_once optionId; plan allow_once → \`{"outcome":{"outcome":"accepted"}}\`, deny → \`{"outcome":{"outcome":"rejected","reason":"User rejected plan"}}\`. Answers on an approval are invalid; other actions are invalid.
- Archive or persistence failure while building: the cancelled answer, no RPC error, and the owner's error is set (for a full store, the resource-budget error).

**Boundary Rules**
- Native option ids never appear in the card; only the selected one goes back to the agent.
- expires_at is 120 s after the request, or the request's expiresAt when that is earlier; a timeout answers cancelled and marks the card "expired".
- A plan answer never uses -32601; method-not-found is reserved for unknown methods.

**Expected Output / Refusal**
- Options reject_once "opaque-native-reject", allow_once "opaque-native-allow" and allow_always "never-always", decision deny: the native reply contains "opaque-native-reject" and not "never-always"; the card returned by the decision still says "pending".
- A plan "Fixture" denied: the reply contains "rejected" and not "-32601".
- Through the adapter: a permission request during a turn surfaces an ApprovalDialog, the state reports awaiting_approval and not awaiting_input, and allow_once is delivered as the selected opaque option.
- A plan request against a store with no room left: the reply is exactly the cancelled outcome with no RPC error, and the owner's error is the resource-budget error.

**Primary witness**: TestPermissionOpaqueSelectionAndConfirmation, TestPlanDenialIsNotMethodNotFound, TestAdapterPermissionReplyAndTypedNativeResult and TestPlanArchiveFailureIsTypedCancellationNotRPCFallback, all GREEN in both ledger runs. No case sends a malformed permission request, a foreign sessionId or an expiresAt.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层。决定如何被受理、复核与确认属于决定契约；本契约管把请求变成卡片、把决定变成原生答复。

**触发与输入**
- 反向请求 "session/request_permission"，带 \`toolCall {toolCallId, title}\` 与 \`options [{optionId, kind}]\`；或 "cursor/create_plan"，带 \`{name, plan}\`；可选 sessionId 与 expiresAt。
- 动作为 "allow_once" 或 "deny" 的决定。

**状态与分支**
- 以方法名询问披露策略；拒绝时记录错误，并答复 \`{"outcome":{"outcome":"cancelled"}}\`。参数超过 1 MiB：一张降级卡片（oversized）加取消答复。
- 权限：必须有 toolCallId；每个 optionId 非空且唯一；必须恰有一个 kind 为 "allow_once" 的选项和恰有一个 kind 为 "reject_once" 的选项（allow_always 等其他类型被忽略）。否则为一张降级卡片（invalid）加取消答复。
- 计划：plan 必须非空，否则同样是降级卡片加取消答复。
- sessionId 不是已绑定的原生会话：拒绝该请求（降级卡片、取消答复）；在适配器层面，作用于其他会话的反向请求还会使绑定失败。
- 卡片：ApprovalDialog，approval_id 为主机 UUID，choices 恰为 ["allow_once","deny"]，state 为 "pending"，带 expires_at；scope_text 为工具标题（默认 "Tool permission request"，前 1980 个字符）加 " (full scope attached)"，计划则为 "Approve this plan only (execution permissions unchanged): <名称>"（前 2048 个字符）。完整请求参数归档为 raw_resource。等待期间实例报告 awaiting_approval 为 true、awaiting_input 为 false。
- 原生答复：权限 allow_once → \`{"outcome":{"outcome":"selected","optionId":<allow_once 的 optionId>}}\`，deny → reject_once 的 optionId；计划 allow_once → \`{"outcome":{"outcome":"accepted"}}\`，deny → \`{"outcome":{"outcome":"rejected","reason":"User rejected plan"}}\`。审批上带 answers 是非法的；其他动作也是非法的。
- 构建时归档或持久化失败：取消答复、不返回 RPC 错误，并设置所有者的错误（归档已满时为资源预算错误）。

**边界约束**
- 原生选项 id 从不出现在卡片中；只有被选中的那个回到代理。
- expires_at 为请求后 120 秒，请求的 expiresAt 更早时取后者；超时答复取消，卡片标为 "expired"。
- 计划的答复从不使用 -32601；"方法不存在"只留给未知方法。

**预期输出与拒收条件**
- 选项为 reject_once "opaque-native-reject"、allow_once "opaque-native-allow" 与 allow_always "never-always"，决定为 deny：原生答复含 "opaque-native-reject" 而不含 "never-always"；决定返回的卡片仍为 "pending"。
- 计划 "Fixture" 被拒绝：答复含 "rejected"，不含 "-32601"。
- 经由适配器：回合中的权限请求生成一张 ApprovalDialog，状态报告 awaiting_approval 而非 awaiting_input，allow_once 以被选中的不透明选项送达。
- 归档没有剩余空间时的计划请求：答复恰为取消结果且没有 RPC 错误，所有者的错误为资源预算错误。

**主见证**：TestPermissionOpaqueSelectionAndConfirmation、TestPlanDenialIsNotMethodNotFound、TestAdapterPermissionReplyAndTypedNativeResult 与 TestPlanArchiveFailureIsTypedCancellationNotRPCFallback，两次账本运行中均为绿。没有用例发送格式错误的权限请求、其他会话的 sessionId 或 expiresAt。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
