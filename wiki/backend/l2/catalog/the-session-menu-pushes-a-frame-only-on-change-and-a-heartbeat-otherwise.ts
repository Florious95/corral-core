import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-the-session-menu-streams-live-agent-status';
import t0 from '@repo/server/internal/api/level2_test.go';
import t1 from '@repo/server/internal/api/scan_coordinator_test.go';
import t2 from '@repo/server/internal/api/refresh_on_open_test.go';
import t3 from '@repo/server/internal/api/noloop_count_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-session-menu-pushes-a-frame-only-on-change-and-a-heartbeat-otherwise.md',
  title: {
    en: 'The second-level menu stream pushes a level2_frame only when its content changes, a heartbeat otherwise, and nothing for an outdated subscription',
    zh: '二级菜单流只在内容变化时推送 level2_frame，否则推心跳，过期的订阅什么都收不到',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`level2_subscribe {workspace}\` (an empty workspace is refused with \`invalid_field\`), \`level2_unsubscribe\` (idempotent), connection close.
- Each refresh result for the subscribed workspace: from the host scan on the non-production schedule (a discovery source without workspace queries), or from the workspace refresh on the production schedule.

**State / Branches**
- Every \`level2_subscribe\`, a repeat of the same workspace included, starts a new epoch and forgets the last pushed content, so the next result is pushed as a frame.
- Content different from the last pushed content, or nothing pushed yet: \`level2_frame {workspace, seq, sessions}\` with the workspace's sessions as a full replacement.
- Same content and at least \`Options.Level2Heartbeat\` (default 8 s) since the last push: \`level2_heartbeat {workspace, seq}\` without sessions. Same content and sooner: nothing.
- Refresh failed: an \`error\` frame with code \`internal\` and reason \`catalog refresh failed\`.
- A result for an older epoch (the client resubscribed or left meanwhile) is never sent, and an older frame already queued is dropped before it is written.
- Unsubscribed or closed: the subscriber count drops; with zero subscribers no second-level refresh runs and no probe is called.

**Boundary Rules**
- Content comparison covers ref, name, window_name, window_index, cwd, title, provider, activity, session_name (by its text), health, status, rows and cols.
- \`seq\` is one server-wide counter for second-level frames and heartbeats, at least 1 and increasing; it is separate from the listing \`seq\`, so second-level traffic never advances the listing sequence.
- While subscribed, refreshes run every \`Options.Level2Interval\` (default 2 s).
- Identity is structural: ref \`<socket>\\x1f<pane id>\`, never derived from the title; \`title\` is verbatim; \`status\` equals \`activity\`; without a probe, provider, activity and health are \`unknown\`, never \`idle\`.
- The menu never attaches to tmux: discovery and API code contain no \`attach-session\` or attach command, only \`list-panes -a\`.

**Expected Output / Refusal**
- Pane title "◐ w-librarian", window claude, probe claude/working/normal: a frame with one session, ref \`/tmp/sock1\\x1f%0\`, name w-librarian, cwd /ws/a, window_name claude, window_index "0", the verbatim title and status working.
- Without a probe: status unknown; provider unknown and activity unknown with the title unchanged.
- With the socket unread for 150 ms of identical scans, the next frame read after a change to title "✳ after" and activity idle is that changed frame, with status idle.
- Interval 20 ms and heartbeat 80 ms: a level2_heartbeat for /ws/a with seq at least 1 follows the first frame.
- After authentication no second-level scan or probe call happens until level2_subscribe; after level2_unsubscribe the counters settle and then stay unchanged.
- Subscribe /ws/a, then /ws/b while the scan is held at Sample, then unsubscribe and subscribe /ws/b again: output for the first epoch is refused before and after the new completion, and the only second-level write is the /ws/b frame of the final epoch (first epoch plus 3).
- Two panes with the same title keep the distinct refs \`/tmp/sock1\\x1f%0\` and \`/tmp/sock1\\x1f%1\` and their verbatim titles.

**Primary witness**: TestL2StructuralFields, TestL2PushOnChangeOnly, TestL2Heartbeat, TestL2NoPollWithoutSubscriber, TestL2UnknownGlyphStaysUnknown, TestL2UnknownProviderIsRetainedWithoutTitleInference, TestLevel2TitleVerbatim, TestLevel2IdentityStructural, TestLevel2NoTmuxAttach and TestLevel2WorkspaceEpochRejectsOldCompletion, all GREEN in both ledger runs. All of them run the non-production schedule; the production schedule shares the output rules and is covered by the workspace refresh contract. TestLevel2StopsWhenNoSubscriber only calls TestL2NoPollWithoutSubscriber.

**Second witness**: TestRefreshOnOpenLevel2Resubscribe pins that a repeated \`level2_subscribe\` is served within one scan (the frame arrives in under 2 s with a 10 s cadence), and TestRefreshOnOpenLevel2ZeroSubscribersNoPoll that no second-level scan runs without a subscriber. TestEnterLevel2TenSecondCounts and TestEnterLevel2TenSecondCountsHeightJitter pin the list budget that follows from the second-level counter being separate from the listing \`seq\`: with titles (and heights) changing on every scan, a client that re-lists only when a \`list_delta\` arrives before any \`listing\` or with a \`seq\` other than the last plus one sends at most two list requests in the ten seconds after entering a workspace menu. All GREEN in both runs; all run the non-production schedule.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`level2_subscribe {workspace}\`（workspace 为空时以 \`invalid_field\` 拒收）、\`level2_unsubscribe\`（幂等）、连接关闭。
- 所订阅工作区的每次刷新结果：非生产调度下来自主机扫描（发现源不支持工作区查询时），生产调度下来自工作区刷新。

**状态与分支**
- 每次 \`level2_subscribe\`（包括重复订阅同一工作区）都开启新纪元并忘掉上次推送的内容，因此下一个结果必然作为一帧推送。
- 内容与上次推送的不同，或尚未推送过：推送 \`level2_frame {workspace, seq, sessions}\`，以该工作区的会话整体替换。
- 内容相同且距上次推送至少 \`Options.Level2Heartbeat\`（默认 8 秒）：推送不带会话的 \`level2_heartbeat {workspace, seq}\`。内容相同但时间更短：什么都不推。
- 刷新失败：推送 \`error\` 帧，code 为 \`internal\`，reason 为 \`catalog refresh failed\`。
- 旧纪元的结果（期间客户端重新订阅或离开）绝不发送；已经排队的旧帧在写出前被丢弃。
- 退订或关闭：订阅者计数减少；零订阅者时不运行任何二级刷新，也不调用探针。

**边界约束**
- 内容比较覆盖 ref、name、window_name、window_index、cwd、title、provider、activity、session_name（按文本）、health、status、rows 与 cols。
- \`seq\` 是二级帧与心跳共用的服务器级计数器，至少为 1 且递增；它与列表 \`seq\` 相互独立，二级流量从不推进列表序号。
- 订阅期间每隔 \`Options.Level2Interval\`（默认 2 秒）刷新一次。
- 身份是结构性的：ref 为 \`<socket>\\x1f<面板标识>\`，绝不由标题推导；\`title\` 原样；\`status\` 等于 \`activity\`；没有探针时 provider、activity 与 health 为 \`unknown\`，绝不是 \`idle\`。
- 菜单从不 attach 到 tmux：发现与 API 代码中没有 \`attach-session\` 或 attach 命令，只有 \`list-panes -a\`。

**预期输出与拒收条件**
- 面板标题 "◐ w-librarian"、窗口 claude、探针 claude/working/normal：一帧含一个会话，ref 为 \`/tmp/sock1\\x1f%0\`，name 为 w-librarian，cwd 为 /ws/a，window_name 为 claude，window_index 为 "0"，标题原样，status 为 working。
- 没有探针：status 为 unknown；provider 与 activity 为 unknown，标题不变。
- 在 150 毫秒的相同扫描期间不读取 socket，标题改为 "✳ after"、activity 改为 idle 之后读到的下一帧就是这一变化帧，status 为 idle。
- 间隔 20 毫秒、心跳 80 毫秒：第一帧之后收到 /ws/a 的 level2_heartbeat，seq 至少为 1。
- 认证后直到 level2_subscribe 之前没有任何二级扫描或探针调用；level2_unsubscribe 之后计数器稳定下来并保持不变。
- 订阅 /ws/a，在扫描卡在 Sample 时订阅 /ws/b，再退订并重新订阅 /ws/b：第一个纪元的输出在新结果完成前后都被拒绝，唯一的二级写出是最终纪元（第一个纪元加 3）的 /ws/b 帧。
- 两个标题相同的面板保持互不相同的 ref \`/tmp/sock1\\x1f%0\` 与 \`/tmp/sock1\\x1f%1\` 以及各自的原样标题。

**主见证**：TestL2StructuralFields、TestL2PushOnChangeOnly、TestL2Heartbeat、TestL2NoPollWithoutSubscriber、TestL2UnknownGlyphStaysUnknown、TestL2UnknownProviderIsRetainedWithoutTitleInference、TestLevel2TitleVerbatim、TestLevel2IdentityStructural、TestLevel2NoTmuxAttach 与 TestLevel2WorkspaceEpochRejectsOldCompletion，两次账本运行均为绿。它们都走非生产调度；生产调度共用同一套输出规则，由工作区刷新契约覆盖。TestLevel2StopsWhenNoSubscriber 只是调用 TestL2NoPollWithoutSubscriber。

**第二见证**：TestRefreshOnOpenLevel2Resubscribe 钉住重复的 \`level2_subscribe\` 在一次扫描内即被服务（节奏为 10 秒时帧在 2 秒内到达），TestRefreshOnOpenLevel2ZeroSubscribersNoPoll 钉住没有订阅者时不运行二级扫描。TestEnterLevel2TenSecondCounts 与 TestEnterLevel2TenSecondCountsHeightJitter 钉住由“二级计数器与列表 \`seq\` 相互独立”推出的列表预算：标题（与高度）每次扫描都变化时，只在 \`list_delta\` 先于任何 \`listing\` 到达或其 \`seq\` 不等于上一个加一时才重新列表的客户端，在进入工作区菜单后的十秒内最多发出两次列表请求。两次运行均为绿；均走非生产调度。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
