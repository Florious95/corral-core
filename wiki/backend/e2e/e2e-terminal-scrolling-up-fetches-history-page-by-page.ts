import history from '@native/backend/l1/terminal/history-is-fetched-page-by-page';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { scrollbackRangeFor, trimScrollbackTerminator } from '@repo/server/internal/api/ws_handler.go';
import { NewPane } from '@repo/server/internal/bridge/bridge.go';
import { EncodeBinary, DecodeBinary } from '@repo/server/internal/protocol/binary.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Scrolling up on the phone fetches history page by page, each page labelled with the range it really holds',
    zh: '在手机上向上滚动时逐页拉取历史，每一页都标明它实际包含的行区间',
  },
  text: {
    en: `Validates ${history}.

**Executor**: white-box journeys with a real isolated tmux pane at 40x10 that emits 60 deterministic rows, the real API server and a WebSocket client: TestScrollbackExactHeaderBytes (GREEN in both ledger runs) and TestScrollbackConvergedRange (FLAKY: it failed once in run A while its fixture waited for the history to reach 51 lines, passed in run B and 10 of 10 isolated runs). TestPerf14RealStaticPagesAndActualGeometry (GATED-GREEN, gate \`PERF14_REAL_ROOT\` set to an absolute scratch root) drives the same handler against real tmux without a socket. The black-box subtest scrollback_paging of TestLayer1 is RED: the harness module does not compile.

**What a pass requires**: a request with from_line -5 and count 3 returns a scrollback frame (kind 3) for the ref with the req_id echoed, from_line -5, line_count 3 and exactly the rows A047, A048, A049 joined by LF, with the 12-byte big-endian header right after the ref; a request with from_line -500 and count 100 returns from_line -51, line_count 51 and the rows A001 to A051.

**What this track cannot prove**: the phone's viewport anchoring and page stitching, scroll smoothness, the client's prefetch policy, and full-screen TUIs on the alternate screen (their history is not in tmux; the gated oracle only checks visible-row paging there).

**Code this scenario drives that no import can name** (methods): the connection's scrollback handler and range step, and the bridge pane's scrollback metadata and capture.`,
    zh: `验证 ${history}。

**执行者**：白盒旅程，使用一个 40x10、输出 60 行确定内容的真实隔离 tmux 面板、真实 API 服务器与 WebSocket 客户端：TestScrollbackExactHeaderBytes（两次账本运行均为绿）与 TestScrollbackConvergedRange（不稳定：A 次运行中夹具等待历史达到 51 行时失败一次，B 次运行通过，单独运行 10 次全过）。TestPerf14RealStaticPagesAndActualGeometry（门控绿，门控为把 \`PERF14_REAL_ROOT\` 设为一个绝对路径的临时根）不经 socket、直接对真实 tmux 驱动同一处理器。TestLayer1 的黑盒子用例 scrollback_paging 为红：夹具模块无法编译。

**通过条件**：from_line -5、count 3 的请求返回该 ref 的历史帧（kind 3），回显 req_id，from_line -5、line_count 3，正文恰好是 A047、A048、A049 三行以 LF 连接，12 字节大端头部紧跟在 ref 之后；from_line -500、count 100 的请求返回 from_line -51、line_count 51 以及 A001 到 A051 各行。

**本轨道无法证明的内容**：手机视口如何锚定与拼接分页、滚动是否流畅、客户端的预取策略，以及备用屏幕上的全屏 TUI（它们的历史不在 tmux 中；门控预言机在那里只检查可见行分页）。

**本场景驱动、但无法用导入表达的代码**（方法）：连接的历史处理器与区间收敛步骤，以及桥接面板的历史元数据查询与截取。`,
  },
  steps: [
    {
      en: 'Start an isolated tmux pane running the row emitter, subscribe at 40x10 so the geometry is set before emission, then signal the emitter; wait until history_size is 51 and pane_height is 10.',
      zh: '启动运行行输出程序的隔离 tmux 面板，先以 40x10 订阅以便在输出前定好尺寸，再通知程序开始输出；等到 history_size 为 51、pane_height 为 10。',
    },
    {
      en: 'Send scrollback with req_id 0x0e140002, from_line -5 and count 3; check the decoded payload and the raw bytes: magic "RA", version 1, kind 3, the ref length, then req_id, from_line -5 and line_count 3 in big-endian, then the three rows.',
      zh: '发送 req_id 0x0e140002、from_line -5、count 3 的 scrollback；检查解码结果与原始字节：魔数 "RA"、版本 1、kind 3、ref 长度，随后是大端的 req_id、from_line -5 与 line_count 3，再后是三行内容。',
    },
    {
      en: 'Send scrollback with from_line -500 and count 100; expect the converged page from_line -51, line_count 51 with the oldest rows.',
      zh: '发送 from_line -500、count 100 的 scrollback；预期收敛后的页为 from_line -51、line_count 51，内容是最旧的各行。',
    },
  ],
  script: play0,
  drives: [NewServer, scrollbackRangeFor, trimScrollbackTerminator, NewPane, EncodeBinary, DecodeBinary],
  sources: [
    { file: 'wiki/sources/2026-08-09-instant-open-local-scroll.md', lines: [16, 19] },
  ],
} satisfies Scenario;
