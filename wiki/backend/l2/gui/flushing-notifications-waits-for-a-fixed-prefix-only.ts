import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursoracp/flush_test.go';
import t1 from '@repo/server/acceptance/cursor_gui/cursoracp_flush_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'Flushing notifications waits only for the callbacks of the notifications accepted before the call, and a cancelled or closed wait never counts as flushed',
    zh: '刷新通知只等待调用之前已受理通知的回调，被取消或被关闭的等待绝不算作已刷新',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only. This contract covers the notification prefix barrier; calls, reverse requests and termination are the client contract.

**Trigger / Input**
- FlushNotifications(ctx) on a client, called from outside its callbacks.

**State / Branches**
- The call captures a target: the number of notifications the reader had accepted at that moment. It returns nil once the callbacks of all of them have returned, including one already running when the call began.
- Notifications accepted after the call do not extend its target; a later call captures a later target.
- A context already done at entry returns the context error. A context cancelled while waiting returns the context error, is not joined with the outcome-unknown error, and leaves the client open.
- The client fails or is closed before the target completes: the terminal error is returned (the closed error after Close).
- A target already complete returns nil, even after Close. An empty queue returns nil at once.

**Boundary Rules**
- The reader, reverse requests and calls keep running while a flush waits; no marker frame or RPC is sent and nothing is polled.
- A flush is not an agent acknowledgement and does not wait for background tools; callbacks must not call it.

**Expected Output / Refusal**
- A notification "old" arrives with the first call and its callback blocks; a flush starts; a second call brings "new"; a second flush starts. Releasing "old" completes the first flush with nil while "new" is still blocked, and the second flush is still waiting. A third flush with a context cancelled meanwhile returns context.Canceled without the outcome-unknown error, and the client has no error. Releasing "new" completes the second flush with nil. After Close, a flush returns nil because its prefix was already complete.
- A notification callback blocks, a flush waits, and Close is called: the flush returns the closed error. A later flush with an already-cancelled context returns context.Canceled.
- The acceptance cases add that a call made while the callback is blocked still completes and that a reverse request is still answered during the wait.

**Primary witness**: TestFlushFixedPrefixAndIndependentWaiter and TestFlushCloseDoesNotPretendDiscardedPrefixCompleted, plus the acceptance cases TestFlushNotificationsPrefixBarrierAndReaderProgress and TestFlushNotificationsCancellationAndClose, all GREEN in both ledger runs (channel-gated synctest bubbles, no sleeps).`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层。本契约管通知前缀屏障；调用、反向请求与终止由客户端契约负责。

**触发与输入**
- 在回调之外对客户端调用 FlushNotifications(ctx)。

**状态与分支**
- 调用时捕获一个目标：读循环此刻已受理的通知数。当这些通知的回调全部返回后（包括调用开始时已在运行的那个）返回 nil。
- 调用之后受理的通知不延长它的目标；后来的调用捕获后来的目标。
- 进入时上下文已结束，返回上下文错误。等待期间上下文被取消，返回上下文错误，不附加结果未知错误，客户端保持打开。
- 目标完成之前客户端失败或被关闭：返回终止错误（Close 之后为已关闭错误）。
- 目标已经完成时返回 nil，即使在 Close 之后。队列为空时立即返回 nil。

**边界约束**
- 等待期间读循环、反向请求与调用照常运行；不发送标记帧或 RPC，不轮询。
- 刷新不是代理的确认，也不等待后台工具；回调不得调用它。

**预期输出与拒收条件**
- 通知 "old" 随第一次调用到达且其回调阻塞；开始一次刷新；第二次调用带来 "new"；开始第二次刷新。放行 "old" 后第一次刷新以 nil 完成，此时 "new" 仍阻塞，第二次刷新仍在等待。第三次刷新期间上下文被取消，返回 context.Canceled 且不带结果未知错误，客户端没有错误。放行 "new" 后第二次刷新以 nil 完成。Close 之后的刷新返回 nil，因为其前缀早已完成。
- 通知回调阻塞、刷新在等待时调用 Close：刷新返回已关闭错误。之后以已取消的上下文刷新返回 context.Canceled。
- 验收用例进一步表明：回调阻塞期间发起的调用仍能完成，等待期间反向请求仍会得到答复。

**主见证**：TestFlushFixedPrefixAndIndependentWaiter 与 TestFlushCloseDoesNotPretendDiscardedPrefixCompleted，以及验收用例 TestFlushNotificationsPrefixBarrierAndReaderProgress 与 TestFlushNotificationsCancellationAndClose，两次账本运行中均为绿（以通道控制的 synctest 气泡，不用 sleep）。`,
  },
  scripts: [t0, t1],
} satisfies L2;
