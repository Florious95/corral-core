import notifications from '@native/backend/l1/attention/agent-notifications-reach-the-phone';
import { run, tmuxSessionRef } from '@repo/server/cmd/corral-notify/main.go';
import { NotificationSocketPath, ListenNotificationSocket } from '@repo/server/internal/api/notifications.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { New } from '@repo/server/internal/notify/store.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'An agent runs corral-notify inside its tmux pane and a connected phone receives the notification, named after that pane',
    zh: 'agent 在自己的 tmux 面板里运行 corral-notify，已连接的手机收到以该面板命名的通知',
  },
  text: {
    en: `Tentative: no driver walks this journey end to end at f41ed2682. The command-line half and the WebSocket half are each run by a separate white-box test, and nothing connects them through the daemon's private socket. Validates ${notifications}.

**Executor (two halves, not joined)**:
- TestMinimalNotificationDerivesTMUXRefWithoutAgentName runs the real corral-notify entry point with TMUX and TMUX_PANE set and checks the request that reaches a fake HTTP server listening on a Unix socket. The daemon is not involved.
- TestPublishedNotificationReachesNegotiatedClient calls the server's publish method in process and checks the notification frame on a real WebSocket client that negotiated notifications_v1. The command-line tool and the private socket are not involved.
Both are GREEN in both ledger runs. No test drives the private socket handler, and no black-box script exists.

**Code this scenario drives that no import can name**: the server's publish method and the private socket's HTTP handler are methods.

**What a pass would require**: corral-notify exits 0 and prints the daemon's JSON answer with \`accepted\` true; the phone, authenticated with capability \`notifications_v1\`, receives a \`notification\` frame whose \`body\`, \`level\` and \`session_ref\` match the request and whose \`agent_name\` is derived from the pane (the pane's window name "developer" in the test fixture); a later \`notifications_sync\` returns the same record.

**What this track cannot prove**: system notifications on the phone, delivery while the phone is not connected, and the CLI's exit codes 3, 4 and 5, which no test drives.`,
    zh: `待定：在 f41ed2682 上没有驱动端到端走完这段旅程。命令行一半和 WebSocket 一半各由一个白盒测试运行，没有任何测试经过守护进程的私有 socket 把两者连起来。验证 ${notifications}。

**执行者（两半，未连通）**：
- TestMinimalNotificationDerivesTMUXRefWithoutAgentName 在设置了 TMUX 与 TMUX_PANE 的环境中运行真实的 corral-notify 入口，检查到达一个监听 Unix socket 的假 HTTP 服务器的请求；不涉及守护进程。
- TestPublishedNotificationReachesNegotiatedClient 在进程内调用服务器的发布方法，检查协商了 notifications_v1 的真实 WebSocket 客户端收到的通知帧；不涉及命令行工具和私有 socket。
两者在两次账本运行中均为绿。没有测试驱动私有 socket 的处理器，也没有黑盒脚本。

**本场景驱动、但无法用导入表达的代码**：服务器的发布方法和私有 socket 的 HTTP 处理器都是方法。

**通过所需的条件**：corral-notify 以 0 退出，并打印守护进程返回的 JSON，其中 \`accepted\` 为 true；以能力 \`notifications_v1\` 认证的手机收到 \`notification\` 帧，其 \`body\`、\`level\` 与 \`session_ref\` 与请求一致，\`agent_name\` 由面板推导（测试夹具中为面板窗口名 "developer"）；随后的 \`notifications_sync\` 能取回同一条记录。

**本轨道无法证明的内容**：手机上的系统通知、手机未连接时的送达，以及没有任何测试驱动的 CLI 退出码 3、4、5。`,
  },
  steps: [
    {
      en: 'Start the daemon with a state directory; it opens notify.sock under that directory (or a corral-notify-<hash>.sock file in the temp directory when the path would be 100 bytes or longer) with mode 0600.',
      zh: '以一个状态目录启动守护进程；它在该目录下打开 notify.sock（路径达到 100 字节或更长时，改在临时目录下使用 corral-notify-<hash>.sock），权限为 0600。',
    },
    {
      en: 'Connect a phone client, authenticate with capabilities ["notifications_v1"], and expect auth_ack to list notifications_v1 and carry notification_state.',
      zh: '连接手机客户端，以 capabilities ["notifications_v1"] 认证，预期 auth_ack 列出 notifications_v1 并带有 notification_state。',
    },
    {
      en: 'Inside a tmux pane whose window name is developer, run corral-notify "检查全部通过" --title 完成 --level success.',
      zh: '在窗口名为 developer 的 tmux 面板中运行 corral-notify "检查全部通过" --title 完成 --level success。',
    },
    {
      en: 'Expect corral-notify to exit 0 and print JSON with accepted true and a decimal seq; expect the phone to receive a notification frame with that body, level success, the pane\'s session_ref and agent_name developer.',
      zh: '预期 corral-notify 以 0 退出并打印 accepted 为 true、带十进制 seq 的 JSON；预期手机收到 notification 帧，其 body 为该正文、level 为 success、session_ref 为该面板、agent_name 为 developer。',
    },
    {
      en: 'Send notifications_sync with req_id 1 and no cursor; expect a notifications_page with ok true, order asc and the record among its items.',
      zh: '发送 req_id 为 1、不带游标的 notifications_sync；预期收到 ok 为 true、order 为 asc 的 notifications_page，items 中包含这条记录。',
    },
  ],
  drives: [run, tmuxSessionRef, NotificationSocketPath, ListenNotificationSocket, NewServer, New],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [16, 17] },
  ],
} satisfies Scenario;
