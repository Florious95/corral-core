import host from '@native/vision/host-is-the-only-runtime';
import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Agents can be started next to an existing session and sessions can be closed from the phone",
    zh: "可以从手机在已有会话旁启动 agent，也可以关闭会话",
  },
  text: {
    en: `Realises ${host}, ${fleet}.

- A create request names an anchor session and one of the agent launchers the host offers; the daemon opens a new tmux window in the same working directory and starts that agent there, or answers with a precise reason (invalid field, target not found, provider unavailable, unsupported option, launch failed).
- A close request ends the pane it names and answers whether it did.
- A preview of the latest attached image is kept per session for a short time so the client can show it.`,
    zh: `落实 ${host}、${fleet}。

- 创建请求指定一个锚点会话和主机提供的某个 agent 启动器；守护进程在同一工作目录下打开新的 tmux 窗口并在其中启动该 agent，或给出精确原因（字段非法、目标不存在、提供方不可用、选项不支持、启动失败）。
- 关闭请求结束它所指定的面板，并答复是否成功。
- 每个会话短时间保留最近一次附带图片的预览，供客户端显示。`,
  },
} satisfies L1;
