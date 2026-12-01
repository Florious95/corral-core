import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/pairing/dnssd_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-host-announces-only-its-public-identity-over-dns-sd.md',
  title: {
    en: 'The daemon announces an _agentmirror._tcp service named after its host identity, with its port and LAN addresses only, answers matching queries with live records, and says goodbye on shutdown',
    zh: '守护进程以主机身份为名通告 _agentmirror._tcp 服务，只带端口与局域网地址，以有效记录回答匹配的查询，并在关闭时发出告别',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A daemon start, after the notification socket opens: the host identity, the bound LAN port and the host's \`lan\` addresses.
- Afterwards, every UDP packet received on the multicast group \`224.0.0.251\` port \`5353\` on each interface that carries one of those addresses (the platform default interface when none matches).
- Daemon shutdown.

**State / Branches**
- Host identity not valid (see the host-identity contract) or port outside 1 to 65535: registration is refused before any socket is opened.
- Joining the multicast group or setting its options fails: registration returns an error; the daemon logs a warning with code \`dns_sd_unavailable\` and keeps running.
- Registered: one announcement is sent at once with live records.
- A received packet whose DNS question names \`_agentmirror._tcp.local\` or \`_services._dns-sd._udp.local\` (labels or compression pointers), or which contains either name as plain text, triggers one live answer.
- Shutdown: one goodbye packet with TTL 0, then the sockets close; a send failure never delays shutdown.

**Boundary Rules**
- Every packet is a response with flags \`0x8400\` and no questions, authority or additional records.
- Answers: a PTR \`_agentmirror._tcp.local\` pointing to \`<host_id>._agentmirror._tcp.local\`; an SRV for that name with priority 0, weight 0, the port and target \`<host_id>.local\`; a TXT for that name with the single string \`id=<host_id>\`; and one A record \`<host_id>.local\` per non-loopback IPv4 address. The answer count is 3 plus the number of A records.
- Live records carry TTL \`120\`; goodbye records carry TTL \`0\`.
- No packet ever contains the token or the tailnet key; the advertisement inputs do not include them.

**Expected Output / Refusal**
- Identity \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`, port \`9900\`, address \`192.0.2.7\`: TXT is exactly \`id=AAAAAAAAAAAAAAAAAAAAAAAAAA\`, the packet contains the identity, contains neither \`token\` nor \`tskey\`, and has answer count 4.
- Registration with port \`19928\` on a substitute socket: the announcement carries PTR, SRV (port 19928, target \`<host_id>.local\`), TXT and A with TTL 120; a query packet \`_agentmirror._tcp.local\` produces a second packet with TTL 120; closing produces a last packet with TTL 0.
- Wire questions for \`_agentmirror._tcp.local\` and \`_services._dns-sd._udp.local\` are recognised.
- Identity \`bad\`, port \`0\` or port \`65536\`: refused, nothing returned.

**Primary witness**: TestDNSAdvertisementContainsOnlyPublicIdentity, TestProductionAnnounceAndQueryUseLiveTTL, TestDNSQueryMatchesWireLabels and TestDNSRegistrationValidatesIdentityAndPort, GREEN in both ledger runs. A fifth case in the same file, TestDNSAdvertisementPortDoesNotUseNetworkProbe, is also green but asserts only its own literals and witnesses nothing.

**Evidence outside the native graph**: the multicast join on real interfaces and discovery by a real phone are exercised by no test.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次守护进程启动，在通知套接字打开之后：主机身份、绑定后的局域网端口以及主机的 \`lan\` 地址。
- 此后，在承载上述某个地址的每个接口上（都不匹配时用平台默认接口）从组播组 \`224.0.0.251\` 端口 \`5353\` 收到的每个 UDP 包。
- 守护进程关闭。

**状态与分支**
- 主机身份无效（见主机身份契约）或端口不在 1 到 65535 之间：在打开任何套接字之前拒绝注册。
- 加入组播组或设置其选项失败：注册返回错误；守护进程记录代码为 \`dns_sd_unavailable\` 的告警并继续运行。
- 注册成功：立即以有效记录发出一次通告。
- 收到的包的 DNS 问题指向 \`_agentmirror._tcp.local\` 或 \`_services._dns-sd._udp.local\`（标签或压缩指针形式），或包中以明文含有其中任一名称：回答一次有效记录。
- 关闭：先发一个 TTL 为 0 的告别包，再关闭套接字；发送失败从不拖延关闭。

**边界约束**
- 每个包都是标志为 \`0x8400\` 的响应，没有问题、授权或附加记录。
- 回答记录：PTR \`_agentmirror._tcp.local\` 指向 \`<host_id>._agentmirror._tcp.local\`；该名称的 SRV，优先级 0、权重 0、端口、目标 \`<host_id>.local\`；该名称的 TXT，只有一个字符串 \`id=<host_id>\`；每个非回环 IPv4 地址一条 A 记录 \`<host_id>.local\`。回答数为 3 加 A 记录数。
- 有效记录的 TTL 为 \`120\`，告别记录的 TTL 为 \`0\`。
- 任何包都不含令牌或 tailnet 密钥；通告的输入里根本没有它们。

**预期输出与拒收条件**
- 身份 \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`、端口 \`9900\`、地址 \`192.0.2.7\`：TXT 恰为 \`id=AAAAAAAAAAAAAAAAAAAAAAAAAA\`，包中含该身份，既不含 \`token\` 也不含 \`tskey\`，回答数为 4。
- 在替代套接字上以端口 \`19928\` 注册：通告带 PTR、SRV（端口 19928、目标 \`<host_id>.local\`）、TXT 与 A，TTL 均为 120；查询包 \`_agentmirror._tcp.local\` 引出第二个 TTL 为 120 的包；关闭引出最后一个 TTL 为 0 的包。
- 针对 \`_agentmirror._tcp.local\` 与 \`_services._dns-sd._udp.local\` 的线格式问题都能识别。
- 身份 \`bad\`、端口 \`0\` 或端口 \`65536\`：拒绝，不返回任何对象。

**主见证**：TestDNSAdvertisementContainsOnlyPublicIdentity、TestProductionAnnounceAndQueryUseLiveTTL、TestDNSQueryMatchesWireLabels 与 TestDNSRegistrationValidatesIdentityAndPort，两次账本运行中均为绿。同一文件的第五个用例 TestDNSAdvertisementPortDoesNotUseNetworkProbe 也是绿的，但只断言它自己写下的字面值，见证不了任何东西。

**原生图谱之外的证据**：真实接口上的组播加入以及真实手机的发现没有任何测试覆盖。`,
  },
  scripts: [t0],
} satisfies L2;
