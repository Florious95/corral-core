import parent from '@native/backend/l1/gui/cursor-agent-turns-can-be-projected-into-structured-cards';
import scenario from '@native/backend/e2e/e2e-gui-the-host-binds-a-cursor-acp-session-in-a-private-tmux-pane';
import t0 from '@repo/server/internal/cursorprovider/adapter_test.go';
import t1 from '@repo/server/internal/cursorprovider/session_identity_test.go';
import t2 from '@repo/server/acceptance/cursor_gui/cursor_session_identity_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/a-cursor-session-is-ready-only-after-login-and-a-proven-native-identity.md',
  title: {
    en: 'A Cursor provider instance becomes Ready only after initialize, the host login and a new or loaded session whose native identity is proven; a failed load never falls back to a new session',
    zh: 'Cursor 提供者实例只在 initialize、主机登录与身份得到证明的新建或加载会话之后才就绪；加载失败绝不退回新建',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

Host seam only: no daemon route reaches the provider at f41ed2682.

**Trigger / Input**
- Start(ctx, transport, options) with options SessionID (a UUID), Workspace (absolute), exactly one of NewSession or NativeSessionID (1..1024 bytes of valid UTF-8), a Store, a Disclosure policy and an optional questionnaire-responder probe. Anything else fails with "cursor provider: invalid native binding options".
- The store's recorded binding of session and workspace.

**State / Branches**
- The store is bound to a different session or workspace: the forbidden error ("cursor provider: forbidden"). An unbound store records this binding first.
- Handshake within 15 s: initialize with protocolVersion 1, clientInfo name "corral" version "1.1.0", file reads and writes false, terminal false. The reply must say protocolVersion 1 and list an auth method "cursor_login"; authenticate is sent with \`{"methodId":"cursor_login"}\`. A load also requires \`agentCapabilities.loadSession\` true.
- session/new is sent with cwd (the cleaned workspace) and mcpServers []; session/load adds sessionId.
- Identity: a load reply that is an object without sessionId keeps the requested id; a present sessionId must be a valid string equal to the requested id. A new reply must contain a valid sessionId. Null, empty, wrong-type, different, non-object or error replies fail. A failed load never sends session/new.
- Notifications that arrive before the identity is bound are queued (at most 64, at most 64 MiB weighted at twice their bytes, else the backpressure error) and projected after the notification barrier; a session/update without a sessionId fails the start; one for another session id is only counted as quarantined.
- Startup failure at any stage: the adapter is returned together with the error "cursor provider: <stage>", its state Terminated with reason startup_failed, and the client closed.
- Success: state Ready with reason handshake_ok; the manifest says provider "cursor", adapter_version "1.1.0", native_protocol "acp", executable_version from agentInfo.version (first 128 characters), capabilities prompt and abort, plus resume after a load.

**Boundary Rules**
- State words before Ready: Spawn (reason created, or attached for a load), then Handshake. No login is attempted beyond the host's existing cursor_login.
- Text chunks replayed during load are projected as text events \`{kind:"text", role, turn_id, text}\` with text limited to 4096 characters and the full text archived; a foreign session's text never appears.
- Identity strings are compared exactly: no trimming or case folding.

**Expected Output / Refusal**
- A fixture peer that accepts everything: Start returns Ready and native_protocol "acp".
- authenticate answered with error -32000 "Authentication required": Start fails and the state is Terminated. A load whose reply echoes "wrong-native-session": Start fails, Terminated. A matching load: Ready.
- Load replies \`{}\`, \`{"modes":{"currentModeId":"agent"}}\` and \`{"sessionId":"authorized-native"}\` resolve to "authorized-native"; null, [], false, "text", a null, empty, numeric or object sessionId, and "other-native" are refused. New replies \`{}\`, null, a null or an empty sessionId are refused.
- A load whose replay carries one update for the target and one for "external-unbound-session" before the reply: Ready, native session "native-session", exactly one quarantined notification, the text event "authorized replay" present and "must not disclose" absent.
- Through the acceptance cases: omitted, config-only and matching echoes reach Ready with session/load only; a different, null, empty or numeric echo, a missing result, an RPC error and a wrong reply id all fail without session/new; a new reply needs a non-empty sessionId and sends session/new only.

**Primary witness**: TestAdapterHostLoginAndLoadIdentityFailClosed, TestCL01LoadOmissionAndStrictExplicitEcho, TestCL01ProvisionalLoadUpdatesAreBoundOrQuarantined and the four acceptance CL-01 cases, all GREEN in both ledger runs. No case drives the protocol-version, missing-login-method, missing-load-capability or store-binding refusals.`,
    zh: `细化 ${parent}，回答 ${scenario}。

仅为主机接口层：在 f41ed2682 上没有任何守护进程路由能到达该提供者。

**触发与输入**
- Start(ctx, transport, options)，选项中 SessionID 为 UUID、Workspace 为绝对路径、NewSession 与 NativeSessionID（1..1024 字节的合法 UTF-8）恰有其一，并带 Store、Disclosure 策略和可选的问卷应答者探测。其他任何情况以 "cursor provider: invalid native binding options" 失败。
- 归档中已记录的会话与工作区绑定。

**状态与分支**
- 归档绑定的是另一个会话或工作区：禁止错误（"cursor provider: forbidden"）。未绑定的归档先记录本次绑定。
- 15 秒内完成握手：发送 initialize，protocolVersion 为 1，clientInfo 的 name 为 "corral"、version 为 "1.1.0"，文件读写为 false，终端为 false。回复必须给出 protocolVersion 1 并列出认证方法 "cursor_login"；随后以 \`{"methodId":"cursor_login"}\` 发送 authenticate。加载还要求 \`agentCapabilities.loadSession\` 为 true。
- session/new 带 cwd（规范化后的工作区）与 mcpServers []；session/load 另加 sessionId。
- 身份：加载回复是不含 sessionId 的对象时沿用请求的 id；出现 sessionId 时必须是与请求 id 相等的合法字符串。新建回复必须包含合法的 sessionId。null、空串、类型错误、不同的值、非对象或错误回复都失败。加载失败绝不发送 session/new。
- 身份绑定之前到达的通知先排队（最多 64 条，按字节数两倍计重最多 64 MiB，否则为回压错误），在通知屏障之后再投影；不带 sessionId 的 session/update 使启动失败；属于其他会话 id 的只计入隔离数。
- 任一阶段启动失败：返回适配器与错误 "cursor provider: <阶段>"，状态为 Terminated、原因为 startup_failed，客户端被关闭。
- 成功：状态为 Ready、原因为 handshake_ok；清单中 provider 为 "cursor"、adapter_version 为 "1.1.0"、native_protocol 为 "acp"、executable_version 取 agentInfo.version（前 128 个字符），capabilities 为 prompt 与 abort，加载时另加 resume。

**边界约束**
- 就绪之前的状态词：Spawn（原因为 created，加载时为 attached），然后是 Handshake。除主机已有的 cursor_login 外不做任何登录尝试。
- 加载期间回放的文本块被投影为文本事件 \`{kind:"text", role, turn_id, text}\`，text 限 4096 个字符，全文归档；其他会话的文本绝不出现。
- 身份字符串精确比较：不去空白，不折叠大小写。

**预期输出与拒收条件**
- 全部接受的夹具对端：Start 返回就绪，native_protocol 为 "acp"。
- authenticate 以错误 -32000 "Authentication required" 答复：Start 失败，状态为 Terminated。加载回复回显 "wrong-native-session"：Start 失败，Terminated。匹配的加载：就绪。
- 加载回复 \`{}\`、\`{"modes":{"currentModeId":"agent"}}\` 与 \`{"sessionId":"authorized-native"}\` 都解析为 "authorized-native"；null、[]、false、"text"，sessionId 为 null、空串、数字或对象，以及 "other-native" 都被拒绝。新建回复 \`{}\`、null、sessionId 为 null 或空串都被拒绝。
- 加载回复之前，回放中先后出现一条目标会话的更新和一条 "external-unbound-session" 的更新：就绪，原生会话为 "native-session"，恰有一条被隔离的通知，文本事件 "authorized replay" 存在，"must not disclose" 不存在。
- 验收用例表明：省略回显、只含配置与匹配回显都只发送 session/load 并就绪；不同、null、空串或数字回显，缺少 result、RPC 错误与错误的回复 id 都失败且不发送 session/new；新建回复需要非空 sessionId，且只发送 session/new。

**主见证**：TestAdapterHostLoginAndLoadIdentityFailClosed、TestCL01LoadOmissionAndStrictExplicitEcho、TestCL01ProvisionalLoadUpdatesAreBoundOrQuarantined 与四个 CL-01 验收用例，两次账本运行中均为绿。没有用例驱动协议版本、缺少登录方法、缺少加载能力或归档绑定这几种拒绝。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
