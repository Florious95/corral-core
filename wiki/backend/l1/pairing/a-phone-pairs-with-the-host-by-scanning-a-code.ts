import network from '@native/vision/one-app-carries-its-own-network';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "A phone pairs with the host by scanning a code that carries the token, the host's network addresses and the host identity",
    zh: "手机扫描一个携带令牌、主机网络地址与主机身份的码即与主机配对",
  },
  text: {
    en: `Realises ${network}.

- Without an explicit token the daemon generates one on first start, keeps it in a file only its owner can read, and reuses it after restarts; deleting that file and restarting revokes every paired phone.
- At start the daemon prints an onboarding code and guide listing the addresses found on the host's network interfaces (LAN first, then any tailnet address already on an interface, loopback last) and a stable host identity. The embedded tailnet node's own address is not added, because the code is printed before that node comes up.
- The daemon can announce itself on the local network and answers identity probes so a phone can confirm it reached the right host.`,
    zh: `落实 ${network}。

- 未显式提供令牌时，守护进程首次启动生成令牌，保存在只有属主可读的文件中，重启后复用；删除该文件再重启即吊销所有已配对的手机。
- 启动时守护进程打印配对码与指引，列出在主机网卡上找到的地址（先局域网，再是网卡上已有的 tailnet 地址，回环最后）以及稳定的主机身份。内嵌 tailnet 节点自己的地址不会被加入，因为配对码在该节点上线之前就已打印。
- 守护进程可以在局域网内通告自己，并回答身份探测，让手机确认连到的是正确的主机。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [28, 29] },
  ],
} satisfies L1;
