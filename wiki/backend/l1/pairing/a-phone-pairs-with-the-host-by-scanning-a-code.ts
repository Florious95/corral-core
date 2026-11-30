import network from '@native/vision/one-app-carries-its-own-network';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A phone pairs with the host by scanning a code that carries the token, the reachable addresses and the host identity",
    zh: "手机扫描一个携带令牌、可达地址与主机身份的码即与主机配对",
  },
  text: {
    en: `Realises ${network}.

- Without an explicit token the daemon generates one on first start, keeps it in a file only its owner can read, and reuses it after restarts; deleting that file and restarting revokes every paired phone.
- At start the daemon prints an onboarding code listing every address a phone may reach it on (LAN first, tailnet when enabled) and a stable host identity.
- The daemon can announce itself on the local network and answers identity probes so a phone can confirm it reached the right host.`,
    zh: `落实 ${network}。

- 未显式提供令牌时，守护进程首次启动生成令牌，保存在只有属主可读的文件中，重启后复用；删除该文件再重启即吊销所有已配对的手机。
- 启动时守护进程打印配对码，列出手机可以连上它的每一个地址（先局域网，启用时再加 tailnet）以及稳定的主机身份。
- 守护进程可以在局域网内通告自己，并回答身份探测，让手机确认连到的是正确的主机。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [28, 29] },
  ],
} satisfies L1;
