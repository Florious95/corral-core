import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursoracp/client_test.go';
import t1 from '@repo/server/internal/cursoracp/flush_test.go';
import t2 from '@repo/server/acceptance/cursor_gui/cursoracp_client_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-acp-client-correlates-calls-and-never-claims-an-outcome-it-did-not-see.md',
  title: {
    en: 'The ACP client correlates each call with exactly one response, serves reverse requests without blocking its reader, and reports an unknown outcome instead of guessing',
    zh: 'ACP 客户端让每次调用恰好对应一个响应，处理反向请求时不阻塞读循环，结果不明时报告未知而不是猜测',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only (see the framing contract). This contract covers calls, reverse requests, notifications and termination; the notification prefix barrier is its own contract.

**Trigger / Input**
- NewClient(transport, options) with optional frame limit, reverse-request handler and notification handler; Call(ctx, method, params); Notify(ctx, method, params); Close. A nil transport is refused. Creating a client starts its reader, writer and notification loops; it never starts or authenticates an agent.

**State / Branches**
- Calls get string ids "corral-0", "corral-1", …; a response resolves only the pending call with the same id (string and integer ids never collide). A response with an unknown id is counted and released. A late response to a call that already gave up cannot resolve a later call.
- An error response makes Call return the RPC error with its code and message available.
- Cancellation before the request's write started: Call returns only the context error and the request is never sent. After the write started: the context error joined with the outcome-unknown error. Nothing is retried and no session/cancel is sent.
- Reverse requests (method plus id) are dispatched concurrently while calls wait. No handler: error -32601 "Method not found". A handler returning both a result and an error: -32603 "Invalid reverse handler result". Neither: result null. The reply carries the request's original id. A second request with an id still in flight fails the client with the invalid-message error.
- Notifications are delivered one at a time in arrival order; while a notification callback blocks, the reader keeps reading responses and reverse requests. Without a notification handler they are dropped.
- Termination: Close fails the client with "cursor ACP: client closed"; an I/O or protocol error fails it with that error. Pending calls fail with the cause, joined with the outcome-unknown error when their write had started; Done closes; handler contexts are cancelled; later Call and Notify fail. Close closes only this transport and does not wait for callbacks.

**Boundary Rules**
- Limits, each failing the whole client with the backpressure error when exceeded: 64 pending calls, 64 queued writes, 16 reverse requests in flight, 64 queued notifications, 64 MiB of retained frame bytes.
- Notify returning nil is an I/O receipt, not proof that the agent acted.
- An RPC error's string carries only the code (framing contract).

**Expected Output / Refusal**
- A reverse request \`session/request_permission\`, a stray response with id 999 and then the real response arrive while "initialize" waits: the handler sees the reverse request, the reverse reply carries its id, Call returns result null, and exactly one unknown response is counted.
- Twenty concurrent calls against an echoing peer all succeed.
- A call whose 30 ms deadline passes after its write returns both the deadline error and the outcome-unknown error; after the peer closes, Done closes, Err is set, and Notify of session/cancel fails.
- With the writer blocked by an earlier notification, a call whose 20 ms deadline passes before its write returns the deadline error without the outcome-unknown error; Close releases the blocked writer and Err is the closed error.
- A reverse request \`{"jsonrpc":"2.0","id":"permission-1","method":…}\` with no handler is answered with code -32601 and id "permission-1"; a handler returning \`{}\` together with an error is answered with code -32603.
- Close while a handler waits on its context: Done closes and the handler's context is cancelled.

**Primary witness**: the six client cases, TestReverseCallbackConflictReturnsInternalError, and the six acceptance cases TestDuplexClientCallInitializeAndNativeRPCError, TestDuplexClientProcessesReverseRequestAndNotificationWhileCallWaits, TestDuplexClientDoesNotDefaultApproveWithoutHandler, TestDuplexClientCancellationBeforeAndAfterWrite, TestDuplexClientLateResponseCannotResolveNextCall and TestDuplexClientCloseUnblocksPendingCall, all GREEN in both ledger runs. No case reaches any of the five limits.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层（见分帧契约）。本契约管调用、反向请求、通知与终止；通知前缀屏障另有契约。

**触发与输入**
- NewClient(transport, options)，选项中可带帧上限、反向请求处理器与通知处理器；Call(ctx, method, params)；Notify(ctx, method, params)；Close。传输为空时拒绝。创建客户端会启动读、写与通知循环；它从不启动或认证代理。

**状态与分支**
- 调用使用字符串 id "corral-0"、"corral-1"……；响应只能解决 id 相同的待决调用（字符串 id 与整数 id 永不混淆）。id 未知的响应被计数并释放。已经放弃的调用收到的迟到响应不能解决后来的调用。
- 错误响应使 Call 返回 RPC 错误，其 code 与 message 可供读取。
- 请求开始写出之前取消：Call 只返回上下文错误，请求从未发出。开始写出之后取消：返回上下文错误并附加结果未知错误。不重试，也不发送 session/cancel。
- 反向请求（带 method 与 id）在调用等待期间并发分派。没有处理器：错误 -32601 "Method not found"。处理器同时返回结果与错误：-32603 "Invalid reverse handler result"。两者都没有：result 为 null。回复带请求原来的 id。仍在处理中的 id 再次出现时，客户端以非法消息错误失败。
- 通知按到达顺序逐条投递；通知回调阻塞期间，读循环继续读取响应与反向请求。没有通知处理器时丢弃通知。
- 终止：Close 使客户端以 "cursor ACP: client closed" 失败；I/O 或协议错误使其以该错误失败。待决调用以该原因失败，写出已开始的再附加结果未知错误；Done 关闭；处理器的上下文被取消；之后的 Call 与 Notify 失败。Close 只关闭本客户端的传输，不等待回调。

**边界约束**
- 以下上限一旦超出，整个客户端以回压错误失败：64 个待决调用、64 个排队写入、16 个处理中的反向请求、64 个排队通知、64 MiB 的保留帧字节。
- Notify 返回 nil 只是 I/O 回执，不证明代理已经执行。
- RPC 错误的字符串只含错误码（见分帧契约）。

**预期输出与拒收条件**
- "initialize" 等待期间依次到达反向请求 \`session/request_permission\`、一个 id 为 999 的游离响应和真正的响应：处理器看到反向请求，反向回复带其 id，Call 返回 result 为 null，恰好计数一个未知响应。
- 二十个并发调用对着回显对端全部成功。
- 写出后 30 毫秒期限到达的调用同时返回期限错误与结果未知错误；对端关闭后 Done 关闭、Err 已设置，发送 session/cancel 的 Notify 失败。
- 写入端被先前的通知阻塞时，写出前 20 毫秒期限到达的调用返回期限错误而不带结果未知错误；Close 释放被阻塞的写入端，Err 为已关闭错误。
- 没有处理器时，反向请求 \`{"jsonrpc":"2.0","id":"permission-1","method":…}\` 得到 code -32601、id 为 "permission-1" 的答复；处理器同时返回 \`{}\` 与错误时得到 code -32603 的答复。
- 处理器等待其上下文时调用 Close：Done 关闭，处理器的上下文被取消。

**主见证**：六个客户端用例、TestReverseCallbackConflictReturnsInternalError，以及六个验收用例 TestDuplexClientCallInitializeAndNativeRPCError、TestDuplexClientProcessesReverseRequestAndNotificationWhileCallWaits、TestDuplexClientDoesNotDefaultApproveWithoutHandler、TestDuplexClientCancellationBeforeAndAfterWrite、TestDuplexClientLateResponseCannotResolveNextCall 与 TestDuplexClientCloseUnblocksPendingCall，两次账本运行中均为绿。没有用例触及五个上限中的任何一个。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
