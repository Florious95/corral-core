import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';

export default {
  semanticStatus: 'tentative',
  folded: 'folded/cursor-extension-methods-and-unknown-native-requests-are-answered-never-left-hanging.md',
  title: {
    en: 'Cursor extension methods and unknown native requests are always answered and kept as read-only fallback cards; todos are stored, tasks and images are declined, and nothing is left hanging',
    zh: 'Cursor 扩展方法与未知的原生请求总会得到答复，并以只读降级卡片保留；待办被保存，子任务与图片被婉拒，没有任何请求被悬挂',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Tentative: no case at f41ed2682 sends cursor/update_todos, cursor/task, cursor/generate_image or an unknown reverse request, so nothing below has run. Host seam only.

**Trigger / Input**
- Native reverse requests (method plus id) other than session/request_permission, cursor/create_plan and cursor/ask_question; the notification cursor/update_todos.

**State / Branches**
- Before the handshake finished: known interaction methods get \`{"outcome":{"outcome":"cancelled"}}\`; any other request gets error -32601 "Native method unavailable during handshake".
- Params that are present but not a JSON object: interaction methods get the cancelled outcome; others get error -32601 "Unsupported native client method". A sessionId other than the bound native session fails the binding and gets the cancelled outcome.
- cursor/update_todos (as request or notification): the disclosure policy is asked; params must be an object whose merge, if present, is not null and whose todos is an array of at most 1024 entries, each with a non-empty unique id of at most 1024 bytes, content of at most 8192 bytes and status of at most 64 bytes; else a FallbackRawCard (invalid) and the cancelled outcome. Valid todos replace the stored list, or are merged into it by id when merge is true (at most 1024 after merging, else the resource-budget error); a FallbackRawCard "cursor/update_todos" (unsupported) is published; a request is answered \`{"outcome":{"outcome":"accepted"}}\`.
- cursor/task and cursor/generate_image: a FallbackRawCard named after the method (unsupported) and the cancelled outcome.
- Any other request: a FallbackRawCard named after the method (unsupported), error -32601 "Unsupported native client method", and, if it belongs to the active turn, a cancellation intent for that turn; the turn still ends only on its native prompt result.

**Boundary Rules**
- accepted for todos means stored, not executed; no task, image or artifact is ever created by the host.
- A projection failure while answering fails the binding rather than leaving the request unanswered.

**Expected Output / Refusal**
- Each request receives exactly one reply from the closed set above (cancelled, accepted, or error -32601), and one fallback card preserves its params.

**Evidence outside the native graph**: none; the native client's own default of -32601 for a missing handler is witnessed in the client contract, not here.`,
    zh: `细化 ${parent}，回答 ${scenario}。

待定：在 f41ed2682 上没有任何用例发送 cursor/update_todos、cursor/task、cursor/generate_image 或未知的反向请求，以下内容都未经运行。仅为主机接口层。

**触发与输入**
- 除 session/request_permission、cursor/create_plan 与 cursor/ask_question 之外的原生反向请求（带 method 与 id）；通知 cursor/update_todos。

**状态与分支**
- 握手完成之前：已知的交互方法得到 \`{"outcome":{"outcome":"cancelled"}}\`；其他请求得到错误 -32601 "Native method unavailable during handshake"。
- 参数存在但不是 JSON 对象：交互方法得到取消结果；其他得到错误 -32601 "Unsupported native client method"。sessionId 不是已绑定的原生会话时，绑定失败，并答复取消结果。
- cursor/update_todos（请求或通知）：先询问披露策略；参数必须是对象，merge 若出现不得为 null，todos 必须是最多 1024 项的数组，每项 id 非空、唯一且最多 1024 字节，content 最多 8192 字节，status 最多 64 字节；否则为一张 FallbackRawCard（invalid）加取消结果。合法的待办替换已存列表，merge 为 true 时按 id 合并进去（合并后最多 1024 项，否则为资源预算错误）；发布一张 "cursor/update_todos" 降级卡片（unsupported）；请求以 \`{"outcome":{"outcome":"accepted"}}\` 答复。
- cursor/task 与 cursor/generate_image：一张以方法名命名的降级卡片（unsupported）加取消结果。
- 其他任何请求：一张以方法名命名的降级卡片（unsupported）、错误 -32601 "Unsupported native client method"，若它属于活动回合，还会为该回合登记取消意图；回合仍只由其原生提示结果结束。

**边界约束**
- 待办的 accepted 表示已保存，不表示已执行；主机从不创建任何子任务、图片或产物。
- 答复过程中投影失败时，绑定失败，而不是让请求得不到答复。

**预期输出与拒收条件**
- 每个请求恰好得到上述封闭集合中的一个答复（cancelled、accepted 或错误 -32601），并有一张降级卡片保留其参数。

**原生图谱之外的证据**：无；原生客户端在缺少处理器时默认回复 -32601，由客户端契约见证，不在这里。`,
  },
} satisfies L2;
