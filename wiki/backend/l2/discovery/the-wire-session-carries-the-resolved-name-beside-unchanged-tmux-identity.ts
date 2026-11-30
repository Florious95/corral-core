import parent from '@native/backend/l1/discovery/sessions-are-grouped-by-working-directory-and-named-from-tmux';
import scenario from '@native/backend/e2e/e2e-discovery-session-names-read-like-the-users-own-labels';
import t0 from '@repo/server/internal/api/name_projection_test.go';
import t1 from '@repo/server/internal/api/session_name_test.go';
import t2 from '@repo/server/internal/api/unified_name_test.go';
import t3 from '@repo/server/internal/api/codex_name_consumer_red_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Every session on the wire carries the resolved display name beside unchanged tmux identity, the same way for every provider',
    zh: '线上每个会话都携带推导出的显示名，并保留不变的 tmux 身份，对所有 provider 一视同仁',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Every session placed in a \`listing\`, in a \`list_delta\` (\`added_sessions\`, \`changed_sessions\`) or in a \`level2_frame\`, built from one discovered pane and the probe observation joined to it.

**State / Branches**
- \`ref\` = socket path + byte 0x1F + pane id; \`name\` = the resolved name of (window name, pane title, directory, foreground command); \`window_name\` = the tmux window name; \`window_index\` = the window index as a decimal string; \`cwd\` = the pane directory; \`title\` = the pane title byte for byte; \`provider\`, \`activity\`, \`health\` = the observation's axes; \`session_name\` = the observation's native session name, omitted when absent; \`status\` = \`activity\`; \`rows\` / \`cols\` = pane height / width.
- No observation for the pane: \`provider\`, \`activity\` and \`health\` are \`unknown\`.

**Boundary Rules**
- \`name\` never reads provider, activity, health or the native session name: identical tmux fields give the identical name for providers codex, pi, claude, grok, cursor, unknown and future-cli, and a native session name neither replaces \`name\` nor is rewritten itself.
- \`name\` never replaces \`window_name\`, \`window_index\`, \`ref\` or \`title\`. With no usable title or window name it falls back to the folder name, never to the tmux session name.
- One projection serves the listing, list_delta and the second-level menu.

**Expected Output / Refusal**
- Window node, title \`编码甲 | 远程Agent安卓\`, command codex, window index 3 → name 编码甲, title unchanged, window_name node, window_index "3", ref \`/synthetic/name.sock\\x1f%0\`.
- Codex with an empty title in /synthetic/workspace → workspace; Pi with title \`π stale title\` and native session name 派席-中文 → \`π stale title\`, session_name still 派席-中文; Claude with title \`◐ claude\` and window claude-window → claude-window.
- Window wiki-r5-acceptance-tester, empty title, session team-refactor-maintainability → wiki-r5-acceptance-tester; window window-role with title \`current-task | project\` → current-task; no window and no title in /ws/a → a.
- A title change from \`编码甲 | 远程Agent安卓\` to \`审查乙 | 远程Agent安卓\`: same ref; the diff holds exactly one changed_sessions entry (name 审查乙, window fields unchanged) and no changed_workspaces; the second-level menu pushes a new level2_frame; the unchanged name afterwards produces neither a frame nor a delta.
- Over a real WebSocket, the level2_frame for two Codex panes with window name node carries the names 编码甲 and 审查乙 (never the complete title), window_index "0", and the verbatim titles.

**Primary witness**: TestUnifiedDisplayNamesIgnoreProviderAndNativeSessionName, TestSameTmuxFieldsSameNameAcrossProviders, TestNameOnlyChangeKeepsRefAndProducesDelta, TestUnifiedSessionNameFlowsFromTmuxFieldsToListingDeltaAndLevel2 and TestUnifiedTitleSegmentInListingAndLevel2; also TestToSessionUsesWindowNameWhenTitleEmpty, TestToSessionPrefersTitleOverMeaningfulWindow, TestToSessionDoesNotFallBackToTmuxSessionName, TestDisplayNameDoesNotReadObservation, TestLevel2NameChangeKeepsIdentityAndChangesSnapshotKey and TestUnifiedSessionNameNativeMetadataCannotOverride, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 放入 \`listing\`、\`list_delta\`（\`added_sessions\`、\`changed_sessions\`）或 \`level2_frame\` 的每个会话，都由一个已发现的面板及与之关联的探针观测构建。

**状态与分支**
- \`ref\` = socket 路径 + 字节 0x1F + 面板标识；\`name\` = 由（窗口名、面板标题、目录、前台命令）推导出的名称；\`window_name\` = tmux 窗口名；\`window_index\` = 十进制字符串形式的窗口序号；\`cwd\` = 面板目录；\`title\` = 逐字节原样的面板标题；\`provider\`、\`activity\`、\`health\` = 观测的各轴；\`session_name\` = 观测中的原生会话名，缺失时省略；\`status\` = \`activity\`；\`rows\` / \`cols\` = 面板高 / 宽。
- 面板没有观测：\`provider\`、\`activity\` 与 \`health\` 为 \`unknown\`。

**边界约束**
- \`name\` 从不读取 provider、activity、health 或原生会话名：tmux 字段相同，则 codex、pi、claude、grok、cursor、unknown 与 future-cli 各 provider 得到相同名称；原生会话名既不替换 \`name\`，自身也不被改写。
- \`name\` 从不替换 \`window_name\`、\`window_index\`、\`ref\` 或 \`title\`。没有可用标题或窗口名时回退到文件夹名，绝不回退到 tmux 会话名。
- 列表、list_delta 与二级菜单共用同一个投影。

**预期输出与拒收条件**
- 窗口 node、标题 \`编码甲 | 远程Agent安卓\`、命令 codex、窗口序号 3 → 名称 编码甲，标题不变，window_name 为 node，window_index 为 "3"，ref 为 \`/synthetic/name.sock\\x1f%0\`。
- 位于 /synthetic/workspace、标题为空的 Codex → workspace；标题 \`π stale title\`、原生会话名 派席-中文 的 Pi → \`π stale title\`，session_name 仍为 派席-中文；标题 \`◐ claude\`、窗口 claude-window 的 Claude → claude-window。
- 窗口 wiki-r5-acceptance-tester、标题为空、会话 team-refactor-maintainability → wiki-r5-acceptance-tester；窗口 window-role、标题 \`current-task | project\` → current-task；/ws/a 中既无窗口名也无标题 → a。
- 标题从 \`编码甲 | 远程Agent安卓\` 改为 \`审查乙 | 远程Agent安卓\`：ref 不变；差异中恰好一条 changed_sessions（名称 审查乙，窗口字段不变），没有 changed_workspaces；二级菜单推送新的 level2_frame；之后名称不变时既无帧也无增量。
- 经由真实 WebSocket，窗口名为 node 的两个 Codex 面板的 level2_frame 携带名称 编码甲 与 审查乙（绝不是完整标题）、window_index "0" 以及原样标题。

**主见证**：TestUnifiedDisplayNamesIgnoreProviderAndNativeSessionName、TestSameTmuxFieldsSameNameAcrossProviders、TestNameOnlyChangeKeepsRefAndProducesDelta、TestUnifiedSessionNameFlowsFromTmuxFieldsToListingDeltaAndLevel2 与 TestUnifiedTitleSegmentInListingAndLevel2；另有 TestToSessionUsesWindowNameWhenTitleEmpty、TestToSessionPrefersTitleOverMeaningfulWindow、TestToSessionDoesNotFallBackToTmuxSessionName、TestDisplayNameDoesNotReadObservation、TestLevel2NameChangeKeepsIdentityAndChangesSnapshotKey 与 TestUnifiedSessionNameNativeMetadataCannotOverride，两次账本运行均为绿。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
