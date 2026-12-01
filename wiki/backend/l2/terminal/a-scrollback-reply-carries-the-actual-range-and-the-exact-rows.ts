import parent from '@native/backend/l1/terminal/history-is-fetched-page-by-page';
import scenario from '@native/backend/e2e/e2e-terminal-scrolling-up-fetches-history-page-by-page';
import t0 from '@repo/server/internal/api/api_tmux_test.go';
import t1 from '@repo/server/internal/api/perf14_independent_oracle_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-scrollback-reply-carries-the-actual-range-and-the-exact-rows.md',
  title: {
    en: 'A scrollback reply is one binary frame whose 12-byte header gives the converged start and the number of rows actually returned, followed by exactly those rows',
    zh: '历史回复是一帧二进制，其 12 字节头部给出收敛后的起点与实际返回的行数，后面紧跟的正是这些行',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A converged range (start, end) for a \`scrollback\` request (see the range contract) and the bytes the capture returned for it.

**State / Branches**
- Range (0, −1), empty history: no capture; body "\\n", from_line 0, line_count 1.
- Capture fails: \`error\` code \`session_not_found\` reason "pane unavailable" when the pane is gone, else code \`internal\` reason "scrollback failed".
- Capture succeeds: remove exactly one trailing LF (the capture's terminator), then line_count = number of remaining LF + 1; a body that is empty after trimming becomes "\\n" with line_count 1.
- The frame cannot be encoded: \`error\` code \`internal\` reason "cannot encode scrollback".

**Boundary Rules**
- Frame layout: "RA", version byte 1, kind 3, one ref-length byte, the ref, then \`req_id\` (4 bytes big-endian unsigned, echoed), \`from_line\` (4 bytes big-endian signed, the converged start), \`line_count\` (4 bytes big-endian unsigned), then the rows' ANSI bytes. The codec rules of that layout belong to the binary-frame contract; this contract fixes the values the server writes into it.
- Real blank rows are kept, trailing or interior; a capture without a final LF is not trimmed further; one non-empty unterminated row counts as 1.
- Exactly one reply per request.
- Captured bytes are bounded by the page: 400 rows of 13 bytes cost exactly 5200 captured bytes whether H is 400, 10 000 or 100 000; the metadata answer stays at most 96 bytes.

**Expected Output / Refusal**
- H 0, G 10, request (−400, 400): no capture; reply from_line 0, line_count 1, body "\\n".
- Rows −1 non-empty with or without a final LF: line_count 1; rows −2..−1 unterminated: line_count 2.
- One blank row: body "\\n", line_count 1; three blank rows: body "\\n\\n", line_count 3; a row then three blank rows: line_count 4; a blank row between two rows: line_count 3.
- Real tmux, 40x10 pane with 60 rows "A001…" to "A060…" (history 51), \`req_id\` 0x0e140002, (−5, 3): from_line −5, line_count 3, body rows A047, A048, A049 joined by LF; the raw header bytes match the decoded values.
- Same pane, (−500, 100): from_line −51, line_count 51, body rows A001 to A051.

**Primary witness**: TestScrollbackExactHeaderBytes (real tmux, real WebSocket, GREEN in both runs), TestPerf14PageLineContentOracle, TestPerf14EmptyHistoryDoesNotCaptureScreen and TestPerf14HandlerBoundedCaptureWork (GREEN in both runs). TestScrollbackConvergedRange is FLAKY: it failed in run A while its fixture waited for the history to reach 51 (metadata "0 10" after 3 s) and passed in run B and in 10 of 10 isolated runs; it is not counted as a witness, and a defect row records the fixture timing. No case covers a page larger than the 1 MiB frame limit.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 某个 \`scrollback\` 请求收敛后的区间 (start, end)（见区间契约），以及截取为它返回的字节。

**状态与分支**
- 区间 (0, −1)，历史为空：不截取；正文 "\\n"，from_line 0，line_count 1。
- 截取失败：面板已不存在时 \`error\` code \`session_not_found\` reason "pane unavailable"，否则 code \`internal\` reason "scrollback failed"。
- 截取成功：恰好去掉一个结尾 LF（截取的分隔符），然后 line_count = 剩余 LF 数 + 1；去掉后正文为空则改为 "\\n"，line_count 1。
- 帧无法编码：\`error\` code \`internal\` reason "cannot encode scrollback"。

**边界约束**
- 帧布局："RA"、版本字节 1、kind 3、一个 ref 长度字节、ref，然后是 \`req_id\`（4 字节大端无符号，回显）、\`from_line\`（4 字节大端有符号，收敛后的起点）、\`line_count\`（4 字节大端无符号），再后是各行的 ANSI 字节。该布局的编解码规则属于二进制帧契约；本契约规定服务端写入其中的值。
- 真实空行保留，无论在结尾还是中间；没有结尾 LF 的截取不再多去；单个未终止的非空行计为 1 行。
- 每个请求恰好一个回复。
- 截取字节数受页大小约束：400 行、每行 13 字节，不论 H 是 400、10 000 还是 100 000，截取都恰好 5200 字节；元数据答复不超过 96 字节。

**预期输出与拒收条件**
- H 0、G 10，请求 (−400, 400)：不截取；回复 from_line 0、line_count 1、正文 "\\n"。
- 第 −1 行非空，有无结尾 LF：line_count 1；−2..−1 两行且无结尾 LF：line_count 2。
- 一个空行：正文 "\\n"，line_count 1；三个空行：正文 "\\n\\n"，line_count 3；一行接三个空行：line_count 4；两行中间夹一个空行：line_count 3。
- 真实 tmux，40x10 面板输出 "A001…" 到 "A060…" 共 60 行（历史 51），\`req_id\` 0x0e140002，请求 (−5, 3)：from_line −5、line_count 3，正文为 A047、A048、A049 三行以 LF 连接；原始头部字节与解码值一致。
- 同一面板请求 (−500, 100)：from_line −51、line_count 51，正文为 A001 到 A051 各行。

**主见证**：TestScrollbackExactHeaderBytes（真实 tmux、真实 WebSocket，两次运行均为绿）、TestPerf14PageLineContentOracle、TestPerf14EmptyHistoryDoesNotCaptureScreen 与 TestPerf14HandlerBoundedCaptureWork（两次运行均为绿）。TestScrollbackConvergedRange 不稳定：A 次运行中夹具 3 秒内没等到历史达到 51（元数据为 "0 10"）而失败，B 次运行与单独 10 次运行均通过；它不计为见证，夹具时序问题已记为缺陷行。没有用例覆盖超过 1 MiB 帧上限的页。`,
  },
  scripts: [t0, t1],
} satisfies L2;
