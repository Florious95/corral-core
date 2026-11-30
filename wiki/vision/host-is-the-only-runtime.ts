export default {
  title: {
    en: 'The host is the only runtime; the phone is a screen and a keyboard',
    zh: '主机是唯一运行时，手机只是显示器和键盘',
  },
  text: {
    en: 'Agents keep running where they already run, inside the user\'s own tmux on the host. The server attaches to what is already there as a sidecar, never asks anything to restart for it, and adopts every existing agent with no migration. The phone only shows and types.',
    zh: 'Agent 继续在它们原本运行的地方运行——主机上用户自己的 tmux 里。服务端以 sidecar 方式挂到已经存在的会话上，从不要求任何东西为它重启，存量 agent 零迁移即被纳管。手机只负责显示和输入。',
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [11, 13] },
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [17, 17] },
  ],
} satisfies Vision;
