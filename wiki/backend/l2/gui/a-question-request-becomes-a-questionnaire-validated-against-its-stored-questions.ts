import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-a-cursor-turn-becomes-cards-and-closes-only-on-native-evidence';
import t0 from '@repo/server/internal/cursorprovider/interactions_test.go';
import t1 from '@repo/server/internal/cursorprovider/interaction_race_test.go';
import t2 from '@repo/server/internal/cursorprovider/adapter_question_loss_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-question-request-becomes-a-questionnaire-validated-against-its-stored-questions.md',
  title: {
    en: 'A native question request becomes a QuestionnaireCard with host-local ids, its answers are validated against the stored questions, and it is cancelled at once only when no eligible responder exists',
    zh: '原生提问请求成为使用主机本地 id 的 QuestionnaireCard，答案按已存问题校验，只有在不存在有资格的应答者时才立即取消',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only. Acceptance, recheck and delivery state of a decision are the decision contract; this one covers building the questionnaire and validating answers.

**Trigger / Input**
- A reverse request "cursor/ask_question" with \`{title?, questions:[{id|questionId, prompt, allowMultiple?, required?, options:[{id|optionId, label}]}]}\` during a turn; the host's answer whether an eligible questionnaire responder exists.
- A decision with action "answer" (with answers), "skip" or "cancel".

**State / Branches**
- No active turn: a fallback card (invalid) and \`{"outcome":{"outcome":"cancelled"}}\`. Disclosure denial or params above 1 MiB: as for approvals.
- Validation (else a fallback card, invalid, and the cancelled answer): 1..16 questions; title at most 4096 characters; each question id non-empty and unique (when both id and questionId are given they must match), prompt non-empty and at most 2048 characters, 1..32 options; each option id non-empty and unique within its question (id and optionId must match when both given), label non-empty and at most 512 characters.
- The card: QuestionnaireCard with a host UUID questionnaire_id, the instance and turn ids, intro (the title, first 4096 characters), questions with host UUID question_id and option_id, allow_multiple, required (default true), state "pending", native_delivery "not_sent", expires_at, answers [] and resolution null. While it waits, the instance reports awaiting_input true and awaiting_approval false.
- No eligible responder: the questionnaire is settled at once as "cancelled" with resolution "unavailable_client" and the agent gets the cancelled answer. An older reader that only sees a downgraded card does not count as "no responder" and cancels nothing.
- Answer validation, always against the stored questions: each answered question must exist and appear once; a single-choice question takes at most one option; a required question needs at least one option and must be answered; every option id must belong to its question and appear once. skip and cancel must carry no answers (even an empty list); answer must carry answers. Violations are the invalid-answer error.
- Native replies: skip → \`{"outcome":{"outcome":"skipped"}}\`; cancel → \`{"outcome":{"outcome":"cancelled"}}\`; answer → \`{"outcome":{"outcome":"answered","answers":[{"questionId":<native id>,"selectedOptionIds":[<native ids>]}]}}\`.

**Boundary Rules**
- Native question and option ids never appear in the card; editing the card (for example clearing required) cannot relax validation.
- expires_at is 120 s after the request, or an earlier expiresAt; after it, decisions fail with "cursor provider: interaction expired" and a timeout settles the card as "expired".

**Expected Output / Refusal**
- Two questions "native-1" (single, options a and b) and "native-2" (multiple, c and d): answering both options of the single-choice question is the invalid-answer error; answering b and both c and d settles the card "answered" with native_delivery "pending", and the native reply contains "native-2" and "b". The legacy projection before the answer did not answer the request.
- With no eligible responder: the card is "cancelled" with resolution "unavailable_client" and the reply is exactly the cancelled outcome. With a responder and the clock 3 minutes ahead, a skip is "cursor provider: interaction expired".
- Clearing required on the card and answering with an empty list is still the invalid-answer error; skip with an empty answers list is the invalid-answer error.
- Through the adapter: questions given with questionId and optionId surface as a QuestionnaireCard, awaiting_input is true, answering every option is delivered to the peer, and the turn completes.

**Primary witness**: TestQuestionnaireOldViewerDoesNotCancelAndAnswersValidate, TestQuestionnaireUnavailableAndExpiredDoNotApprove, TestPublicQuestionMutationCannotRelaxRequiredValidation, TestQuestionnaireCASAndTransportUnknown (the skip-with-answers refusal) and TestAdapterQuestionnaireWireAndLegacyObserver, all GREEN in both ledger runs. No case sends an invalid questionnaire or reaches the 16 and 32 limits.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层。决定的受理、复核与送达状态属于决定契约；本契约管构建问卷与校验答案。

**触发与输入**
- 回合进行期间的反向请求 "cursor/ask_question"，参数为 \`{title?, questions:[{id|questionId, prompt, allowMultiple?, required?, options:[{id|optionId, label}]}]}\`；主机对"是否存在有资格的问卷应答者"的回答。
- 动作为 "answer"（带 answers）、"skip" 或 "cancel" 的决定。

**状态与分支**
- 没有活动回合：一张降级卡片（invalid）加 \`{"outcome":{"outcome":"cancelled"}}\`。披露拒绝或参数超过 1 MiB：与审批相同。
- 校验（不通过则为降级卡片 invalid 加取消答复）：1..16 道题；title 最多 4096 个字符；每道题 id 非空且唯一（同时给出 id 与 questionId 时必须一致），prompt 非空且最多 2048 个字符，1..32 个选项；每个选项 id 在本题内非空且唯一（同时给出 id 与 optionId 时必须一致），label 非空且最多 512 个字符。
- 卡片：QuestionnaireCard，questionnaire_id 为主机 UUID，带实例与回合 id，intro（标题前 4096 个字符），题目带主机 UUID 的 question_id 与 option_id，以及 allow_multiple、required（默认 true），state 为 "pending"，native_delivery 为 "not_sent"，带 expires_at，answers 为 []，resolution 为 null。等待期间实例报告 awaiting_input 为 true、awaiting_approval 为 false。
- 不存在有资格的应答者：问卷立即以 "cancelled" 结算，resolution 为 "unavailable_client"，代理得到取消答复。只看到降级卡片的旧版读者不算"没有应答者"，什么也不取消。
- 答案校验始终依据已存的问题：每道作答的题必须存在且只出现一次；单选题最多选一项；必答题至少选一项且必须作答；每个选项 id 必须属于该题且只出现一次。skip 与 cancel 不得携带 answers（空列表也不行）；answer 必须携带 answers。违反时为非法答案错误。
- 原生答复：skip → \`{"outcome":{"outcome":"skipped"}}\`；cancel → \`{"outcome":{"outcome":"cancelled"}}\`；answer → \`{"outcome":{"outcome":"answered","answers":[{"questionId":<原生 id>,"selectedOptionIds":[<原生 id>]}]}}\`。

**边界约束**
- 原生的题目与选项 id 从不出现在卡片中；修改卡片（例如清除 required）无法放宽校验。
- expires_at 为请求后 120 秒，或更早的 expiresAt；过期后决定以 "cursor provider: interaction expired" 失败，超时把卡片结算为 "expired"。

**预期输出与拒收条件**
- 两道题 "native-1"（单选，选项 a 与 b）与 "native-2"（多选，c 与 d）：单选题同时选两项为非法答案错误；选 b 以及同时选 c 与 d，卡片结算为 "answered"、native_delivery 为 "pending"，原生答复含 "native-2" 与 "b"。作答之前的旧版投影没有回答该请求。
- 不存在有资格的应答者：卡片为 "cancelled"、resolution 为 "unavailable_client"，答复恰为取消结果。存在应答者且时钟拨快 3 分钟时，skip 得到 "cursor provider: interaction expired"。
- 在卡片上清除 required 后以空列表作答仍是非法答案错误；带空 answers 列表的 skip 是非法答案错误。
- 经由适配器：以 questionId 与 optionId 给出的题目生成一张 QuestionnaireCard，awaiting_input 为 true，选中全部选项的答案送达对端，回合完成。

**主见证**：TestQuestionnaireOldViewerDoesNotCancelAndAnswersValidate、TestQuestionnaireUnavailableAndExpiredDoNotApprove、TestPublicQuestionMutationCannotRelaxRequiredValidation、TestQuestionnaireCASAndTransportUnknown（带 answers 的 skip 被拒）与 TestAdapterQuestionnaireWireAndLegacyObserver，两次账本运行中均为绿。没有用例发送非法问卷，也没有用例触及 16 与 32 的上限。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
