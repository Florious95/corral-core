import isolation from '@native/vision/mirroring-never-depends-on-interpretation';
import native from '@native/vision/talking-to-an-agent-feels-native';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Supported agents can also be shown as a structured conversation, and anything unrecognised falls back without breaking the terminal",
    zh: "受支持的 agent 还可以以结构化对话呈现，无法识别的内容会降级，且不影响终端",
  },
  text: {
    en: `Realises ${isolation}, ${native}.

- For agents the host can run in a structured mode (a Pi worker, a Cursor agent session), the daemon relays their conversation as typed messages, tool cards, approvals and questions, and forwards the user's replies.
- Content the adapter does not recognise is shown through a safe fallback, never silently dropped, and the plain terminal mirror of the same agent keeps working.`,
    zh: `落实 ${isolation}、${native}。

- 对于主机能以结构化模式运行的 agent（Pi 工作进程、Cursor agent 会话），守护进程把它们的对话转为有类型的消息、工具卡片、审批与提问，并转发用户的回复。
- 适配器无法识别的内容通过安全的降级方式显示，绝不被悄悄丢弃，同一 agent 的普通终端镜像继续可用。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
  ],
} satisfies L1;
