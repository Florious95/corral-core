import parent from '@native/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe';
import scenario from '@native/backend/e2e/e2e-catalog-only-agents-identified-by-the-accepted-probe-are-listed';
import t0 from '@repo/server/internal/nodeprobe/nodeprobe_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-probe-report-is-accepted-only-as-strict-schema-v1.md',
  title: {
    en: 'A probe report is accepted only as strict schema v1 for the requested socket, from a probe run with a sanitized environment and a time limit',
    zh: '探针报告只按请求 socket 的严格 schema v1 接受，探针以清洗过的环境并在时限内运行',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- One sample of one socket. The runner executes \`<binary> -S <socket>\` with a 5 s limit and an environment made of exactly \`NODEPROBE_FIXTURES=<titles corpus>\`, \`NODEPROBE_PROVIDERS=<providers corpus>\` and, when set in the daemon, \`LANG\`, \`LC_CTYPE\`, \`LC_ALL\`, \`PATH\`, \`HOME\`, \`TMPDIR\` and \`NODEPROBE_PI_ACTIVITY_DIR\`.

**State / Branches** (each rejection makes the sample fail)
- The socket path is not absolute.
- The process exits non-zero or runs past its limit.
- Standard output is not one JSON object of the schema; unknown fields are refused.
- \`schema_version\` is not 1; \`error\` is present (its \`kind\` and \`message\` go into the failure); \`socket\` differs from the requested socket.
- A node has an empty \`session\` or \`pane_id\`, an empty \`provider\`, an \`activity\` outside working/idle/unknown, a \`state\` different from \`activity\`, or a \`health\` outside normal/abnormal/unknown.
- Otherwise the report is returned whole, each node with its socket, workspace_path, project_name, session, window_index, window_name, pane_id, name, provider, state, activity, session_name (null stays absent), health, background_tasks, footer_error and evidence.

**Boundary Rules**
- No other daemon variable reaches the probe: a \`NODEPROBE_TEST_SECRET\` set in the daemon is absent from the probe's environment.
- A UTF-8 locale reaches the probe, so tmux rows with non-ASCII names stay well formed; with \`LANG\`, \`LC_CTYPE\` and \`LC_ALL\` all removed, the probe rejects such a row.
- A Pi node with activity unknown and health unknown is valid: a missing activity channel is not normal health.

**Expected Output / Refusal**
- Fake probes that print a report with \`error\` (kind tmux_inventory), print \`not-json\`, print schema_version 2, exit with code 7, or sleep 1 s under a 10 ms limit: every sample fails.
- A valid Pi row (activity idle, session_name null, workspace_path /tmp/project, project_name project, socket /s) is returned with those values.
- With \`LC_CTYPE=C.UTF-8\` in the daemon, a row whose window name is 中文标题 comes back with that window name; the probe environment holds a UTF-8 \`LC_CTYPE\` and no \`NODEPROBE_TEST_SECRET\`.

**Primary witness**: TestRunnerRejectsErrorMalformedVersionNonzeroAndTimeout (five subtests), TestRunnerPassesLocaleToUnicodeTmuxPaneAndTitle, TestAcceptedEnvLocaleOmissionIsUnicodeTmuxCounterexample and TestAcceptedUniquePiMissingChannelHealthIsUnknown, all GREEN in both ledger runs. TestRunnerValidAndClosedAxes is FLAKY (run A failed with "signal: killed" under its 1 s limit, run B passed) and is not counted. **Unwitnessed**: the node-level rejections, the refusal of unknown fields, a socket mismatch and a relative socket path.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 对一个 socket 的一次采样。运行器以 5 秒上限执行 \`<二进制> -S <socket>\`，环境恰好由 \`NODEPROBE_FIXTURES=<标题语料>\`、\`NODEPROBE_PROVIDERS=<provider 语料>\` 以及守护进程中已设置的 \`LANG\`、\`LC_CTYPE\`、\`LC_ALL\`、\`PATH\`、\`HOME\`、\`TMPDIR\` 与 \`NODEPROBE_PI_ACTIVITY_DIR\` 组成。

**状态与分支**（每种拒收都使本次采样失败）
- socket 路径不是绝对路径。
- 进程以非零码退出或超出时限。
- 标准输出不是一个符合 schema 的 JSON 对象；未知字段被拒收。
- \`schema_version\` 不是 1；存在 \`error\`（其 \`kind\` 与 \`message\` 写入失败信息）；\`socket\` 与请求的 socket 不同。
- 某个节点的 \`session\` 或 \`pane_id\` 为空、\`provider\` 为空、\`activity\` 不在 working/idle/unknown 之内、\`state\` 与 \`activity\` 不同，或 \`health\` 不在 normal/abnormal/unknown 之内。
- 否则整份报告原样返回，每个节点带 socket、workspace_path、project_name、session、window_index、window_name、pane_id、name、provider、state、activity、session_name（null 保持缺失）、health、background_tasks、footer_error 与 evidence。

**边界约束**
- 守护进程的其他变量都不会传给探针：守护进程中设置的 \`NODEPROBE_TEST_SECRET\` 不出现在探针环境中。
- UTF-8 区域设置会传给探针，因此含非 ASCII 名称的 tmux 行保持格式正确；去掉 \`LANG\`、\`LC_CTYPE\` 与 \`LC_ALL\` 后，探针拒收这样的行。
- activity 为 unknown、health 为 unknown 的 Pi 节点是有效的：活动通道缺失不等于健康正常。

**预期输出与拒收条件**
- 假探针分别输出带 \`error\`（kind 为 tmux_inventory）的报告、输出 \`not-json\`、输出 schema_version 2、以退出码 7 退出、在 10 毫秒上限下睡 1 秒：每次采样都失败。
- 一个有效的 Pi 行（activity idle、session_name 为 null、workspace_path 为 /tmp/project、project_name 为 project、socket 为 /s）按这些值返回。
- 守护进程中设置 \`LC_CTYPE=C.UTF-8\` 时，窗口名为 中文标题 的行按该窗口名返回；探针环境含 UTF-8 的 \`LC_CTYPE\`，且不含 \`NODEPROBE_TEST_SECRET\`。

**主见证**：TestRunnerRejectsErrorMalformedVersionNonzeroAndTimeout（五个子用例）、TestRunnerPassesLocaleToUnicodeTmuxPaneAndTitle、TestAcceptedEnvLocaleOmissionIsUnicodeTmuxCounterexample 与 TestAcceptedUniquePiMissingChannelHealthIsUnknown，两次账本运行均为绿。TestRunnerValidAndClosedAxes 为 FLAKY（运行 A 在其 1 秒上限下以 "signal: killed" 失败，运行 B 通过），不计入。**无见证**：节点级拒收、未知字段拒收、socket 不符以及相对 socket 路径。`,
  },
  scripts: [t0],
} satisfies L2;
