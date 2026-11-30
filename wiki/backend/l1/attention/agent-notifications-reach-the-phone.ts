import call from '@native/vision/agents-call-the-user-when-needed';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Notifications raised by agents on the host are stored by the daemon and delivered to connected phones",
    zh: "主机上 agent 发出的通知由守护进程保存并送达已连接的手机",
  },
  text: {
    en: `Realises ${call}.

- A small command-line tool lets an agent on the host post a notification for its own tmux session to the daemon over a private local socket.
- The daemon validates and durably stores each notification before pushing it to connected clients; a client can page through the history it missed.`,
    zh: `落实 ${call}。

- 一个小型命令行工具让主机上的 agent 通过私有的本地 socket 为自己所在的 tmux 会话向守护进程发送通知。
- 守护进程先校验并持久保存每条通知，再推送给已连接的客户端；客户端可以分页取回错过的历史。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [16, 17] },
  ],
} satisfies L1;
