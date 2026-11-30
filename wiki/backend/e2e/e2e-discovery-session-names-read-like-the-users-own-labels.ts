import grouped from '@native/backend/l1/discovery/sessions-are-grouped-by-working-directory-and-named-from-tmux';
import { Resolve } from '@repo/server/internal/sessionname/resolve.go';
import { sessionFromPane, buildSnapshot } from '@repo/server/internal/api/listing.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'Session names in the list read like the labels the user gave in tmux, and a rename reaches the phone without changing the session',
    zh: '列表中的会话名读起来就像用户在 tmux 中起的名字，改名送达手机且不改变会话身份',
  },
  text: {
    en: `Tentative: no driver at f41ed2682 renames a real tmux window or title and observes the result on a connected client. Validates ${grouped}.

**Executor**: pure unit tests of the name algorithm plus white-box journeys inside the server module (a real WebSocket server in-process, a mutable discovery source, a fake probe); no phone and no real tmux.

**Driver**: TestUnifiedTitleSegmentInListingAndLevel2 (real WebSocket, level2_frame names) and TestUnifiedSessionNameFlowsFromTmuxFieldsToListingDeltaAndLevel2 (listing, list_delta and level-2 output for three successive names), both GREEN in both ledger runs; neither touches real tmux.

**What a pass requires**: each session's name is the first meaningful pane title segment, else a meaningful window name, else the folder name, else 未命名会话; shell and tool names (node, zsh, tmux and the like) and the folder name itself never become the name when anything better exists; the tmux session name is never used; a title change yields a list_delta whose only entry is a changed_sessions record with the same ref and the new name, with no changed_workspaces record.

**What this track cannot prove**: how real agent CLIs set their titles over time, and how the phone displays long names.`,
    zh: `待定：f41ed2682 上没有任何驱动去重命名真实 tmux 窗口或标题，并在已连接客户端上观察结果。验证 ${grouped}。

**执行者**：名称算法的纯单元测试，加上服务端模块内的白盒旅程（进程内真实 WebSocket 服务器、可变发现源、假探针）；没有手机，也没有真实 tmux。

**驱动**：TestUnifiedTitleSegmentInListingAndLevel2（真实 WebSocket，level2_frame 中的名称）与 TestUnifiedSessionNameFlowsFromTmuxFieldsToListingDeltaAndLevel2（连续三次改名时的列表、list_delta 与二级输出），两次账本运行均为绿；两者都不触及真实 tmux。

**通过条件**：每个会话的名称依次取第一个有意义的面板标题片段、有意义的窗口名、文件夹名，最后是 未命名会话；只要有更好的候选，shell 与工具名（node、zsh、tmux 等）以及文件夹名本身都不会成为名称；从不使用 tmux 会话名；标题变化时产生的 list_delta 只含一条 changed_sessions 记录，ref 不变、名称为新值，没有 changed_workspaces 记录。

**本轨道无法证明的内容**：真实 agent CLI 随时间如何设置标题，以及手机如何显示长名称。`,
  },
  steps: [
    {
      en: 'In folder /work/project start three agent panes: one with window name smoke-luna and title "多agent协作", one with window name node and title "reviewer | project", one with window name zsh and an empty title.',
      zh: '在文件夹 /work/project 中启动三个 agent 面板：一个窗口名 smoke-luna、标题 "多agent协作"；一个窗口名 node、标题 "reviewer | project"；一个窗口名 zsh、标题为空。',
    },
    {
      en: 'Connect, authenticate and send list; expect the names 多agent协作, reviewer and project, and none equal to a tmux session name.',
      zh: '连接、认证并发送 list；预期名称依次为 多agent协作、reviewer 与 project，且没有一个等于 tmux 会话名。',
    },
    {
      en: 'Change the second pane title to "architect | project"; expect a list_delta with one changed_sessions entry carrying the same ref and the name architect, and no changed_workspaces.',
      zh: '把第二个面板的标题改为 "architect | project"；预期收到 list_delta，其中只有一条 changed_sessions，ref 不变、名称为 architect，且没有 changed_workspaces。',
    },
  ],
  drives: [Resolve, sessionFromPane, buildSnapshot],
  sources: [
    { file: 'wiki/sources/2026-08-09-two-level-grouping.md', lines: [16, 17] },
  ],
} satisfies Scenario;
