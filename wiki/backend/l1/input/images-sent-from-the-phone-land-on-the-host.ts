import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Images sent from the phone are stored on the host and their path can be pasted into the agent's input before the message is sent",
    zh: "手机发送的图片保存到主机，其路径可以在消息发送前粘贴到 agent 的输入中",
  },
  text: {
    en: `Realises ${native}.

- An upload must carry the pairing token; without it the request is refused.
- Each file has a size limit and the upload folder has a total limit; a request that would cross the folder limit is refused with an explicit storage-full answer and nothing is deleted on the user's behalf. The folder limit is only enforced when the folder can be listed.
- A stored file gets a fresh, unique name inside the upload folder, and the answer returns its host path.
- The client can ask the daemon to paste that path into the session ahead of the message; the daemon remembers the last pasted path per session, so the following send that carries the same path waits only the rest of the settle time and does not paste it again.`,
    zh: `落实 ${native}。

- 上传必须携带配对令牌；没有令牌的请求被拒绝。
- 单个文件有大小上限，上传目录有总量上限；会越过目录上限的请求以明确的存储已满答复拒绝，且不会替用户删除任何文件。目录总量上限只在目录可以被列出时生效。
- 保存的文件在上传目录中获得一个全新的唯一名称，答复返回它在主机上的路径。
- 客户端可以请求守护进程在消息之前把该路径粘贴到会话中；守护进程按会话记住最近一次粘贴的路径，随后携带同一路径的发送只等待剩余的稳定时间，且不再重复粘贴。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [21, 22] },
  ],
} satisfies L1;
