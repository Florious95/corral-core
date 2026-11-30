import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Sessions are grouped into workspaces by working directory and get a display name derived from tmux fields",
    zh: "会话按工作目录聚合为工作区，显示名由 tmux 字段推导",
  },
  text: {
    en: `Realises ${fleet}.

- A workspace is the set of panes that share one working directory; the session name never decides grouping.
- Each session's display name is chosen from the tmux window name, the pane title and the project folder name, skipping shell and tool noise, so the list reads like the user's own naming.`,
    zh: `落实 ${fleet}。

- 工作区是共享同一工作目录的面板集合；会话名从不决定分组。
- 每个会话的显示名从 tmux 窗口名、面板标题与工程目录名中选出，跳过 shell 与工具噪音，使列表读起来就像用户自己的命名。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-two-level-grouping.md', lines: [11, 17] },
  ],
} satisfies L1;
