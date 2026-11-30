import host from '@native/vision/host-is-the-only-runtime';
import network from '@native/vision/one-app-carries-its-own-network';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "The daemon runs once per host, reads its settings from flags and environment, and serves the LAN and, when given a key, the tailnet",
    zh: "守护进程每台主机只运行一份，从命令行参数与环境变量读取配置，服务局域网，并在给出密钥时同时服务 tailnet",
  },
  text: {
    en: `Realises ${host}, ${network}.

- Settings come from command-line flags, then environment variables, then defaults; there is no configuration file. The tailnet key is read only from the environment, never from the command line.
- A lock file in the state directory keeps a second daemon from starting on the same host.
- The daemon always listens on the LAN address. When a tailnet key is present it also brings up an embedded tailnet node and serves the same port there; a failed tailnet start stops the daemon instead of silently running LAN-only.
- On an interrupt or terminate signal it closes its listeners and the embedded node.`,
    zh: `落实 ${host}、${network}。

- 配置依次来自命令行参数、环境变量、默认值；没有配置文件。tailnet 密钥只从环境变量读取，从不出现在命令行上。
- 状态目录中的锁文件阻止同一主机上启动第二个守护进程。
- 守护进程始终在局域网地址上监听。存在 tailnet 密钥时，它还会拉起内嵌的 tailnet 节点并在同一端口提供服务；tailnet 启动失败会让守护进程退出，而不是悄悄只跑局域网。
- 收到中断或终止信号时，它关闭所有监听器和内嵌节点。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [11, 13] },
  ],
} satisfies L1;
