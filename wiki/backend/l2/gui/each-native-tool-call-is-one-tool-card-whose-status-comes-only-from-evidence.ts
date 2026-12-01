import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/mapper_test.go';
import t1 from '@repo/server/internal/cursorprovider/surface_test.go';
import t2 from '@repo/server/internal/cursorprovider/inventory_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/each-native-tool-call-is-one-tool-card-whose-status-comes-only-from-evidence.md',
  title: {
    en: 'Each native tool call is one ToolExecutionCard with a stable identity, patched field by field, whose status comes only from output evidence and never revives once finished',
    zh: '每个原生工具调用是一张身份稳定、逐字段打补丁的 ToolExecutionCard，其状态只来自输出证据，结束后绝不复活',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only. Structured diffs from a verified patch are the diff contract; this one covers tool_call and tool_call_update.

**Trigger / Input**
- A session/update \`update\` object whose sessionUpdate is "tool_call" or "tool_call_update", with toolCallId and optional title, status, rawInput, rawOutput and content.

**State / Branches**
- The disclosure policy is asked first with provider type "cursor.tool"; a denial is the disclosure error, never a card.
- Above 1 MiB: one FallbackRawCard with provider_type "cursor.tool" and reason "oversized". Not a JSON object, toolCallId empty or above 1024 bytes, another sessionUpdate, a non-string title or status, or content that is not an array: reason "invalid".
- Identity: one card per session, instance, native session and toolCallId; card_id, locator and execution_id are created once, persisted, and reused by later updates and by a new mapper over the same store; revision grows with every update.
- Fields that are absent or null keep their previous value. title sets tool_name (first 128 characters, default "Tool"); rawInput sets input_preview (first 2048 characters) and is archived; rawOutput sets output_preview and is archived; content replaces the previous content (an empty array clears it). While no rawOutput was ever seen, output_preview is the text of the content blocks of type "content" with text content (first 2048 characters).
- Status: native "pending" → queued, "in_progress" → running, "failed" → failed, "cancelled" → cancelled; "completed" → succeeded only with success evidence, else unknown; any other native status → unknown; no native status → succeeded with success evidence, else unchanged. Failure evidence beats completed and success.
- Evidence comes from the rawOutput object and any nested "result": exitCode or exit_code integer (0 success, other failure, sets exit_code); error not null, empty or false → failure; isError, permissionDenied or rejected true → failure; case or status "error", "failed", "rejected", "permissionDenied" → failure, "success" or "succeeded" → success; success truthy → success. A completed update without rawOutput re-reads the archived output as evidence.
- Content blocks of type "diff" add a FallbackRawCard "cursor.diff_fragment" (reason "unsupported"); a non-object block adds "cursor.tool_content" (reason "invalid"); other blocks that are neither text content nor "terminal" add "cursor.tool_content" (reason "unsupported"). Each content slot keeps its fallback card identity across updates.

**Boundary Rules**
- Once finished_at is set, a later queued or running update does not change the status. queued and running always carry exit_code null. started_at is set at the first running; finished_at at the first terminal status and never before started_at.
- resources lists the archived input, output and content; raw_resource archives the whole update; summary is "<tool_name>: <status>". The tool name never selects a code path: all 34 inventory branches map the same way.

**Expected Output / Refusal**
- tool_call "native-1" title "shell" status pending rawInput 17, then an update with status in_progress and null title and rawInput: same card_id and locator, higher revision, tool_name "shell", input_preview "17", exit_code null. completed with rawOutput \`{"exitCode":7}\`: failed with exit_code 7. A later in_progress: still failed. A new mapper on the same store: same card_id.
- completed with rawOutput \`{"data":"the word error is harmless"}\` → unknown; \`{"result":{"case":"error","value":{"error":"failure"}}}\` → failed; \`{"result":{"case":"success","value":{}}}\` → succeeded; \`{"permissionDenied":true}\` → failed; \`false\` → unknown.
- completed with \`{"exitCode":0}\` and text content "first", then an update with rawOutput null and content []: same card, still succeeded. A call with only text content "old" shows output_preview "old"; an update with content [] clears it.
- A completed call whose content holds \`{"type":"diff","path":"a.go","oldText":…,"newText":…}\` yields exactly two cards: the tool card and a FallbackRawCard.
- Each of the 34 inventory names, completed with a success result, yields exactly one succeeded ToolExecutionCard.

**Primary witness**: TestToolPatchIdentityAndRealFailure, TestToolUnknownAndNestedErrorEvidence, TestGenericDiffCannotForgeStructuredPatch, TestToolContentReplacesAndOmittedOutputPreservesEvidence and TestAll34VersionedNativeBranchesUseCommonACPExecutionShape, all GREEN in both ledger runs; the adapter-level turn with exit code 7 is in the turn contract.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层。来自已验证补丁的结构化差异属于差异契约；本契约管 tool_call 与 tool_call_update。

**触发与输入**
- session/update 中的 \`update\` 对象，其 sessionUpdate 为 "tool_call" 或 "tool_call_update"，带 toolCallId，可选 title、status、rawInput、rawOutput 与 content。

**状态与分支**
- 先以提供者类型 "cursor.tool" 询问披露策略；拒绝时为披露错误，绝不生成卡片。
- 超过 1 MiB：一张 provider_type 为 "cursor.tool"、原因为 "oversized" 的 FallbackRawCard。不是 JSON 对象、toolCallId 为空或超过 1024 字节、其他 sessionUpdate、title 或 status 不是字符串、content 不是数组：原因为 "invalid"。
- 身份：每个会话、实例、原生会话与 toolCallId 对应一张卡片；card_id、locator 与 execution_id 只创建一次并持久化，之后的更新以及同一归档上的新映射器都复用它们；每次更新 revision 递增。
- 缺省或为 null 的字段保留原值。title 设置 tool_name（前 128 个字符，默认 "Tool"）；rawInput 设置 input_preview（前 2048 个字符）并归档；rawOutput 设置 output_preview 并归档；content 整体替换之前的内容（空数组即清空）。从未见过 rawOutput 时，output_preview 取 type 为 "content" 且内容为文本的块的文字（前 2048 个字符）。
- 状态：原生 "pending" → queued，"in_progress" → running，"failed" → failed，"cancelled" → cancelled；"completed" 只有在有成功证据时为 succeeded，否则为 unknown；其他原生状态 → unknown；没有原生状态时，有成功证据为 succeeded，否则不变。失败证据优先于 completed 与成功证据。
- 证据来自 rawOutput 对象及其中嵌套的 "result"：exitCode 或 exit_code 整数（0 为成功，其他为失败，并设置 exit_code）；error 不为 null、空串或 false → 失败；isError、permissionDenied 或 rejected 为 true → 失败；case 或 status 为 "error"、"failed"、"rejected"、"permissionDenied" → 失败，为 "success" 或 "succeeded" → 成功；success 为真值 → 成功。不带 rawOutput 的 completed 更新会重新读取已归档的输出作为证据。
- type 为 "diff" 的内容块另加一张 "cursor.diff_fragment" 降级卡片（原因 "unsupported"）；不是对象的块另加 "cursor.tool_content"（原因 "invalid"）；既不是文本内容也不是 "terminal" 的其他块另加 "cursor.tool_content"（原因 "unsupported"）。每个内容槽位的降级卡片在多次更新之间保持身份。

**边界约束**
- 一旦设置了 finished_at，之后的 queued 或 running 更新不再改变状态。queued 与 running 的 exit_code 一律为 null。started_at 在第一次 running 时设置；finished_at 在第一次终态时设置，且不早于 started_at。
- resources 列出已归档的输入、输出与内容；raw_resource 归档整条更新；summary 为 "<tool_name>: <status>"。工具名从不选择代码路径：清单中全部 34 个分支映射方式相同。

**预期输出与拒收条件**
- tool_call "native-1"，title 为 "shell"、status 为 pending、rawInput 为 17，再来一条 status 为 in_progress、title 与 rawInput 为 null 的更新：card_id 与 locator 不变，revision 更高，tool_name 为 "shell"，input_preview 为 "17"，exit_code 为 null。completed 且 rawOutput 为 \`{"exitCode":7}\`：failed，exit_code 为 7。之后的 in_progress：仍为 failed。同一归档上的新映射器：card_id 相同。
- completed 时 rawOutput 为 \`{"data":"the word error is harmless"}\` → unknown；\`{"result":{"case":"error","value":{"error":"failure"}}}\` → failed；\`{"result":{"case":"success","value":{}}}\` → succeeded；\`{"permissionDenied":true}\` → failed；\`false\` → unknown。
- completed、\`{"exitCode":0}\` 且文本内容为 "first"，再来一条 rawOutput 为 null、content 为 [] 的更新：同一张卡片，仍为 succeeded。只有文本内容 "old" 的调用 output_preview 为 "old"；content 为 [] 的更新将其清空。
- 内容含 \`{"type":"diff","path":"a.go","oldText":…,"newText":…}\` 的 completed 调用恰好产生两张卡片：工具卡片与一张 FallbackRawCard。
- 清单中 34 个名称各自以成功结果 completed，各产生恰好一张 succeeded 的 ToolExecutionCard。

**主见证**：TestToolPatchIdentityAndRealFailure、TestToolUnknownAndNestedErrorEvidence、TestGenericDiffCannotForgeStructuredPatch、TestToolContentReplacesAndOmittedOutputPreservesEvidence 与 TestAll34VersionedNativeBranchesUseCommonACPExecutionShape，两次账本运行中均为绿；适配器层面退出码 7 的回合见回合契约。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
