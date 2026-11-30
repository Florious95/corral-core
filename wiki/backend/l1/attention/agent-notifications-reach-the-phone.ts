import call from '@native/vision/agents-call-the-user-when-needed';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Notifications raised by agents on the host are stored by the daemon and delivered to connected phones",
    zh: "主机上 agent 发出的通知由守护进程保存并送达已连接的手机",
  },
  text: {
    en: `Realises ${call}.

- A small command-line tool lets an agent on the host post a notification to the daemon over a private local socket; by default it names the tmux session it runs in, and an explicit session option or environment variable can name another session that the daemon currently lists.
- The daemon validates each notification and writes it to its history file before pushing it live to the connected clients that negotiated notification support; a client whose send queue is full misses the live push, and any client can page through the retained history it missed.`,
    zh: `落实 ${call}。

- 一个小型命令行工具让主机上的 agent 通过私有的本地 socket 向守护进程发送通知；默认指向它所在的 tmux 会话，也可以通过显式的会话选项或环境变量指向守护进程当前列出的其他会话。
- 守护进程先校验每条通知并写入历史文件，再实时推送给已协商通知能力的已连接客户端；发送队列已满的客户端会错过实时推送，任何客户端都可以分页取回错过的保留历史。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [16, 17] },
  ],
} satisfies L1;
