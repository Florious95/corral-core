import parent from '@native/backend/l1/discovery/the-current-users-tmux-servers-are-discovered';
import scenario from '@native/backend/e2e/e2e-discovery-a-phone-lists-every-agent-grouped-by-project';
import t0 from '@repo/server/internal/discovery/model_test.go';
import t1 from '@repo/server/internal/discovery/pr29_live_rename_red_test.go';
import t2 from '@repo/server/internal/discovery/scan_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/each-tmux-server-is-read-with-one-nine-field-pane-query.md',
  title: {
    en: 'Each reachable tmux server is read with one list-panes query of nine fields, and a malformed line drops only that pane',
    zh: '每个可达的 tmux 服务器用一条九字段的 list-panes 查询读取，畸形行只丢弃该面板',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- One allowed socket that accepted the dial.
- The daemon runs \`tmux -S <socket> list-panes -a -F <format>\` with \`TMUX\` removed from the child environment and a 5 s limit. The format prints nine fields per pane: \`#{session_name}\`, \`#{window_index}\`, \`#{pane_id}\`, the directory (\`#{pane_current_path}\`, or the pane option \`#{@corral_cwd}\` when that is empty), \`#{pane_current_command}\`, \`#{pane_pid}\`, \`#{pane_title}\`, \`#{pane_width}x#{pane_height}\` and \`#{window_name}\`, separated by the unit-separator byte 0x1F.

**State / Branches**
- A line containing the byte 0x1F is split on it; otherwise a line containing the four-character text \`\\037\` (how tmux 3.4/3.5 on Linux prints that byte) is split on that text; otherwise it is split on \`|\`.
- Exactly nine fields, an integer window index and a size \`<int>x<int>\`: the pane is kept. A pane pid that is not an integer is kept as 0.
- Fewer or more than nine fields, a non-integer window index, a size without \`x\`, or a non-integer width or height: that line is skipped and the other lines of the same socket are kept. Empty lines are ignored.

**Boundary Rules**
- A pane title containing \`|\` survives whole when the line is separated by 0x1F or \`\\037\`.
- Every kept pane carries the socket path it was read from; session name, window index, window name, pane title, pane id, directory, command, pid, width and height are carried unchanged.
- A failing tmux query makes the socket unreachable for this scan (stale-socket rules); it never fails the scan.

**Expected Output / Refusal**
- \`alpha|2|%3|/workspaces/eng|zsh|4242|✳ eng-shell|120x30|wiki-r5-acceptance-tester\` parses to session alpha, window index 2, pane %3, directory /workspaces/eng, command zsh, pid 4242, title "✳ eng-shell", width 120, height 30, window name wiki-r5-acceptance-tester.
- A \`\\037\`-separated line with title "编码甲 | 远程Agent安卓" keeps that whole title, session agent-codex, command codex and window name node.
- A 0x1F-separated line with title "⠙ 多 agent leader | 多agent协作" keeps session 46, pane %169, pid 92501 and the whole title.
- Rejected without a panic: an empty line; lines with 5, 6, 8 or 10 pipe-separated fields; window index \`notanint\`; size \`80\`, \`ax24\` or \`80xb\`.
- Through a real tmux server, the pane carries the exact socket path of that server, and after \`rename-window\` the window name wiki-r5-acceptance-tester next to the unchanged session name alpha.

**Primary witness**: TestParsePaneLineValid, TestParsePaneLineLinuxTmuxOctalUS, TestParsePaneLineMalformed, TestPR29CodexPipeTitleSurvivesDiscoveryParse, TestDiscoverCarriesSocketThrough and TestDiscoverCarriesWindowNameThrough, all GREEN in both ledger runs. The PR29 case builds its line from the format by substitution, so its directory field is not what tmux would print; it does not assert the directory.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一个接受了拨号的放行 socket。
- 守护进程执行 \`tmux -S <socket> list-panes -a -F <格式>\`，子进程环境去掉 \`TMUX\`，上限 5 秒。格式为每个面板输出九个字段：\`#{session_name}\`、\`#{window_index}\`、\`#{pane_id}\`、目录（\`#{pane_current_path}\`，为空时取面板选项 \`#{@corral_cwd}\`）、\`#{pane_current_command}\`、\`#{pane_pid}\`、\`#{pane_title}\`、\`#{pane_width}x#{pane_height}\` 与 \`#{window_name}\`，以单元分隔符字节 0x1F 分隔。

**状态与分支**
- 含 0x1F 字节的行按它切分；否则含四字符文本 \`\\037\`（Linux 上 tmux 3.4/3.5 打印该字节的方式）的行按该文本切分；否则按 \`|\` 切分。
- 恰好九个字段、窗口序号为整数、尺寸为 \`<整数>x<整数>\`：保留该面板。面板 PID 不是整数时按 0 保留。
- 字段少于或多于九个、窗口序号非整数、尺寸不含 \`x\`、宽或高非整数：跳过该行，同一 socket 的其他行照常保留。空行忽略。

**边界约束**
- 行以 0x1F 或 \`\\037\` 分隔时，含 \`|\` 的面板标题完整保留。
- 每个保留的面板都带上读取它的 socket 路径；会话名、窗口序号、窗口名、面板标题、面板标识、目录、命令、PID、宽与高原样携带。
- tmux 查询失败使该 socket 在本次扫描中不可达（按陈旧 socket 规则处理），绝不让扫描失败。

**预期输出与拒收条件**
- \`alpha|2|%3|/workspaces/eng|zsh|4242|✳ eng-shell|120x30|wiki-r5-acceptance-tester\` 解析为会话 alpha、窗口序号 2、面板 %3、目录 /workspaces/eng、命令 zsh、PID 4242、标题 "✳ eng-shell"、宽 120、高 30、窗口名 wiki-r5-acceptance-tester。
- 以 \`\\037\` 分隔、标题为 "编码甲 | 远程Agent安卓" 的行完整保留该标题，以及会话 agent-codex、命令 codex、窗口名 node。
- 以 0x1F 分隔、标题为 "⠙ 多 agent leader | 多agent协作" 的行保留会话 46、面板 %169、PID 92501 与完整标题。
- 不崩溃地拒收：空行；以竖线分隔的 5、6、8 或 10 个字段；窗口序号 \`notanint\`；尺寸 \`80\`、\`ax24\` 或 \`80xb\`。
- 经由真实 tmux 服务器时，面板带该服务器的确切 socket 路径；执行 \`rename-window\` 后带窗口名 wiki-r5-acceptance-tester，会话名 alpha 不变。

**主见证**：TestParsePaneLineValid、TestParsePaneLineLinuxTmuxOctalUS、TestParsePaneLineMalformed、TestPR29CodexPipeTitleSurvivesDiscoveryParse、TestDiscoverCarriesSocketThrough 与 TestDiscoverCarriesWindowNameThrough，两次账本运行均为绿。PR29 用例用替换格式串的方式构造输入行，其目录字段并不是 tmux 会输出的内容；该用例不断言目录。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
