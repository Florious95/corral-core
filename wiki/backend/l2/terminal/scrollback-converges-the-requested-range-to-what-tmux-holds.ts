import parent from '@native/backend/l1/terminal/history-is-fetched-page-by-page';
import scenario from '@native/backend/e2e/e2e-terminal-scrolling-up-fetches-history-page-by-page';
import t0 from '@repo/server/internal/api/perf14_independent_oracle_test.go';
import t1 from '@repo/server/internal/api/perf14_mutation_bound_test.go';
import t2 from '@repo/server/internal/api/perf14_real_page_oracle_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/scrollback-converges-the-requested-range-to-what-tmux-holds.md',
  title: {
    en: 'A scrollback request is converged against the history size and pane height tmux reports at that moment, with one metadata query and at most one capture, and refused before tmux when malformed',
    zh: '历史请求按 tmux 当下报告的历史行数与面板高度收敛，只做一次元数据查询、至多一次截取；格式错误的请求在接触 tmux 之前就被拒绝',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- An authenticated connection sends \`scrollback\` with \`req_id\` ≥ 1, \`ref\`, \`from_line\` (int32; 0 is the top screen row, negative values are history above it) and \`count\` ≥ 1 (uint32). No subscription is required; the ref must be listed in the catalog.
- One metadata query, \`display-message -p -t <pane> "#{history_size} #{pane_height}"\`, gives H and G. The catalog's recorded pane height is ignored.

**State / Branches**
- \`count\` 0, \`req_id\` 0 or an empty ref: \`error\` code \`invalid_field\` naming the field; tmux is not contacted.
- Ref not listed: \`error\` code \`session_not_found\`, reason "unknown session ref".
- Metadata query fails, its output does not parse, H < 0 or G ≤ 0: \`error\` code \`session_not_found\`, reason "pane unavailable"; no capture.
- With oldest = −H, bottom = G − 1 and last = from_line + count − 1, computed in 64-bit:
  - last ≤ oldest (the page lies entirely above history): start = oldest, end = min(oldest + count − 1, −1).
  - from_line > bottom (entirely below the screen): end = bottom, start = max(bottom − count + 1, oldest).
  - otherwise: start = max(from_line, oldest), end = min(last, bottom); if start > end then end = start.
- H = 0 with a page above the screen gives (0, −1): no capture at all (see the reply contract for the placeholder page).

**Boundary Rules**
- If no catalog has been published yet, the request first waits for the initial scan (bounded at 30 s).
- Exactly one metadata query and at most one capture, \`capture-pane -e -p -S <start> -E <end>\`; no other tmux operation runs for the request.
- If the pane changes between the metadata query and the capture, there is no retry; the page holds what the capture returned.
- Table (H, G, from_line, count → start, end): 26, 10, −40, 5 → −26, −22; 26, 10, −30, 5 → −26, −22; 26, 10, −28, 5 → −26, −24; 26, 10, −2, 5 → −2, 2; 26, 10, −4, 4 → −4, −1; 26, 10, 0, 3 → 0, 2; 26, 10, 7, 8 → 7, 9; 26, 10, 20, 3 → 7, 9; 26, 10, 20, 100 → −26, 9; 26, 3 (catalog says 40), 20, 4 → −1, 2; 26, 40 (catalog says 3), 35, 8 → 35, 39; 0, 10, 0, 3 → 0, 2; 0, 10, −2, 4 → 0, 1; 26, 10, −2147483648, 4294967295 → −26, 9; 26, 10, 2147483647, 4294967295 → −26, 9; 26, 10, −2147483648, 1 → −26, −26; 26, 10, 0, 1 → 0, 0; 2147483648, 10, −2147483648, 1 → −2147483648, −2147483648.

**Expected Output / Refusal**
- \`scrollback\` with \`count\` 0: an \`error\` frame and no tmux command at all.
- Each of pane missing, output "not-integers", history −1, height 0: exactly one metadata query, no capture, an \`error\` frame (code \`session_not_found\` for the missing pane).
- Metadata 26/10, then the pane becomes 30 history rows and 8 rows high before the capture; request (20, 3): capture [7, 9] returns one row, the reply has from_line 7, line_count 1 and body "M+0000000007"; at most 2 metadata queries, 2 captures and 4 operations in total.
- Real tmux, 40x10 pane after 60 rows (history 51), catalog height 40: (−100, 4) → from_line −51 with ROW000–ROW003; (−3, 3) → −3 with ROW048–ROW050, three times in a row; (−1, 3) → −1 with ROW050–ROW052; (8, 2) → 8 with ROW059 and a blank row; (30, 3) → 7 with ROW058, ROW059 and a blank row; on the alternate screen (0, 2) → 0 with ALT000, ALT001.

**Primary witness**: TestPerf14HandlerRangeTable, TestPerf14ZeroCountRejectedBeforeTmux, TestPerf14MetadataFailureDoesNotCapture and TestPerf14MetadataCaptureChangeDoesNotRetryForever (the production frame dispatch and handler with only the tmux executable replaced by a recording stub), GREEN in both ledger runs; TestPerf14RealStaticPagesAndActualGeometry against real tmux, GATED-GREEN: it runs only with \`PERF14_REAL_ROOT\` set to an absolute scratch root and passed in the gated run.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 已认证的连接发送 \`scrollback\`，带 \`req_id\` ≥ 1、\`ref\`、\`from_line\`（int32；0 是屏幕首行，负数是其上方的历史）与 \`count\` ≥ 1（uint32）。不要求已订阅；ref 必须在目录中。
- 一次元数据查询 \`display-message -p -t <pane> "#{history_size} #{pane_height}"\` 得到 H 与 G。目录里记录的面板高度被忽略。

**状态与分支**
- \`count\` 为 0、\`req_id\` 为 0 或 ref 为空：\`error\`，code \`invalid_field\`，指明字段；不接触 tmux。
- ref 不在目录中：\`error\`，code \`session_not_found\`，reason "unknown session ref"。
- 元数据查询失败、输出无法解析、H < 0 或 G ≤ 0：\`error\`，code \`session_not_found\`，reason "pane unavailable"；不截取。
- 令 oldest = −H、bottom = G − 1、last = from_line + count − 1（64 位计算）：
  - last ≤ oldest（整页在历史之上）：start = oldest，end = min(oldest + count − 1, −1)。
  - from_line > bottom（整页在屏幕之下）：end = bottom，start = max(bottom − count + 1, oldest)。
  - 其他：start = max(from_line, oldest)，end = min(last, bottom)；若 start > end 则 end = start。
- H = 0 且页在屏幕之上时得到 (0, −1)：完全不截取（占位页见回复契约）。

**边界约束**
- 若目录尚未发布，请求先等待首次扫描（上限 30 秒）。
- 恰好一次元数据查询、至多一次截取 \`capture-pane -e -p -S <start> -E <end>\`；该请求不执行任何其他 tmux 操作。
- 元数据查询与截取之间面板若有变化，不重试；页内容就是截取返回的内容。
- 对照表（H, G, from_line, count → start, end）：26, 10, −40, 5 → −26, −22；26, 10, −30, 5 → −26, −22；26, 10, −28, 5 → −26, −24；26, 10, −2, 5 → −2, 2；26, 10, −4, 4 → −4, −1；26, 10, 0, 3 → 0, 2；26, 10, 7, 8 → 7, 9；26, 10, 20, 3 → 7, 9；26, 10, 20, 100 → −26, 9；26, 3（目录记为 40）, 20, 4 → −1, 2；26, 40（目录记为 3）, 35, 8 → 35, 39；0, 10, 0, 3 → 0, 2；0, 10, −2, 4 → 0, 1；26, 10, −2147483648, 4294967295 → −26, 9；26, 10, 2147483647, 4294967295 → −26, 9；26, 10, −2147483648, 1 → −26, −26；26, 10, 0, 1 → 0, 0；2147483648, 10, −2147483648, 1 → −2147483648, −2147483648。

**预期输出与拒收条件**
- \`count\` 为 0 的 \`scrollback\`：一帧 \`error\`，且没有任何 tmux 命令。
- 面板不存在、输出为 "not-integers"、历史为 −1、高度为 0 这四种情形：恰好一次元数据查询、不截取、一帧 \`error\`（面板不存在时 code 为 \`session_not_found\`）。
- 元数据为 26/10，截取前面板变为历史 30 行、高 8 行；请求 (20, 3)：截取 [7, 9] 只返回一行，回复 from_line 7、line_count 1、正文 "M+0000000007"；元数据查询至多 2 次、截取至多 2 次、总共至多 4 次操作。
- 真实 tmux，40x10 面板输出 60 行后（历史 51），目录高度 40：(−100, 4) → from_line −51，内容 ROW000–ROW003；(−3, 3) → −3，内容 ROW048–ROW050，连续三次相同；(−1, 3) → −1，内容 ROW050–ROW052；(8, 2) → 8，内容 ROW059 与一个空行；(30, 3) → 7，内容 ROW058、ROW059 与一个空行；备用屏幕上 (0, 2) → 0，内容 ALT000、ALT001。

**主见证**：TestPerf14HandlerRangeTable、TestPerf14ZeroCountRejectedBeforeTmux、TestPerf14MetadataFailureDoesNotCapture 与 TestPerf14MetadataCaptureChangeDoesNotRetryForever（生产的帧分发与处理器，只把 tmux 可执行文件换成一个记录参数的替身），两次账本运行均为绿；真实 tmux 的 TestPerf14RealStaticPagesAndActualGeometry 为门控绿：只有把 \`PERF14_REAL_ROOT\` 设为一个绝对路径的临时根时才运行，门控运行中通过。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
