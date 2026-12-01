import parent from '@native/backend/l1/discovery/sessions-are-grouped-by-working-directory-and-named-from-tmux';
import scenario from '@native/backend/e2e/e2e-discovery-session-names-read-like-the-users-own-labels';
import t0 from '@repo/server/internal/sessionname/resolve_test.go';
import t1 from '@repo/server/internal/sessionname/resolve_strip_flags_braille_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A session name is resolved from the tmux window name, pane title, folder and foreground command alone, skipping shell and tool noise',
    zh: '会话名只由 tmux 窗口名、面板标题、文件夹与前台命令推导，并跳过 shell 与工具噪音',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`Resolve(windowName, paneTitle, cwd, currentCommand)\` with four strings read from tmux; the command may be empty. Provider, status and a native session name are not inputs.

**State / Branches**
- Cleaning, applied to every candidate until nothing changes: control characters removed (control whitespace becomes a space); surrounding spaces trimmed; one pair of matching surrounding \`"\` or \`'\` removed; leading status marks \`◐ ◓ ◑ ◒ ✳ ● ○ ◌ ✓ ✔\` and leading Braille characters (U+2800–U+28FF) removed with the spaces after them; trailing \`*\` removed.
- Candidates: the cleaned window name; the cleaned title split on \`|\` and on a \`-\` that has whitespace (any Unicode space) on both sides, each segment cleaned again. Empty candidates are dropped.
- Project: the last segment of the directory after trimming trailing \`/\` or \`\\\`; none when that is empty, \`.\` or \`..\`. A candidate equal to the project or to the whole trimmed directory is project-only.
- A candidate that is not project-only is noise and dropped when it is only \`|\`, \`-\` and spaces, or when, after removing surrounding \`[…]\` and trailing \`* ! # ~\`, it is empty, only separators, one of \`tmux node nodejs sh bash zsh fish dash ksh csh tcsh ssh sshd login env sudo π claude_code\`, or the basename of the foreground command.
- Choice: a non-project candidate before a project-only one; a title segment before the window name; then the leftmost title segment. Candidates with the same key keep the better-ranked one, with its own casing.
- Result: the best non-project candidate; else the project; else \`未命名会话\`.

**Boundary Rules**
- Keys are case-folded after NFC normalization: NODE equals node, Π equals π.
- Only whole candidates match: node-proxy, project-review and my-project-review are kept.
- The returned text is the cleaned candidate, not its noise-stripped form: review! and C# come back as they are; a hyphen inside a word (fix-login) does not split.
- No truncation, and the tmux session name is never consulted.
- A change of leading status mark alone never changes the name.

**Expected Output / Refusal** (window, title, cwd, command → name)
- \`[tmux]\`, 解决中转站的问题, /work/多agent协作, tmux → 解决中转站的问题 (title).
- zsh, \`π - 多agent开发leader - 多agent协作\`, /work/多agent协作, zsh → 多agent开发leader (title).
- \`node!\`, \`多 agent leader | 多agent协作\`, /work/多agent协作, node → 多 agent leader (title).
- smoke-luna, 多agent协作, /work/多agent协作, node → smoke-luna (window, because the title is project-only); with cwd /work/other-project → 多agent协作 (title).
- reviewer, \`architect | project\`, /work/project, node → architect; NODE, \`Reviewer | REVIEWER | project\`, /work/project, node → Reviewer; node, \`project|reviewer|reviewer\`, /work/project, empty → reviewer.
- node, empty, /work/node, node → node (project); zsh, \`π - project\`, /work/project/, zsh → project (project); future-cli, \`审查任务 | project\`, /work/project, future-cli → 审查任务.
- empty, empty, /work/alpha, empty → alpha (project); cwd \`/\`, \`.\` or \`..\` with nothing else → 未命名会话 (placeholder).
- \`eight-rust-luna*\`, \`⠠ Aaron\` or \`⠦ Aaron\`, /Volumes/nvme/Projects/Aaron, bash → eight-rust-luna (window).
- node, \`\\x01"审查任务"\\t|\\tproject\`, /work/project, node → 审查任务; node, \`任务\\u00a0-\\u00a0/work/project\`, /work/project, node → 任务; \`node!*\`, \`任务 | project\` → 任务.

**Primary witness**: TestResolveSpecExamples (19 rows) and TestResolveStripsWindowFlagsAndBrailleTitleState, with the other twelve resolve_test cases (provider-shaped inputs, control characters and quotes, Unicode whitespace hyphen, status mark change, window flags, case folding, fallbacks, substrings, no session name and no truncation, cleaning, key folding, title over window), all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- \`Resolve(windowName, paneTitle, cwd, currentCommand)\`，四个字符串都来自 tmux；命令可以为空。provider、状态与原生会话名都不是输入。

**状态与分支**
- 清洗，对每个候选反复执行直到不再变化：去掉控制字符（控制类空白变为空格）；去掉两端空格；去掉一对配对的外层 \`"\` 或 \`'\`；去掉开头的状态符号 \`◐ ◓ ◑ ◒ ✳ ● ○ ◌ ✓ ✔\` 与开头的盲文字符（U+2800–U+28FF）及其后的空格；去掉末尾的 \`*\`。
- 候选：清洗后的窗口名；清洗后的标题按 \`|\` 以及两侧都是空白（任意 Unicode 空白）的 \`-\` 切分，每段再清洗。空候选丢弃。
- 工程名：目录去掉末尾 \`/\` 或 \`\\\` 后的最后一段；为空、\`.\` 或 \`..\` 时没有工程名。与工程名或整个（去尾后的）目录相同的候选是“仅工程”候选。
- 非“仅工程”的候选在以下情况视为噪音并丢弃：只由 \`|\`、\`-\` 与空格组成；或去掉外层 \`[…]\` 与末尾 \`* ! # ~\` 之后为空、只剩分隔符、属于 \`tmux node nodejs sh bash zsh fish dash ksh csh tcsh ssh sshd login env sudo π claude_code\`，或等于前台命令的基名。
- 选择：非工程候选优先于“仅工程”候选；标题片段优先于窗口名；再按标题片段从左到右。键相同的候选只保留排名更好的一个，保留它自己的大小写。
- 结果：最好的非工程候选；否则工程名；否则 \`未命名会话\`。

**边界约束**
- 键先做 NFC 归一化再做大小写折叠：NODE 等于 node，Π 等于 π。
- 只比较整个候选：node-proxy、project-review 与 my-project-review 都保留。
- 返回的是清洗后的候选，而不是去噪后的形式：review! 与 C# 原样返回；词内连字符（fix-login）不切分。
- 不截断，也从不参考 tmux 会话名。
- 只改变开头状态符号不会改变名称。

**预期输出与拒收条件**（窗口、标题、目录、命令 → 名称）
- \`[tmux]\`、解决中转站的问题、/work/多agent协作、tmux → 解决中转站的问题（标题）。
- zsh、\`π - 多agent开发leader - 多agent协作\`、/work/多agent协作、zsh → 多agent开发leader（标题）。
- \`node!\`、\`多 agent leader | 多agent协作\`、/work/多agent协作、node → 多 agent leader（标题）。
- smoke-luna、多agent协作、/work/多agent协作、node → smoke-luna（窗口，因为标题是“仅工程”）；目录为 /work/other-project 时 → 多agent协作（标题）。
- reviewer、\`architect | project\`、/work/project、node → architect；NODE、\`Reviewer | REVIEWER | project\`、/work/project、node → Reviewer；node、\`project|reviewer|reviewer\`、/work/project、空 → reviewer。
- node、空、/work/node、node → node（工程名）；zsh、\`π - project\`、/work/project/、zsh → project（工程名）；future-cli、\`审查任务 | project\`、/work/project、future-cli → 审查任务。
- 空、空、/work/alpha、空 → alpha（工程名）；目录为 \`/\`、\`.\` 或 \`..\` 且无其他输入 → 未命名会话（占位）。
- \`eight-rust-luna*\`、\`⠠ Aaron\` 或 \`⠦ Aaron\`、/Volumes/nvme/Projects/Aaron、bash → eight-rust-luna（窗口）。
- node、\`\\x01"审查任务"\\t|\\tproject\`、/work/project、node → 审查任务；node、\`任务\\u00a0-\\u00a0/work/project\`、/work/project、node → 任务；\`node!*\`、\`任务 | project\` → 任务。

**主见证**：TestResolveSpecExamples（19 行）与 TestResolveStripsWindowFlagsAndBrailleTitleState，以及 resolve_test 的其余十二个用例（provider 形态的输入、控制字符与引号、Unicode 空白连字符、状态符号变化、窗口标志、大小写折叠、回退、子串、不用会话名且不截断、清洗、键折叠、标题优先于窗口），两次账本运行均为绿。`,
  },
  scripts: [t0, t1],
} satisfies L2;
