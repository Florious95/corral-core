import host from '@native/vision/host-is-the-only-runtime';
import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Every tmux server on the host is discovered, including private sockets, and panes whose working directory is unknown are left out",
    zh: "发现主机上的每一个 tmux 服务器，包括私有 socket；工作目录未知的面板不纳入",
  },
  text: {
    en: `Realises ${host}, ${fleet}.

- The daemon enumerates the tmux socket directories of the host, not only the default server, so agents running on private sockets are visible.
- Each pane is read with its server, pane identity, working directory, command and window names.
- A pane whose working directory cannot be determined (for example an exited keep-alive pane with no saved directory) does not enter the model, because it cannot be attributed to a project.
- A server that fails to answer does not take the others down with it.`,
    zh: `落实 ${host}、${fleet}。

- 守护进程枚举主机上的 tmux socket 目录，而不只是默认服务器，因此跑在私有 socket 上的 agent 也可见。
- 读取每个面板的所属服务器、面板标识、工作目录、命令与窗口名称。
- 无法确定工作目录的面板（例如没有保存目录的已退出保活面板）不进入模型，因为无法归属到任何工程。
- 某个服务器没有应答，不会连带其他服务器一起失效。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [23, 24] },
  ],
} satisfies L1;
