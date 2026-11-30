import parent from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import scenario from '@native/backend/e2e/e2e-gui-a-phone-chats-with-a-managed-pi-agent-and-resumes-after-a-drop';
import t0 from '@repo/server/internal/guirpc/worker_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-reconnecting-client-gets-a-compacted-replay-and-resumes-after-its-last-sequence.md',
  title: {
    en: 'A client that attaches to the worker gets a ready line and a compacted, bounded replay, and resumes after its last sequence unless it must reset',
    zh: '接入工作进程的客户端先收到 ready 行和经过压缩、有上限的重放，并从最后序号续接，除非必须重置',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

This contract covers which records a (re)connecting client receives and when it must rebuild; what each record contains is the record-thinning contract.

**Trigger / Input**
- A socket client's hello \`{"type":"hello","stream":<s>,"after_seq":<n>}\`; both fields may be absent.
- The worker's retained history at that moment.

**State / Branches**
- The worker answers with \`{"type":"ready","stream","head_seq","reset","truncated","running","now","mode"}\`: stream is 16 random hex digits per worker process, head_seq the last assigned seq, truncated whether history was ever cut, running whether a turn is in flight, now the time in Unix ms, mode "rpc" or "tui".
- reset is true, and the replay starts from the oldest retained record, when the hello's stream differs from the worker's, when after_seq is below the last seq dropped from history, or when after_seq is above head_seq. Otherwise reset is false and the replay holds the retained records with seq greater than after_seq.
- Records that are published live but never retained: \`response\` (Pi's and the worker's own), \`agent_end\`, \`worker_mode\`. \`turn_start\` and \`turn_end\` are not published at all.
- Compaction when an assistant \`message_end\` arrives: the \`message_update\` records between that message's \`message_start\` and its end are removed from history, except those whose \`assistantMessageEvent.type\` ends in "_start". A newer retained \`tool_execution_update\` or the \`tool_execution_end\` of the same \`toolCallId\` removes the older updates; a new \`queue_update\` replaces the previous one.
- Live delivery: each attached client has a queue of 256 records; a client whose queue is full is detached and its connection ends, so it must resume with after_seq.

**Boundary Rules**
- History keeps at most 8 MiB and at most 4000 records; the oldest records are dropped first and truncated becomes true. A single record larger than 8 MiB is never retained and also sets truncated.
- seq increases by one per published record within a stream; registering a client and computing its replay happen atomically, so no record is lost or duplicated between replay and live delivery.

**Expected Output / Refusal**
- After ingesting the pinned Pi 1.0.0 tool-turn fixture, a fresh attach gets reset true and running false; the replay is at most 16 records with strictly increasing seq, contains no system or toolResult message, no response, turn_end, agent_end, extension_ui_request or tool_execution_update, no superseded text delta, and exactly 2 block-start updates.
- After 20 fixture lines a client notes head_seq; after the rest, a hello with that stream and after_seq resumes with reset false and replays only seq greater than it; stream "other" resets; after_seq of head plus 5 resets.
- After 4050 \`compaction_start\` records, the replay holds exactly 4000 records and truncated is true.
- Tool updates "a", "ab", "abc", a pause, "abcd", then the end record: history keeps only the \`tool_execution_end\` record.

**Primary witness**: TestReplayIsCompactedProjectionOfRealPiTurn, TestResumeAfterSeqAndResetRules, TestHistoryIsBounded and TestToolUpdatesAreRateLimitedAndSupersededByEnd, all GREEN in both ledger runs. No case fills a client queue or retains a record above 8 MiB.`,
    zh: `细化 ${parent}，回答 ${scenario}。

本契约只管（重新）接入的客户端收到哪些记录、何时必须重建；每条记录包含什么，由记录瘦身契约负责。

**触发与输入**
- socket 客户端的 hello \`{"type":"hello","stream":<s>,"after_seq":<n>}\`；两个字段都可以缺省。
- 工作进程此刻保留的历史。

**状态与分支**
- 工作进程回复 \`{"type":"ready","stream","head_seq","reset","truncated","running","now","mode"}\`：stream 是每个工作进程随机生成的 16 位十六进制，head_seq 是最后分配的 seq，truncated 表示历史是否曾被截断，running 表示是否有回合在进行，now 是 Unix 毫秒时间，mode 为 "rpc" 或 "tui"。
- 以下任一情况 reset 为 true，重放从最早保留的记录开始：hello 的流标识与工作进程不同；after_seq 小于历史中最后被丢弃的 seq；after_seq 大于 head_seq。否则 reset 为 false，重放 seq 大于 after_seq 的保留记录。
- 实时发布但从不保留的记录：\`response\`（来自 Pi 或工作进程自身）、\`agent_end\`、\`worker_mode\`。\`turn_start\` 与 \`turn_end\` 根本不发布。
- 收到助手的 \`message_end\` 时压缩：从历史中移除该消息 \`message_start\` 与结束之间的 \`message_update\` 记录，但保留 \`assistantMessageEvent.type\` 以 "_start" 结尾的记录。同一 \`toolCallId\` 更新的 \`tool_execution_update\` 或其 \`tool_execution_end\` 被保留时，移除较旧的更新；新的 \`queue_update\` 取代上一条。
- 实时投递：每个接入的客户端有 256 条记录的队列；队列已满的客户端被摘除、连接结束，必须带 after_seq 续接。

**边界约束**
- 历史最多保留 8 MiB、最多 4000 条记录；从最旧的记录开始丢弃，truncated 变为 true。单条超过 8 MiB 的记录从不保留，同样置 truncated。
- 同一流内每发布一条记录 seq 加一；登记客户端与计算其重放是原子的，重放与实时投递之间不丢也不重。

**预期输出与拒收条件**
- 摄入固定的 Pi 1.0.0 工具回合样本后，首次接入得到 reset 为 true、running 为 false；重放最多 16 条记录、seq 严格递增，不含 system 或 toolResult 消息，不含 response、turn_end、agent_end、extension_ui_request 或 tool_execution_update，不含被取代的文本增量，块开始类更新恰好 2 条。
- 摄入 20 行样本后客户端记下 head_seq；摄入其余行后，以该流标识与 after_seq 发 hello，以 reset 为 false 续接，且只重放 seq 更大的记录；流标识为 "other" 时重置；after_seq 为头部加 5 时重置。
- 摄入 4050 条 \`compaction_start\` 记录后，重放恰好 4000 条，truncated 为 true。
- 工具更新 "a"、"ab"、"abc"，停顿后 "abcd"，再到结束记录：历史只保留 \`tool_execution_end\` 一条。

**主见证**：TestReplayIsCompactedProjectionOfRealPiTurn、TestResumeAfterSeqAndResetRules、TestHistoryIsBounded 与 TestToolUpdatesAreRateLimitedAndSupersededByEnd，两次账本运行中均为绿。没有用例填满客户端队列，也没有用例保留超过 8 MiB 的记录。`,
  },
  scripts: [t0],
} satisfies L2;
