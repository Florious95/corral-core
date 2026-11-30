import parent from '@native/backend/l1/terminal/opening-a-session-shows-the-current-screen-then-streams-changes';
import scenario from '@native/backend/e2e/e2e-terminal-opening-a-session-shows-the-phone-sized-screen-then-live-output';
import t0 from '@repo/server/internal/bridge/capture_state_test.go';
import t1 from '@repo/server/internal/api/ws_handler_mouse_test.go';
import t2 from '@repo/server/internal/bridge/bridge_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A full frame is one tmux command group that reads size, cursor and mouse modes together with the coloured screen, and the active mouse modes are replayed in front of it',
    zh: '一份全屏帧来自同一组 tmux 命令，同时读出尺寸、光标、鼠标模式与带颜色的屏幕，并把正在生效的鼠标模式重放在前面',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A subscribe, a resize repaint or a snapshot refresh captures the pane with one tmux invocation of three commands joined by \`;\`: \`display-message -p -t <pane> '#{pane_width}|#{pane_height}|#{cursor_x}|#{cursor_y}|#{mouse_any_flag}|#{mouse_standard_flag}|#{mouse_button_flag}|#{mouse_all_flag}|#{mouse_sgr_flag}'\`, then \`capture-pane -e -p -t <pane>\`, then \`capture-pane -J -p -t <pane>\`.

**State / Branches**
- No LF after the first line: refused (\`tmux: missing capture metadata\`).
- The first line is not nine \`|\`-separated fields: refused (\`tmux: capture metadata needs nine fields\`).
- A field is not a non-negative integer, or one of the five mouse fields is above 1: refused (\`tmux: invalid capture field <i>: "<value>"\`).
- Width or height 0, cursor_x above the width, or cursor_y not below the height: refused (\`tmux: invalid capture geometry/cursor\`). cursor_x equal to the width is accepted: it is tmux's pending autowrap at the right margin.
- Fewer than \`height\` LF-terminated rows in the physical capture: refused (\`tmux: incomplete physical capture\`).
- The joined capture after those rows has 0 rows or more than \`height\` rows: refused (\`tmux: invalid joined capture row count <n>\`).
- Otherwise the frame holds the physical rows (with colour escapes), the size, the cursor, the five mouse flags, and "has soft-wrapped rows" when the joined capture has fewer rows than the physical one.

**Boundary Rules**
- Screen, cursor and mouse state come from one command group, never from separate round trips.
- Wrap state is read only from LF counts; no cell width or ANSI parsing is involved.
- The mouse prefix never enables any-motion tracking (1003): all-motion is replayed as 1000 + 1002.

**Expected Output / Refusal**
- Bytes sent to the client: the mouse prefix, then the physical rows with trailing LFs removed, then \`ESC[<cursor_y+1>;<cursor_x+1>H\`.
- Mouse prefix: empty when mouse_any_flag is 0; otherwise \`\\x1b[?1000h\` when standard, button or all-motion tracking is on, then \`\\x1b[?1002h\` when button or all-motion is on, then \`\\x1b[?1006h\` when SGR is on. Standard alone gives \`\\x1b[?1000h\`; button + SGR and all-motion + SGR both give \`\\x1b[?1000h\\x1b[?1002h\\x1b[?1006h\`.
- An 80x24 pane that enabled 1002 + 1006, switched to red and printed 79, 80 or 81 \`x\`: 80 columns, 24 rows, mouse any/button/SGR on, data containing \`\\x1b[31m\` and exactly 24 LFs, soft-wrapped only for 81, cursor (79, 0) and (80, 0) for 79 and 80.
- Replies \`missing newline\`, a three-field header, zero width, cursor_x 5 of width 4, a mouse flag 2, and physical or joined captures with too few or too many rows are all refused.
- Single-purpose primitives, kept with their own cases: \`capture-pane -e -p -t <pane>\` returns printed text with its colour escapes (\`\\x1b[31m\`); the five-flag mouse reader returns button + SGR only for an app that enabled 1002 + 1006 and all false for a bare \`sh\`. At f41ed2682 no production path calls these two primitives; full frames use the command group above.

**Primary witness**: TestCaptureStateNativeWrapAndPendingRightMargin (subtests 79, 80, 81; real tmux, needs \`python3\` on the host) and TestCaptureStateRejectsMalformedReply (capture_state_test.go); TestMouseModePrefixUsesActiveTrackingAndSGR (ws_handler_mouse_test.go); TestSnapshotContainsPrintedOutput, TestSnapshotPreservesColorEscapes, TestMouseModeReadsActiveTmuxFlags and TestMouseModeBareShellIsDisabled (bridge_test.go). All GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 订阅、调整尺寸后的重绘或快照刷新，都用一次 tmux 调用截取面板，其中三条命令以 \`;\` 连接：\`display-message -p -t <pane> '#{pane_width}|#{pane_height}|#{cursor_x}|#{cursor_y}|#{mouse_any_flag}|#{mouse_standard_flag}|#{mouse_button_flag}|#{mouse_all_flag}|#{mouse_sgr_flag}'\`，然后 \`capture-pane -e -p -t <pane>\`，再然后 \`capture-pane -J -p -t <pane>\`。

**状态与分支**
- 第一行之后没有换行：拒收（\`tmux: missing capture metadata\`）。
- 第一行不是以 \`|\` 分隔的九个字段：拒收（\`tmux: capture metadata needs nine fields\`）。
- 某字段不是非负整数，或五个鼠标字段之一大于 1：拒收（\`tmux: invalid capture field <i>: "<value>"\`）。
- 宽或高为 0、cursor_x 大于宽度、或 cursor_y 不小于高度：拒收（\`tmux: invalid capture geometry/cursor\`）。cursor_x 等于宽度可以接受：那是 tmux 在右边界处待换行的状态。
- 物理截取中以换行结尾的行少于 \`height\` 行：拒收（\`tmux: incomplete physical capture\`）。
- 这些行之后的合并截取为 0 行或多于 \`height\` 行：拒收（\`tmux: invalid joined capture row count <n>\`）。
- 否则帧中包含物理行（带颜色转义）、尺寸、光标、五个鼠标标志；合并截取的行数少于物理行数时标记为"含软换行"。

**边界约束**
- 屏幕、光标与鼠标状态来自同一组命令，绝不分多次往返读取。
- 换行状态只由换行符计数得出，不涉及单元格宽度或 ANSI 解析。
- 鼠标前缀从不开启任意移动跟踪（1003）：全移动模式以 1000 + 1002 重放。

**预期输出与拒收条件**
- 发给客户端的字节：鼠标前缀，然后去掉末尾换行的物理行，再然后 \`ESC[<cursor_y+1>;<cursor_x+1>H\`。
- 鼠标前缀：mouse_any_flag 为 0 时为空；否则在标准、按键或全移动跟踪开启时先放 \`\\x1b[?1000h\`，按键或全移动开启时再放 \`\\x1b[?1002h\`，SGR 开启时再放 \`\\x1b[?1006h\`。仅标准得到 \`\\x1b[?1000h\`；按键 + SGR 与全移动 + SGR 都得到 \`\\x1b[?1000h\\x1b[?1002h\\x1b[?1006h\`。
- 一个 80x24 面板开启 1002 + 1006、切到红色并输出 79、80 或 81 个 \`x\`：80 列、24 行，鼠标 any/button/SGR 开启，数据含 \`\\x1b[31m\` 且恰好 24 个换行，仅 81 时含软换行，79 与 80 时光标分别为 (79, 0) 与 (80, 0)。
- 回复 \`missing newline\`、三字段头、宽度为零、宽 4 时 cursor_x 为 5、鼠标标志为 2，以及物理或合并截取行数过少或过多，全部拒收。
- 保留了各自用例的单一用途原语：\`capture-pane -e -p -t <pane>\` 返回带颜色转义（\`\\x1b[31m\`）的已输出文本；五标志鼠标读取对开启 1002 + 1006 的程序只返回按键 + SGR，对裸 \`sh\` 全部为假。在 f41ed2682 上没有生产路径调用这两个原语；全屏帧使用上面那组命令。

**主见证**：TestCaptureStateNativeWrapAndPendingRightMargin（子用例 79、80、81；真实 tmux，需要主机上有 \`python3\`）与 TestCaptureStateRejectsMalformedReply（capture_state_test.go）；TestMouseModePrefixUsesActiveTrackingAndSGR（ws_handler_mouse_test.go）；TestSnapshotContainsPrintedOutput、TestSnapshotPreservesColorEscapes、TestMouseModeReadsActiveTmuxFlags 与 TestMouseModeBareShellIsDisabled（bridge_test.go）。两次账本运行均为绿。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
