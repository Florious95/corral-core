import host from '@native/vision/host-is-the-only-runtime';
import network from '@native/vision/one-app-carries-its-own-network';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "The daemon runs once per state directory, reads its settings from flags and environment, and serves the LAN and, when given a key, the tailnet",
    zh: "守护进程每个状态目录只运行一份，从命令行参数与环境变量读取配置，服务局域网，并在给出密钥时同时服务 tailnet",
  },
  text: {
    en: `Realises ${host}, ${network}.

- Settings come from command-line flags, then environment variables, then defaults; there is no configuration file. The tailnet key is read only from the environment, never from the command line.
- A lock file in the state directory keeps a second daemon pointed at the same state directory from starting; daemons given different state directories run side by side.
- The daemon always listens on the LAN address. When a tailnet key is present it also brings up an embedded tailnet node after the LAN is serving and serves the same port there; if the tailnet node or its listener fails, the daemon logs the failure and keeps serving the LAN.
- On an interrupt or terminate signal it closes its listeners and the embedded node.`,
    zh: `落实 ${host}、${network}。

- 配置依次来自命令行参数、环境变量、默认值；没有配置文件。tailnet 密钥只从环境变量读取，从不出现在命令行上。
- 状态目录中的锁文件阻止指向同一状态目录的第二个守护进程启动；使用不同状态目录的守护进程可以并存。
- 守护进程始终在局域网地址上监听。存在 tailnet 密钥时，它会在局域网开始服务之后拉起内嵌的 tailnet 节点并在同一端口提供服务；tailnet 节点或其监听失败时，守护进程记录失败并继续服务局域网。
- 收到中断或终止信号时，它关闭所有监听器和内嵌节点。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [11, 13] },
  ],
} satisfies L1;
