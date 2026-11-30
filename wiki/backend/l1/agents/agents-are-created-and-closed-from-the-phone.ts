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
- A close request ends the pane its session reference names and answers whether it did; the daemon does not check that the pane was ever listed.
- When a managed worker is upgraded, its new process is started inside the same pane so the session keeps its place; if the replacement fails, the pane is left visible rather than closed.`,
    zh: `落实 ${host}、${fleet}。

- 创建请求指定一个锚点会话和主机提供的某个 agent 启动器；守护进程在同一工作目录下打开新的 tmux 窗口并在其中启动该 agent，或给出精确原因（字段非法、目标不存在、提供方不可用、选项不支持、启动失败）。
- 关闭请求结束其会话引用所指定的面板，并答复是否成功；守护进程不核对该面板是否曾出现在列表中。
- 托管 worker 升级时，新进程在同一面板内启动，会话保持原位；替换失败时面板保持可见，而不是被关闭。`,
  },
} satisfies L1;
