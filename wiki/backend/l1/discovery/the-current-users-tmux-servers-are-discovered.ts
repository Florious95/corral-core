import host from '@native/vision/host-is-the-only-runtime';
import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "The current user's tmux servers are discovered, private sockets included, and panes whose working directory is unknown are left out",
    zh: "发现当前用户的 tmux 服务器，包括私有 socket；工作目录未知的面板不纳入",
  },
  text: {
    en: `Realises ${host}, ${fleet}.

- The daemon enumerates the current user's tmux socket directories (under the tmux temporary directory and under the system temporary folders), not only the default server, so agents running on private sockets there are visible. Sockets named for tests or end-to-end runs, and servers started on custom socket paths elsewhere, are not scanned.
- Each pane is read with its server, pane identity, working directory, command and window names.
- A pane whose working directory cannot be determined (for example an exited keep-alive pane with no saved directory) does not enter the model, because it cannot be attributed to a project.
- A server that fails to answer does not take the others down with it.`,
    zh: `落实 ${host}、${fleet}。

- 守护进程枚举当前用户的 tmux socket 目录（位于 tmux 临时目录与系统临时文件夹下），而不只是默认服务器，因此跑在这些私有 socket 上的 agent 也可见。为测试或端到端运行命名的 socket，以及在其他自定义 socket 路径上启动的服务器，都不会被扫描。
- 读取每个面板的所属服务器、面板标识、工作目录、命令与窗口名称。
- 无法确定工作目录的面板（例如没有保存目录的已退出保活面板）不进入模型，因为无法归属到任何工程。
- 某个服务器没有应答，不会连带其他服务器一起失效。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [23, 24] },
  ],
} satisfies L1;
