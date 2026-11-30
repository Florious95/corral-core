import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/pairing/probe_test.go';
import t1 from '@repo/server/cmd/agentmirrord/main_test.go';
import t2 from '@repo/server/internal/pairing/tswire_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/the-printed-guide-lists-every-reachable-address-and-never-the-tailnet-key.md',
  title: {
    en: 'At start the daemon prints the code and a guide with the primary URL, the token and every reachable address in LAN, tailnet, loopback order, warns when only loopback is left, and never prints the tailnet key',
    zh: '启动时守护进程打印配对码与指引，列出主选地址、令牌以及按局域网、tailnet、回环排序的每个可达地址，只剩回环时给出警告，且从不打印 tailnet 密钥',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A daemon start, once: after DNS-SD registration and before the LAN listener serves. Output goes to stdout.
- Inputs: the token, the bound LAN port, whether a tailnet key is configured, the \`-host\` / \`AGENTMIRROR_HOST\` override, the tailnet key, the host identity, and the host's network interfaces. The embedded node's tailnet address is not yet known at this point, so it is always absent.
- This contract covers address detection and the plain text; what the code itself encodes is the payload contract of this area.

**State / Branches**
- Address detection over interfaces that are up: \`127.0.0.0/8\` and \`::1\` are \`loopback\`; link-local addresses (\`169.254.0.0/16\`, \`fe80::/10\`), every other IPv6 address and \`198.18.0.0/15\` are skipped; \`100.64.0.0/10\` is \`tailnet\`; any other IPv4, public ones included, is \`lan\`.
- When interface enumeration fails altogether the set is only \`127.0.0.1\`.
- Primary host: the override when non-empty; otherwise the source address the routing table picks for a UDP connection to \`8.8.8.8:53\` (no packet is sent), unless that address would be skipped; otherwise the first \`lan\` address, then the first \`tailnet\` address, then \`127.0.0.1\`. A loopback automatic primary is replaced by a supplied tailnet address; a non-loopback one is kept.
- A tailnet address supplied later is inserted, tagged \`tailnet\`, just before the first loopback entry (or at the end); it is dropped when the same IP is already present, and nothing changes when none is supplied.
- Text after the code art: a rule line; \`配对信息 · 用 App 扫码，或手填以下内容：\`; \`  服务端 ws 地址 : ws://<primary>:<port>/ws\`; \`  配对 token      : <token>\`; \`  其他可达地址（若上面的连不上，改用下列之一）：\` followed by one line \`    ws://<ip>:<port>/ws   [<kind>]\` per address that is not loopback.
- With a tailnet key configured: one line \`  tailnet 地址   : ws://<ip>:<port>/ws\` per \`tailnet\` address in the set.
- No address other than loopback: two warning lines, the first starting \`  ⚠ 未探测到 LAN/tailnet 地址\`.

**Boundary Rules**
- Order: \`lan\` addresses sorted by their text, then \`tailnet\` sorted the same way, then loopback; \`127.0.0.1\` is appended when no loopback was found, so the set is never empty.
- The guide is not reprinted when the node comes up later, so the embedded node's tailnet address and node identity never appear in the printed code or guide.
- The tailnet key never appears anywhere in the plain text; the token appears there and inside the code, and nowhere else on stdout.

**Expected Output / Refusal**
- Classification: \`192.168.1.5\`, \`10.0.0.7\`, \`172.16.3.9\`, \`8.8.8.8\`, \`100.63.255.255\`, \`100.128.0.1\` and \`198.17.255.255\` are \`lan\`; \`100.64.0.1\`, \`100.101.20.3\` and \`100.127.255.254\` are \`tailnet\`; \`127.0.0.1\` and \`::1\` are \`loopback\`; \`169.254.1.2\`, \`198.18.0.1\`, \`198.19.255.255\`, \`fe80::1\` and \`2001:db8::1\` are skipped.
- Interfaces \`en0\` 192.168.31.116 and an IPv6 link-local, \`en1\` 10.20.55.20, \`utun3\` 198.18.0.1, \`bridge0\` 169.254.27.197, \`awdl0\` IPv6 only, \`lo0\` 127.0.0.1: the set starts \`10.20.55.20\`, \`192.168.31.116\` and contains neither \`198.18.0.1\` nor \`169.254.27.197\`.
- First-choice ladder: lan \`10.0.0.7\` and \`192.168.1.5\` with a tailnet and a loopback give \`10.0.0.7\`; only tailnet \`100.101.2.3\` gives it; nothing gives \`127.0.0.1\`. Detected \`127.0.0.1\` with tailnet \`100.101.2.3\` gives \`100.101.2.3\`; detected \`192.168.1.5\` stays.
- Guide for token \`tok-abc-123\`, port \`9900\`: contains the token, \`ws://\` and \`配对\`; with override \`10.0.0.9\` it contains \`ws://10.0.0.9:9900/ws\`.
- Addresses lan \`192.168.31.116\`, lan \`10.20.55.20\`, loopback: both \`ws://192.168.31.116:9900/ws\` and \`ws://10.20.55.20:9900/ws\` appear.
- Tailnet enabled with \`100.101.2.3\` and key \`tskey-auth-SECRET-guide\`: \`ws://100.101.2.3:9900/ws\` appears, the key does not.
- Loopback only: the text contains \`⚠\` and \`127.0.0.1\`; with lan \`192.168.1.5\` present it contains no \`⚠\`.

**Primary witness**: the address cases TestClassifyIP, TestDetectAddressesFakeIfacesExcludesVirtualTunnels, TestPickPrimary, TestDetectAddressesAlwaysHasLoopback and the three tailnet-insertion cases; the text cases TestPrintOnboardingDegradedWarns, TestHasReachableLAN, TestGuideNeverPrintsAuthKeyPlaintext and the daemon entry's TestPrintPairingGuideCarriesLegalExits, TestPrintPairingGuideHostOverride, TestPrintPairingGuideTailnetWired and TestAutomaticPairingHostUsesTailnetInsteadOfLoopback; all GREEN in both ledger runs.

**Evidence outside the native graph**: no test runs the default-route probe or watches what a real start prints; the guide tests on live interfaces depend on the machine they run on.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次守护进程启动时打印一次：在 DNS-SD 注册之后、局域网监听器开始服务之前，输出到标准输出。
- 输入：令牌、绑定后的局域网端口、是否配置了 tailnet 密钥、\`-host\` / \`AGENTMIRROR_HOST\` 覆盖值、tailnet 密钥、主机身份，以及主机的网络接口。此时内嵌节点的 tailnet 地址尚未得知，因此总是缺席。
- 本契约负责地址探测与明文；配对码本身编码的内容由本域的载荷契约负责。

**状态与分支**
- 在处于启用状态的接口上探测地址：\`127.0.0.0/8\` 与 \`::1\` 为 \`loopback\`；链路本地地址（\`169.254.0.0/16\`、\`fe80::/10\`）、其他所有 IPv6 地址以及 \`198.18.0.0/15\` 被跳过；\`100.64.0.0/10\` 为 \`tailnet\`；其他任何 IPv4（包括公网地址）为 \`lan\`。
- 接口枚举整体失败时，地址集只有 \`127.0.0.1\`。
- 主选主机：覆盖值非空时取覆盖值；否则取路由表为一次到 \`8.8.8.8:53\` 的 UDP 连接选定的源地址（不发包），除非该地址属于被跳过的网段；否则取第一个 \`lan\` 地址，再否则取第一个 \`tailnet\` 地址，最后取 \`127.0.0.1\`。自动得到的回环主选会被提供的 tailnet 地址替换；非回环的主选保持不变。
- 之后提供的 tailnet 地址标为 \`tailnet\`，插入到第一个回环条目之前（没有回环则放在末尾）；同一 IP 已存在时不插入，未提供时不变。
- 码图之后的文本：一条分隔线；\`配对信息 · 用 App 扫码，或手填以下内容：\`；\`  服务端 ws 地址 : ws://<primary>:<port>/ws\`；\`  配对 token      : <token>\`；\`  其他可达地址（若上面的连不上，改用下列之一）：\`，随后每个非回环地址一行 \`    ws://<ip>:<port>/ws   [<kind>]\`。
- 配置了 tailnet 密钥时：地址集中每个 \`tailnet\` 地址一行 \`  tailnet 地址   : ws://<ip>:<port>/ws\`。
- 除回环外没有任何地址：两行警告，第一行以 \`  ⚠ 未探测到 LAN/tailnet 地址\` 开头。

**边界约束**
- 顺序：\`lan\` 地址按文本排序，然后是同样排序的 \`tailnet\` 地址，最后是回环；没有探测到回环时追加 \`127.0.0.1\`，所以地址集从不为空。
- 节点之后拉起成功也不会重打指引，因此内嵌节点的 tailnet 地址与节点标识从不出现在打印的码或指引中。
- tailnet 密钥从不出现在明文的任何位置；令牌出现在明文与码中，标准输出的其他地方没有它。

**预期输出与拒收条件**
- 分类：\`192.168.1.5\`、\`10.0.0.7\`、\`172.16.3.9\`、\`8.8.8.8\`、\`100.63.255.255\`、\`100.128.0.1\` 与 \`198.17.255.255\` 为 \`lan\`；\`100.64.0.1\`、\`100.101.20.3\` 与 \`100.127.255.254\` 为 \`tailnet\`；\`127.0.0.1\` 与 \`::1\` 为 \`loopback\`；\`169.254.1.2\`、\`198.18.0.1\`、\`198.19.255.255\`、\`fe80::1\` 与 \`2001:db8::1\` 被跳过。
- 接口 \`en0\` 为 192.168.31.116 加一个 IPv6 链路本地地址、\`en1\` 为 10.20.55.20、\`utun3\` 为 198.18.0.1、\`bridge0\` 为 169.254.27.197、\`awdl0\` 只有 IPv6、\`lo0\` 为 127.0.0.1：地址集以 \`10.20.55.20\`、\`192.168.31.116\` 开头，且既不含 \`198.18.0.1\` 也不含 \`169.254.27.197\`。
- 首选梯级：lan \`10.0.0.7\` 与 \`192.168.1.5\` 加一个 tailnet 和一个回环得到 \`10.0.0.7\`；只有 tailnet \`100.101.2.3\` 时得到它；什么都没有时得到 \`127.0.0.1\`。探测到 \`127.0.0.1\` 且提供 tailnet \`100.101.2.3\` 时得到 \`100.101.2.3\`；探测到 \`192.168.1.5\` 时保持不变。
- 令牌 \`tok-abc-123\`、端口 \`9900\` 的指引：包含该令牌、\`ws://\` 与 \`配对\`；覆盖值为 \`10.0.0.9\` 时包含 \`ws://10.0.0.9:9900/ws\`。
- 地址为 lan \`192.168.31.116\`、lan \`10.20.55.20\` 与回环：\`ws://192.168.31.116:9900/ws\` 与 \`ws://10.20.55.20:9900/ws\` 都出现。
- 启用 tailnet、地址 \`100.101.2.3\`、密钥 \`tskey-auth-SECRET-guide\`：出现 \`ws://100.101.2.3:9900/ws\`，不出现该密钥。
- 只有回环：文本包含 \`⚠\` 与 \`127.0.0.1\`；存在 lan \`192.168.1.5\` 时不包含 \`⚠\`。

**主见证**：地址用例 TestClassifyIP、TestDetectAddressesFakeIfacesExcludesVirtualTunnels、TestPickPrimary、TestDetectAddressesAlwaysHasLoopback 与三个 tailnet 插入用例；文本用例 TestPrintOnboardingDegradedWarns、TestHasReachableLAN、TestGuideNeverPrintsAuthKeyPlaintext，以及守护进程入口的 TestPrintPairingGuideCarriesLegalExits、TestPrintPairingGuideHostOverride、TestPrintPairingGuideTailnetWired 与 TestAutomaticPairingHostUsesTailnetInsteadOfLoopback；两次账本运行中均为绿。

**原生图谱之外的证据**：没有测试运行默认路由探测，也没有测试观察真实启动打印了什么；基于真实网卡的指引测试结果取决于运行它们的机器。`,
  },
  scripts: [t0, t1, t2],
} satisfies L2;
