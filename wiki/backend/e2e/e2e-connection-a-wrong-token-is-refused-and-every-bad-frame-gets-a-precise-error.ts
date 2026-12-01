import paired from '@native/backend/l1/connection/only-a-paired-client-is-served';
import play0 from '@repo/e2e/harness/layer1_test.go';
import { NewServer } from '@repo/server/internal/api/server.go';
import { MarshalFrame, UnmarshalFrame } from '@repo/server/internal/protocol/json.go';
import { EncodeBinary } from '@repo/server/internal/protocol/binary.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A client with a wrong token is refused and closed; with the right token every bad frame is answered with a precise error and mirror frames arrive in the binary layout',
    zh: '令牌错误的客户端被拒绝并断开；令牌正确时，每个坏帧都得到精确的错误答复，镜像帧按二进制布局到达',
  },
  text: {
    en: `Validates ${paired}.

**Executor**: white-box journeys in the api package. Each one starts the real API handler on a local HTTP test server and talks to it with a real WebSocket client, the same library the daemon uses. No phone, no daemon binary and no LAN or tailnet listener are involved.

**Drivers that run**: TestAuthBadToken, TestUnauthorizedBeforeAuth, TestAuthGoodToken and TestUnknownFrameType (api_test.go), TestWireRoundTripInvalidFieldDistinctFromBadFrame (api wire_roundtrip_test.go), and the snapshot read of TestCloseDrainsSubscriptions (real tmux pane). All are GREEN in both ledger runs. The scenario script is the black-box harness, subtest auth_reject_bad_token of TestLayer1. It is RED: the harness module does not compile at f41ed2682, so it proves nothing here.

**Code this scenario drives that no import can name**: the connection read loop, frame routing, the auth handler and the codec-error classifier are methods of the per-connection type, so they are named here instead of imported.

**What a pass requires**: a wrong token gets \`auth_ack\` with \`ok:false\` and then the server closes the connection; a frame before auth gets \`error\` code \`unauthorized\`; after auth, an unknown \`type\` gets \`unsupported_type\`, truncated JSON gets \`bad_frame\`, and a decodable frame with an empty required field gets \`invalid_field\` whose reason names the field; the first message after a subscribe is binary and passes the strict binary decoder (magic \`RA\`, version 1, a known kind, a non-empty ref). That the frame is a snapshot of the subscribed ref is asserted by the terminal contracts, not by these drivers.

**What this track cannot prove**: behaviour over the real daemon binary and its listeners, a real phone's reconnect, the \`unsupported_version\` close, and the refusal of a binary message sent by a client. No test in the repository sends the last two; they were checked only by a probe on a scratch copy.`,
    zh: `验证 ${paired}。

**执行者**：api 包内的白盒旅程。每个旅程都在本地 HTTP 测试服务器上启动真实的 API 处理器，并用真实的 WebSocket 客户端（与守护进程同一个库）与它通信。不涉及手机、守护进程二进制，也不涉及局域网或 tailnet 监听器。

**实际运行的驱动**：TestAuthBadToken、TestUnauthorizedBeforeAuth、TestAuthGoodToken 与 TestUnknownFrameType（api_test.go），TestWireRoundTripInvalidFieldDistinctFromBadFrame（api 包 wire_roundtrip_test.go），以及 TestCloseDrainsSubscriptions 中读取快照的那一步（真实 tmux 面板）。它们在两次账本运行中均为绿。场景脚本是黑盒夹具 TestLayer1 的子用例 auth_reject_bad_token；它是红的：夹具模块在 f41ed2682 上无法编译，因此在这里不证明任何东西。

**本场景驱动、但无法用导入表达的代码**：连接读循环、帧路由、认证处理和编解码错误分类都是每连接类型上的方法，因此在这里写出名字，而不是导入。

**通过条件**：令牌错误时收到 \`ok:false\` 的 \`auth_ack\`，随后服务器关闭连接；认证之前发出的帧收到 code 为 \`unauthorized\` 的 \`error\`；认证之后，未知 \`type\` 收到 \`unsupported_type\`，截断的 JSON 收到 \`bad_frame\`，必填字段为空但能解码的帧收到 \`invalid_field\`，且 reason 写出字段名；订阅之后的第一条消息是二进制消息，并能通过严格的二进制解码（魔数 \`RA\`、版本 1、已知种类、非空引用）。该帧是否为所订阅面板的快照，由终端契约断言，不由这些驱动断言。

**本轨道无法证明的内容**：经由真实守护进程二进制及其监听器的行为、真实手机的重连、\`unsupported_version\` 的断开，以及客户端发来二进制消息时的拒绝。仓库中没有测试发送后两种消息，它们只在副本上用探针核对过。`,
  },
  steps: [
    {
      en: 'Start the API server with the token test-token and connect a WebSocket client to /ws.',
      zh: '以令牌 test-token 启动 API 服务器，并用 WebSocket 客户端连接 /ws。',
    },
    {
      en: 'Before authenticating, send a list frame with req_id 1; expect an error frame with code unauthorized.',
      zh: '认证之前发送 req_id 为 1 的 list 帧；预期收到 code 为 unauthorized 的 error 帧。',
    },
    {
      en: 'On a second connection, send auth with the token wrong-token; expect auth_ack with ok false and a non-empty reason, then the next read fails because the server closed the connection.',
      zh: '在第二条连接上用令牌 wrong-token 发送 auth；预期收到 ok 为 false、reason 非空的 auth_ack，随后的读取失败，因为服务器已关闭连接。',
    },
    {
      en: 'On a third connection, send auth with test-token; expect auth_ack with ok true.',
      zh: '在第三条连接上用 test-token 发送 auth；预期收到 ok 为 true 的 auth_ack。',
    },
    {
      en: 'Send the text message {"v":1,"type":"bogus","payload":{}}; expect error code unsupported_type.',
      zh: '发送文本消息 {"v":1,"type":"bogus","payload":{}}；预期收到 code 为 unsupported_type 的错误。',
    },
    {
      en: 'Send overlay_subscribe with an empty socket; expect error code invalid_field whose reason contains socket. Then send the truncated text {"v":1,"type"; expect error code bad_frame.',
      zh: '发送 socket 为空的 overlay_subscribe；预期收到 code 为 invalid_field 的错误，reason 中包含 socket。再发送截断文本 {"v":1,"type"；预期收到 code 为 bad_frame 的错误。',
    },
    {
      en: 'With a server whose catalog holds a real tmux pane, authenticate, subscribe to that pane with 24 rows and 80 columns, and read the next message; it is binary and decodes with magic RA, version 1, a known kind and a non-empty ref.',
      zh: '在目录中含有一个真实 tmux 面板的服务器上完成认证，以 24 行 80 列订阅该面板，并读取下一条消息；它是二进制消息，解码结果为魔数 RA、版本 1、已知种类、非空引用。',
    },
  ],
  script: play0,
  drives: [NewServer, MarshalFrame, UnmarshalFrame, EncodeBinary],
} satisfies Scenario;
