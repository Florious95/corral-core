import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Images sent from the phone are stored on the host so their path can be given to the agent",
    zh: "手机发送的图片保存到主机，以便把路径交给 agent",
  },
  text: {
    en: `Realises ${native}.

- An upload must carry the pairing token; without it the request is refused.
- Each file has a size limit and the upload folder has a total limit; a request that would cross the folder limit is refused with an explicit storage-full answer and nothing is deleted on the user's behalf.
- A stored file gets a fresh, unique name inside the upload folder, and the answer returns its host path.`,
    zh: `落实 ${native}。

- 上传必须携带配对令牌；没有令牌的请求被拒绝。
- 单个文件有大小上限，上传目录有总量上限；会越过目录上限的请求以明确的存储已满答复拒绝，且不会替用户删除任何文件。
- 保存的文件在上传目录中获得一个全新的唯一名称，答复返回它在主机上的路径。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [21, 22] },
  ],
} satisfies L1;
