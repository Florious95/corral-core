import native from '@native/vision/talking-to-an-agent-feels-native';
import state from '@native/vision/state-lives-on-the-host';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A managed Pi agent can be followed as a structured conversation that resumes after a drop and hands over to the terminal UI',
    zh: '托管的 Pi agent 可以以结构化对话跟随，断线后可续接，并能交还给终端界面',
  },
  text: {
    en: `Realises ${native}, ${state}.

- The phone can start a Pi agent as a managed worker beside an existing session. The worker runs in its own tmux pane, serves a private local socket, and the listing marks that pane as a conversation.
- Over the existing connection the phone subscribes to the conversation and receives Pi's own records as conversation events. A reconnecting phone gets a compacted replay and resumes after the last sequence it saw, and it is told why a stream ends.
- Phone commands are limited to a fixed list, reduced to the fields Pi needs and stamped before they reach Pi; a new Pi session resets the stream only when Pi itself confirms it.
- The same pane can be switched between the structured stream and Pi's own terminal UI on one session.
- The worker leaves out records the phone never renders. Pi's confirmation, selection, input and editor dialogs are cancelled by the worker; the phone cannot answer them. Records the worker does not handle are not passed on, and the plain terminal mirror of the pane keeps working.`,
    zh: `落实 ${native}、${state}。

- 手机可以在已有会话旁以托管 worker 的方式启动 Pi agent。worker 运行在自己的 tmux 面板中，提供一个私有的本地 socket，列表把该面板标记为对话。
- 手机通过现有连接订阅该对话，以对话事件的形式收到 Pi 自己的记录。重连的手机获得压缩后的回放，并从它看到的最后一个序号之后续接；流结束时会被告知原因。
- 手机命令只限于固定列表，被精简为 Pi 需要的字段并加盖标记后才交给 Pi；只有 Pi 自己确认时，新的 Pi 会话才会重置该流。
- 同一面板可以在结构化流与 Pi 自己的终端界面之间切换，会话保持不变。
- worker 去掉手机从不渲染的记录。Pi 的确认、选择、输入与编辑器对话框由 worker 取消，手机无法作答。worker 不处理的记录不会被转发，而该面板的普通终端镜像继续可用。`,
  },
} satisfies L1;
