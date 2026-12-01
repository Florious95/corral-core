import structured from '@native/backend/l1/gui/a-managed-pi-agent-can-be-followed-as-a-structured-conversation';
import { RunSession, sessionBusy, replayRecords } from '@repo/server/internal/guirpc/supervisor.go';
import { openWorkerControl, validPiSessionID } from '@repo/server/internal/api/conversation_upgrade.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: "A phone hands a managed Pi pane to Pi's own terminal UI and back without losing the session",
    zh: '手机把托管的 Pi 面板交给 Pi 自己的终端界面再切回，会话不丢',
  },
  text: {
    en: `Tentative: the switch runs as a GREEN white-box journey at the worker socket, but no driver sends switch_mode through the daemon and no case runs the legacy in-place upgrade. Validates ${structured}.

**Executor**: TestSwitchHandsThePaneToPiTUIAndBackOnTheSameSession, a white-box journey: the real worker loop with the test binary standing in for Pi's RPC mode (TestFakePi) and for Pi's TUI (TestFakeTUI), and a Unix socket client in the place of the daemon. GREEN in both ledger runs. The daemon-side check of switch_mode is witnessed only as a unit (TestConversationModelCommandsAreValidatedAndMinimal).

**What a pass requires**: the switch answers only after the new child runs; while the TUI owns the pane, structured commands fail visibly; switching back resumes the same Pi session and replays its messages after a session reset; a busy agent is never interrupted without force.

**Code this scenario drives that no import can name**: the supervisor's switch, TUI and RPC loops, the worker's command routing, the connection's legacy-switch handler and the server's in-place upgrade.

**What this track cannot prove**: the real Pi TUI's terminal restoration, the busy and force branches (no case drives a busy switch), the legacy upgrade (no case), and the phone's rendering of the mode change.`,
    zh: `待定：切换在工作进程 socket 层面作为白盒旅程运行且为绿，但没有驱动经由守护进程发送 switch_mode，也没有用例运行旧版工作进程的原地升级。验证 ${structured}。

**执行者**：TestSwitchHandsThePaneToPiTUIAndBackOnTheSameSession，一个白盒旅程：真实的工作进程循环，由测试二进制分别充当 Pi 的 RPC 模式（TestFakePi）与 Pi 的终端界面（TestFakeTUI），一个 Unix socket 客户端代替守护进程。两次账本运行均为绿。守护进程对 switch_mode 的检查只有单元见证（TestConversationModelCommandsAreValidatedAndMinimal）。

**通过条件**：切换只在新的子进程运行后才答复；终端界面占用面板期间，结构化命令明确失败；切回时续接同一个 Pi 会话，并在会话重置后重放其消息；代理忙时，没有 force 绝不打断。

**本场景驱动、但无法通过导入命名的代码**：监督者的切换、终端界面与 RPC 循环，工作进程的命令路由，连接上的旧版切换处理，以及服务端的原地升级。

**本轨道无法证明的内容**：真实 Pi 终端界面的终端恢复、忙碌与 force 分支（没有用例驱动忙碌时的切换）、旧版升级（没有用例），以及手机如何呈现模式变化。`,
  },
  steps: [
    {
      en: 'With a subscribed managed Pi pane whose conversation_ready carried mode "rpc", send conversation_command switch_mode with mode "tui"; expect a response with success true and data.mode "tui", Pi\'s own TUI on the same session in the pane, and mode "tui" in the ready of any new subscriber.',
      zh: '在已订阅、conversation_ready 中 mode 为 "rpc" 的托管 Pi 面板上，发送 mode 为 "tui" 的 switch_mode 命令；预期收到 success 为 true、data.mode 为 "tui" 的 response，面板中出现同一会话上的 Pi 终端界面，任何新订阅者的 ready 中 mode 为 "tui"。',
    },
    {
      en: 'While the TUI runs, send a prompt; expect a response with success false and the error "Pi 正在终端中运行，切回原生对话后再发送".',
      zh: '终端界面运行期间发送一条提示；预期收到 success 为 false、错误为 "Pi 正在终端中运行，切回原生对话后再发送" 的 response。',
    },
    {
      en: 'Send switch_mode with mode "rpc"; expect session_reset, the session\'s messages as message_start and message_end pairs, a worker_mode event with mode "rpc", and a response with success true and data.mode "rpc"; the pane prints the resumed-session line.',
      zh: '发送 mode 为 "rpc" 的 switch_mode；预期依次收到 session_reset、以 message_start 与 message_end 成对出现的会话消息、mode 为 "rpc" 的 worker_mode 事件，以及 success 为 true、data.mode 为 "rpc" 的 response；面板打印续接会话的提示行。',
    },
    {
      en: 'While a turn runs, send switch_mode with mode "tui" and no force; expect success false, data.busy true and the error "当前任务正在运行". Repeat with force true; expect the queue cleared, the turn aborted and the switch done.',
      zh: '回合运行期间发送 mode 为 "tui"、不带 force 的 switch_mode；预期 success 为 false、data.busy 为 true，错误为 "当前任务正在运行"。带 force 为 true 重试；预期队列被清空、回合被中止，切换完成。',
    },
    {
      en: 'Against a legacy worker whose ready carries no mode, send switch_mode with mode "tui" and no force; expect data.upgrade_required true. Repeat with force true; expect the worker replaced in the same pane with the same ref, the same Pi session id, and then the switch.',
      zh: '对 ready 中不带 mode 的旧版工作进程发送 mode 为 "tui"、不带 force 的 switch_mode；预期 data.upgrade_required 为 true。带 force 为 true 重试；预期工作进程在同一面板内被置换，ref 与 Pi 会话 id 都不变，然后完成切换。',
    },
  ],
  drives: [RunSession, sessionBusy, replayRecords, openWorkerControl, validPiSessionID],
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
  ],
} satisfies Scenario;
