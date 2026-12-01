import parent from '@native/backend/l1/terminal/history-is-fetched-page-by-page';
import scenario from '@native/backend/e2e/e2e-terminal-scrolling-up-fetches-history-page-by-page';
import t0 from '@repo/server/internal/bridge/bridge_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "History size is read with one tmux query that transfers no history, and a page is one capture of exactly the requested top-relative rows",
    zh: '历史深度用一次不传输历史内容的 tmux 查询读取；一页历史是对所请求的、以屏顶为基准的行区间的一次截取',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- History metadata for one pane: \`display-message -p -t <pane> '#{history_size} #{pane_height}'\`.
- One history page for rows \`start\`..\`end\`: \`capture-pane -e -p -t <pane> -S <start> -E <end>\`.

**State / Branches**
- Metadata reply with other than two whitespace-separated fields: \`tmux: parse scrollback metadata "<reply>": want history_size pane_height\`.
- \`history_size\` not an integer or negative: \`tmux: parse history_size "<v>": want non-negative integer\`.
- \`pane_height\` not an integer or not positive: \`tmux: parse pane_height "<v>": want positive integer\`.
- Otherwise the history depth (rows above the visible screen) and the current pane height are returned.
- The page capture returns tmux's bytes unchanged, colour escapes included; tmux failures use the bridge error classes.

**Boundary Rules**
- Rows are tmux top-relative: 0 is the top visible row, negative rows are history above it. They are passed to tmux unchanged, with no screen-height translation.
- Counting history never captures it: the metadata is one display-message call.
- The pane height comes from tmux at the moment of the query, not from the discovery catalog.
- Clamping a client request to the available range and the binary reply header are decided above the bridge.

**Expected Output / Refusal**
- A 40x10 pane whose program printed 60 rows, each \`B\` plus a three-digit number plus 36 dots (exactly the 40-column width), reports history 51 and height 10.
- On that pane the page \`-S -30 -E -21\` is exactly the ten rows \`B022…\` through \`B031…\`, each followed by one LF, and nothing else.

**Primary witness**: TestScrollbackPagingRange (bridge_test.go; its fixture and oracle live in the helper file scrollback_strong_oracle_test.go, which holds no case of its own), GREEN in both ledger runs. Its API-layer twin TestScrollbackConvergedRange (api_tmux_test.go), built on a sibling fixture, was FLAKY: run A failed while the fixture still reported \`0 10\`.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一个面板的历史元数据：\`display-message -p -t <pane> '#{history_size} #{pane_height}'\`。
- 行 \`start\`..\`end\` 的一页历史：\`capture-pane -e -p -t <pane> -S <start> -E <end>\`。

**状态与分支**
- 元数据回复不是两个以空白分隔的字段：\`tmux: parse scrollback metadata "<reply>": want history_size pane_height\`。
- \`history_size\` 不是整数或为负：\`tmux: parse history_size "<v>": want non-negative integer\`。
- \`pane_height\` 不是整数或不为正：\`tmux: parse pane_height "<v>": want positive integer\`。
- 否则返回历史深度（可见屏幕之上的行数）与当前面板高度。
- 页面截取原样返回 tmux 的字节，包括颜色转义；tmux 失败沿用桥接错误分类。

**边界约束**
- 行号以屏顶为基准：0 是可见屏幕的第一行，负数是其上方的历史。行号原样交给 tmux，不按屏幕高度换算。
- 统计历史深度从不截取历史：元数据只是一次 display-message 调用。
- 面板高度取自查询那一刻的 tmux，而不是发现目录。
- 把客户端请求收敛到可用范围以及二进制回复头，由桥接层之上决定。

**预期输出与拒收条件**
- 一个 40x10 面板，其程序输出了 60 行，每行是 \`B\` 加三位数字再加 36 个点（恰好 40 列宽），报告历史 51、高度 10。
- 在该面板上，页面 \`-S -30 -E -21\` 恰好是 \`B022…\` 到 \`B031…\` 这十行，每行后跟一个换行，没有其他内容。

**主见证**：TestScrollbackPagingRange（bridge_test.go；其夹具与判定逻辑位于辅助文件 scrollback_strong_oracle_test.go，该文件本身没有用例），两次账本运行均为绿。它在 API 层的孪生用例 TestScrollbackConvergedRange（api_tmux_test.go）使用相似夹具，为 FLAKY：A 次运行失败，当时夹具仍报告 \`0 10\`。`,
  },
  scripts: [t0],
} satisfies L2;
