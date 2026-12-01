import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/api/identity_test.go';
import t1 from '@repo/server/internal/api/identity_limits_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/whoami-and-identify-prove-the-host-without-revealing-the-token.md',
  title: {
    en: 'Without a token, GET /pair/whoami returns the public host identity and addresses, and POST /pair/identify returns an HMAC of a nonce bound to the dialled address, both rate limited per client IP',
    zh: '无需令牌，GET /pair/whoami 返回公开的主机身份与地址，POST /pair/identify 返回绑定拨号地址的 nonce HMAC，两者都按客户端 IP 限流',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- \`GET /pair/whoami\` and \`POST /pair/identify\` on the daemon's HTTP port (LAN, and the tailnet listener when it is up). Neither needs a token, and neither authenticates the WebSocket.
- identify body: JSON \`{"v": 1, "host_id": "<optional>", "nonce": "<32 hex>", "dest_ip": "<IPv4 the client dialled>"}\`.
- The address set used when the connection's local address cannot decide: an address provider when configured; otherwise the host's detected non-loopback IPv4 addresses plus the tailnet address learned after the node came up.

**State / Branches**
- Wrong method (whoami not GET, identify not POST): 405 \`{"code":"bad_request"}\`.
- More than 5 requests from one client IP within 1 s, counting both endpoints together: 429 \`{"code":"rate_limited"}\`.
- whoami: 200 \`{"v":1,"host_id","name","port","addresses"}\`, where \`port\` is the advertised listen port (9900 when none is configured) and \`addresses\` are the address set's IPv4 values without loopback or unspecified ones, each once, in set order.
- identify refusals, all 400: body over 1024 bytes, malformed JSON, an unknown field or anything after the object gives \`bad_request\`; \`v\` other than 1 gives \`bad_request\`; a \`host_id\` that is present and differs gives \`unknown_host\`; a nonce that is not exactly 32 lowercase hex characters gives \`bad_nonce\`; a \`dest_ip\` that is not IPv4, or is loopback or unspecified, gives \`bad_dest\`.
- Binding: if the connection's local address is a concrete IPv4, it must equal \`dest_ip\`, otherwise \`bad_dest\`. If the listener is a wildcard, the request Host must be a literal IPv4 equal to \`dest_ip\` with a port equal to the listener port (a missing port counts as equal); then that address binds. Failing both, the first address in the address set equal to \`dest_ip\` binds with the advertised port; none gives \`bad_dest\`.
- identify success: 200 \`{"v":1,"host_id","name","bound":"<ip>:<port>","mac":"<hex>"}\`.

**Boundary Rules**
- \`mac\` is the lowercase hex HMAC-SHA256 keyed with the pairing token over \`agentmirror-identify-v1\`, then the host identity, the nonce, the bound IP and the bound port, separated by the byte 0x1F; it is 64 hex characters.
- No answer of either endpoint contains the token.
- Rate counting is keyed by the client IP without its port.

**Expected Output / Refusal**
- whoami with host identity \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`, port 9900 and provider addresses \`192.0.2.7\`, \`100.64.0.8\`, \`192.0.2.7\`: 200, addresses \`["192.0.2.7","100.64.0.8"]\`, no token in the body.
- identify with token \`pairing-token\`, nonce \`00112233445566778899aabbccddeeff\`, \`dest_ip\` \`192.0.2.7\` and local address \`192.0.2.7:9900\`: bound \`192.0.2.7:9900\` and the HMAC described above.
- Wildcard local address \`0.0.0.0:9902\`, Host \`10.0.2.2:9902\`, \`dest_ip\` \`10.0.2.2\`: bound \`10.0.2.2:9902\`; Host \`10.0.2.3:9902\` instead: 400 \`bad_dest\`.
- Local address \`0.0.0.0:0\`, provider \`100.64.0.8\`, listen port 9911, \`dest_ip\` \`100.64.0.8\`: bound \`100.64.0.8:9911\`.
- Nonce \`bad\`: \`bad_nonce\`; local address \`192.0.2.8\` with \`dest_ip\` \`192.0.2.7\`: \`bad_dest\`.
- Five whoami requests from \`192.0.2.20\` then one identify from the same IP: the identify gets 429.
- A body of more than 1100 bytes: a 4xx answer.

**Primary witness**: TestWhoamiDoesNotExposeToken, TestIdentifyVectorAndBoundLocalAddr, TestIdentifyFallbackUsesConfiguredAddressSet, TestIdentifyWildcardListenerAcceptsRequestHostAlias, TestIdentifyWildcardListenerRejectsMismatchedRequestHostAlias, TestIdentifyRejectsWrongBoundAndMalformedNonce and TestIdentityRateLimitIsPerIPAndShared, GREEN in both ledger runs. TestIdentifyRejectsBodyOverOneKiB is green too, but its body also carries an unknown field, so it cannot tell the 1024-byte limit from the unknown-field refusal.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 守护进程 HTTP 端口（局域网，以及 tailnet 监听器启用后的 tailnet）上的 \`GET /pair/whoami\` 与 \`POST /pair/identify\`。两者都不需要令牌，也都不认证 WebSocket。
- 身份证明请求体：JSON \`{"v": 1, "host_id": "<可选>", "nonce": "<32 位十六进制>", "dest_ip": "<客户端拨号所用 IPv4>"}\`。
- 连接的本地地址无法判定时使用的地址集：配置了地址提供者时用它；否则为主机探测到的非回环 IPv4 地址加上节点拉起后得知的 tailnet 地址。

**状态与分支**
- 方法不对（whoami 不是 GET、identify 不是 POST）：405 \`{"code":"bad_request"}\`。
- 同一客户端 IP 在 1 秒内超过 5 次请求（两个端点合并计数）：429 \`{"code":"rate_limited"}\`。
- whoami：200 \`{"v":1,"host_id","name","port","addresses"}\`，其中 \`port\` 为对外通告的监听端口（未配置时为 9900），\`addresses\` 为地址集中去掉回环与未指定地址后的 IPv4 值，按集合顺序、每个只出现一次。
- 身份证明的拒绝均为 400：请求体超过 1024 字节、JSON 格式错误、含未知字段或对象之后还有内容时为 \`bad_request\`；\`v\` 不为 1 时为 \`bad_request\`；\`host_id\` 存在但不一致时为 \`unknown_host\`；nonce 不是恰好 32 个小写十六进制字符时为 \`bad_nonce\`；\`dest_ip\` 不是 IPv4、或为回环、或为未指定地址时为 \`bad_dest\`。
- 绑定：连接的本地地址是具体 IPv4 时，必须等于 \`dest_ip\`，否则为 \`bad_dest\`。监听通配地址时，请求 Host 必须是等于 \`dest_ip\` 的字面 IPv4，且端口等于监听端口（未写端口视为相等），此时绑定该地址。两者都不满足时，地址集中第一个等于 \`dest_ip\` 的地址以通告端口绑定；没有则为 \`bad_dest\`。
- 身份证明成功：200 \`{"v":1,"host_id","name","bound":"<ip>:<port>","mac":"<hex>"}\`。

**边界约束**
- \`mac\` 是以配对令牌为密钥、对 \`agentmirror-identify-v1\`、主机身份、nonce、绑定 IP、绑定端口（以字节 0x1F 分隔）计算的 HMAC-SHA256 的小写十六进制，共 64 个字符。
- 两个端点的任何答复都不含令牌。
- 限流按不含端口的客户端 IP 计数。

**预期输出与拒收条件**
- 主机身份 \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`、端口 9900、地址提供者返回 \`192.0.2.7\`、\`100.64.0.8\`、\`192.0.2.7\` 时的 whoami：200，addresses 为 \`["192.0.2.7","100.64.0.8"]\`，答复中没有令牌。
- 令牌 \`pairing-token\`、nonce \`00112233445566778899aabbccddeeff\`、\`dest_ip\` 为 \`192.0.2.7\`、本地地址 \`192.0.2.7:9900\` 的身份证明：bound 为 \`192.0.2.7:9900\`，mac 为上述 HMAC。
- 通配本地地址 \`0.0.0.0:9902\`、Host \`10.0.2.2:9902\`、\`dest_ip\` \`10.0.2.2\`：bound 为 \`10.0.2.2:9902\`；Host 改为 \`10.0.2.3:9902\`：400 \`bad_dest\`。
- 本地地址 \`0.0.0.0:0\`、地址提供者返回 \`100.64.0.8\`、监听端口 9911、\`dest_ip\` \`100.64.0.8\`：bound 为 \`100.64.0.8:9911\`。
- nonce 为 \`bad\`：\`bad_nonce\`；本地地址 \`192.0.2.8\` 而 \`dest_ip\` 为 \`192.0.2.7\`：\`bad_dest\`。
- 来自 \`192.0.2.20\` 的五次 whoami 之后，同一 IP 的一次身份证明得到 429。
- 超过 1100 字节的请求体：4xx 答复。

**主见证**：TestWhoamiDoesNotExposeToken、TestIdentifyVectorAndBoundLocalAddr、TestIdentifyFallbackUsesConfiguredAddressSet、TestIdentifyWildcardListenerAcceptsRequestHostAlias、TestIdentifyWildcardListenerRejectsMismatchedRequestHostAlias、TestIdentifyRejectsWrongBoundAndMalformedNonce 与 TestIdentityRateLimitIsPerIPAndShared，两次账本运行中均为绿。TestIdentifyRejectsBodyOverOneKiB 同样为绿，但它的请求体还带了未知字段，因此分辨不出是 1024 字节上限还是未知字段拒绝在起作用。`,
  },
  scripts: [t0, t1],
} satisfies L2;
