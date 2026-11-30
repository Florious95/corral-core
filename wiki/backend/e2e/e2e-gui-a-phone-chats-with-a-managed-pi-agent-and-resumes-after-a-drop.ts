import structured from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { RunSession } from '@repo/server/internal/guirpc/supervisor.go';
import { WaitReady, SocketPath, Available, Activity } from '@repo/server/internal/guirpc/worker.go';
import { conversationEventPrefix } from '@repo/server/internal/api/conversation.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A phone chats with a managed Pi agent over the existing connection and resumes where it left off after a drop',
    zh: '手机通过现有连接与托管的 Pi agent 对话，掉线后从中断处续接',
  },
  text: {
    en: `Tentative: no single driver runs phone, daemon, worker and Pi in one run at f41ed2682; the two halves run as GREEN white-box journeys. Validates ${structured}.

**Executor**: two white-box journeys under the server module, no phone and no real Pi CLI.
- TestConversationSubscribeRelaysReplayAndCommands: a real WebSocket server from the api test harness, a real Unix socket to a fake worker that speaks the worker socket protocol. GREEN in both ledger runs.
- TestWorkerServesSocketAndCleansUp: the real worker loop with the test binary standing in for Pi (TestFakePi as a child process), a real Unix socket client. GREEN in both ledger runs.
- No case of the black-box harness covers conversations, and that harness does not build at f41ed2682.

**What a pass requires**: conversation_v1 is acknowledged only by a daemon with a GUI directory; the subscription opens with conversation_ready and replays records with increasing seq; a prompt produces the agent's records in order without usage fields; a command outside the whitelist is refused visibly with the same id; a resubscription with the last stream and seq gets only newer records; the listing marks the pane as a Pi conversation; quitting the agent ends the stream as exited and removes the worker's files.

**Code this scenario drives that no import can name**: the connection's subscribe, relay, command and create handlers, the server's command filter and conversation-pane marking, and the worker's serve, attach and ingest methods.

**What this track cannot prove**: the real Pi CLI's record shapes beyond the pinned fixture, conversation_create end to end (no case runs it), image attachments, the slow-client drop at 256 queued records, and how the phone renders anything.`,
    zh: `待定：在 f41ed2682 上没有任何一个驱动在一次运行中走通手机、守护进程、工作进程与 Pi；两半分别作为白盒旅程运行且为绿。验证 ${structured}。

**执行者**：服务端模块中的两个白盒旅程，不需要手机，也不需要真实的 Pi CLI。
- TestConversationSubscribeRelaysReplayAndCommands：api 测试夹具中的真实 WebSocket 服务器，加一条通往假工作进程的真实 Unix socket，假工作进程讲工作进程的 socket 协议。两次账本运行均为绿。
- TestWorkerServesSocketAndCleansUp：真实的工作进程循环，由测试二进制充当 Pi（以子进程运行 TestFakePi），加一个真实的 Unix socket 客户端。两次账本运行均为绿。
- 黑盒夹具中没有覆盖对话的用例，而且该夹具在 f41ed2682 上无法编译。

**通过条件**：只有带 GUI 目录的守护进程才确认 conversation_v1；订阅以 conversation_ready 开始，并按递增 seq 重放记录；一次提示按顺序产生代理的记录，且不含用量字段；白名单之外的命令以相同 id 明确拒绝；带上次的流标识和 seq 重新订阅只收到更新的记录；列表把该面板标为 Pi 对话；退出代理时流以 exited 结束，工作进程的文件被删除。

**本场景驱动、但无法通过导入命名的代码**：连接上的订阅、转发、命令与创建处理，服务端的命令过滤与对话面板标记，以及工作进程的 serve、attach 与 ingest 方法。

**本轨道无法证明的内容**：真实 Pi CLI 在固定样本之外的记录形状、conversation_create 的端到端行为（没有用例运行它）、图片附件、256 条排队上限下的慢客户端断开，以及手机如何渲染。`,
  },
  steps: [
    {
      en: 'Start agentmirrord with a state directory so that it derives a private GUI directory, connect a WebSocket client and authenticate with the capabilities list ["conversation_v1"]; expect auth_ack to echo conversation_v1.',
      zh: '用一个状态目录启动 agentmirrord，使其派生出私有 GUI 目录；连接 WebSocket 客户端并以能力列表 ["conversation_v1"] 认证；预期 auth_ack 回显 conversation_v1。',
    },
    {
      en: 'Send conversation_create with req_id 1, the workspace and anchor ref of an existing pane, provider "pi" and a name; expect conversation_created with ok true and a ref, and a new window running agentmirrord gui-worker whose socket answers.',
      zh: '发送 conversation_create，req_id 为 1，带上已有面板的工作区与锚点 ref、provider "pi" 和名称；预期收到 ok 为 true 且带 ref 的 conversation_created，并出现一个运行 agentmirrord gui-worker 的新窗口，其 socket 可以应答。',
    },
    {
      en: 'Send conversation_subscribe for that ref; expect conversation_ready with a stream, reset true and running false.',
      zh: '对该 ref 发送 conversation_subscribe；预期收到带流标识、reset 为 true、running 为 false 的 conversation_ready。',
    },
    {
      en: 'Send conversation_command with id "c1" and command {"type":"prompt","message":"ping"}; expect conversation_event records with increasing seq: response, agent_start, the user message_start, the assistant message_start, a text_delta message_update without a usage field, the assistant message_end and agent_settled.',
      zh: '发送 id 为 "c1"、command 为 {"type":"prompt","message":"ping"} 的 conversation_command；预期收到 seq 递增的 conversation_event 记录：response、agent_start、用户的 message_start、助手的 message_start、不含 usage 字段的 text_delta 类 message_update、助手的 message_end 与 agent_settled。',
    },
    {
      en: 'Send conversation_command with id "c2" and command {"type":"bash","command":"rm -rf /"}; expect one conversation_event without seq whose event is a response with id "c2" and success false, and nothing reaching the agent.',
      zh: '发送 id 为 "c2"、command 为 {"type":"bash","command":"rm -rf /"} 的 conversation_command；预期收到一条不带 seq 的 conversation_event，其事件是 id 为 "c2"、success 为 false 的 response，且没有任何内容到达代理。',
    },
    {
      en: 'Break the stream while the agent lives; expect conversation_closed with reason "lost". Subscribe again with the stream and the last seq seen as after_seq; expect conversation_ready with reset false and only records with a higher seq.',
      zh: '在代理存活时打断流；预期收到原因为 "lost" 的 conversation_closed。带上流标识并以最后看到的 seq 作为 after_seq 重新订阅；预期收到 reset 为 false 的 conversation_ready，且只重放 seq 更大的记录。',
    },
    {
      en: 'Send a list request; expect the managed pane as a session with conversation true, provider "pi" and activity "idle" or "working".',
      zh: '发送列表请求；预期托管面板作为一个会话出现，conversation 为 true、provider 为 "pi"、activity 为 "idle" 或 "working"。',
    },
    {
      en: 'Quit the agent from its pane with Ctrl-C; expect conversation_closed with reason "exited", and the worker socket and state file gone from the GUI directory.',
      zh: '在面板中按 Ctrl-C 退出代理；预期收到原因为 "exited" 的 conversation_closed，GUI 目录中的工作进程 socket 与状态文件都已删除。',
    },
  ],
  drives: [run, RunSession, WaitReady, SocketPath, Available, Activity, conversationEventPrefix],
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [13, 15] },
  ],
} satisfies Scenario;
