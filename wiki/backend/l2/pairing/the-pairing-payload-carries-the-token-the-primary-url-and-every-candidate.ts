import parent from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import scenario from '@native/backend/e2e/e2e-pairing-a-phone-scans-the-printed-code-and-confirms-the-host';
import t0 from '@repo/server/internal/pairing/qr_test.go';
import t1 from '@repo/server/internal/pairing/qr_identity_test.go';
import t2 from '@repo/server/internal/pairing/candidates_test.go';
import t3 from '@repo/server/internal/pairing/tswire_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'The pairing code encodes one JSON line with the version, the primary WebSocket URL, the token, the tailnet key field, every non-loopback candidate URL and the host identity',
    zh: '配对码编码一行 JSON，包含版本、主选 WebSocket 地址、令牌、tailnet 密钥字段、每个非回环候选地址以及主机身份',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- Building the code for one start: the token, the LAN port as text, the host identity, an optional tailnet node identity, the host name, the configured tailnet key, the detected address set (each address tagged \`lan\`, \`tailnet\` or \`loopback\`, in detection order) and the primary host.
- This contract covers what the code encodes; when it is printed and what plain text surrounds it is the printed-guide contract of this area.

**State / Branches**
- \`url\` is \`ws://<primary>:<port>/ws\`.
- \`candidates\`: the primary's URL first, unless the primary is a literal loopback IP (a host name is never treated as loopback); then the URL of every address not tagged \`loopback\`, in the given order; each URL appears once. A primary that is not in the address set (an override such as \`10.0.2.2\`) still leads.
- A loopback primary with only loopback addresses gives no candidates, and then the \`candidates\` key is absent from the JSON.
- \`ts_authkey\` carries the configured key verbatim, or the empty string when there is none; the key is always present.
- \`host_id\`, \`port\` (a JSON number), \`ts_node_id\` and \`name\` are present only when non-empty or non-zero; at daemon start \`ts_node_id\` is always empty, so it is absent.

**Boundary Rules**
- Keys appear in the order \`v\`, \`url\`, \`token\`, \`ts_authkey\`, \`candidates\`, \`host_id\`, \`port\`, \`ts_node_id\`, \`name\`; \`v\` is \`1\`.
- A payload built from only a URL and a token has exactly the keys \`v\`, \`url\`, \`token\`, \`ts_authkey\` and round-trips unchanged.
- The line is encoded as a QR code at medium error correction and drawn as text, one line per two module rows, using only \`█\`, \`▀\`, \`▄\` and space; every line has the same width, the art contains both dark and light cells, and the same content always gives the same art.
- Content beyond the QR capacity fails with \`pairing: qr encode\`, and printing the guide then fails.

**Expected Output / Refusal**
- Primary \`10.20.55.20\`, port \`9900\`, addresses \`10.20.55.20\` and \`192.168.31.116\` (lan), \`100.101.2.3\` (tailnet), \`127.0.0.1\` (loopback): candidates \`ws://10.20.55.20:9900/ws\`, \`ws://192.168.31.116:9900/ws\`, \`ws://100.101.2.3:9900/ws\`.
- Primary \`10.0.2.2\` with lan \`192.168.31.116\`: candidates \`ws://10.0.2.2:9900/ws\`, \`ws://192.168.31.116:9900/ws\`.
- Primary \`127.0.0.1\` with only loopback: no candidates.
- Token \`tok-1\` and key \`tskey-auth-test-123\`: \`ts_authkey\` equals \`tskey-auth-test-123\`; no key: empty.
- Host identity \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`, port \`9912\`, node \`node-1\`, name \`display-only\`: the JSON holds \`v\`, \`url\`, \`token\`, \`host_id\`, \`port\` (the number 9912), \`ts_node_id\` and \`name\`.
- A payload with token \`abc-legal-exit-token\` contains that token, and its art contains dark cells.

**Primary witness**: TestPayloadJSONContract, TestRenderQRStructure, TestLegalExitsCarryToken, TestOnboardingQRIncludesIdentityWithoutDroppingV1Fields, the six candidate cases (among them TestBuildCandidatesExcludesLoopbackAndLeadsPrimary and TestPayloadNoCandidatesOmitsKey) and TestOnboardingPayloadCarriesTSAuthKey with TestOnboardingPayloadEmptyAuthKeyStaysEmpty, all GREEN in both ledger runs.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 为一次启动构建配对码的输入：令牌、文本形式的局域网端口、主机身份、可选的 tailnet 节点标识、主机名、配置的 tailnet 密钥、探测到的地址集（每个地址标为 \`lan\`、\`tailnet\` 或 \`loopback\`，按探测顺序）以及主选主机。
- 本契约只管配对码编码了什么；何时打印、周围有哪些明文由本域的打印指引契约负责。

**状态与分支**
- \`url\` 为 \`ws://<primary>:<port>/ws\`。
- \`candidates\`：主选地址的 URL 在最前，除非主选是字面回环 IP（主机名从不视为回环）；随后按给定顺序列出每个未标为 \`loopback\` 的地址的 URL；每个 URL 只出现一次。不在地址集中的主选（如覆盖值 \`10.0.2.2\`）同样排在最前。
- 回环主选且只有回环地址时没有候选，此时 JSON 中不出现 \`candidates\` 键。
- \`ts_authkey\` 原样携带配置的密钥，没有密钥时为空串；该键总是存在。
- \`host_id\`、\`port\`（JSON 数字）、\`ts_node_id\` 与 \`name\` 只在非空或非零时出现；守护进程启动时 \`ts_node_id\` 总是为空，因此不出现。

**边界约束**
- 键的顺序为 \`v\`、\`url\`、\`token\`、\`ts_authkey\`、\`candidates\`、\`host_id\`、\`port\`、\`ts_node_id\`、\`name\`；\`v\` 为 \`1\`。
- 只用 URL 与令牌构建的载荷恰好含 \`v\`、\`url\`、\`token\`、\`ts_authkey\` 四个键，并能无损往返。
- 这一行按中等纠错级别编码为二维码并画成文本，每行覆盖两行模块，只用 \`█\`、\`▀\`、\`▄\` 与空格；每行宽度相同，图中既有深色也有浅色单元，相同内容总是得到相同的图。
- 内容超出二维码容量时以 \`pairing: qr encode\` 失败，随后打印指引失败。

**预期输出与拒收条件**
- 主选 \`10.20.55.20\`、端口 \`9900\`，地址 \`10.20.55.20\` 与 \`192.168.31.116\`（lan）、\`100.101.2.3\`（tailnet）、\`127.0.0.1\`（loopback）：候选为 \`ws://10.20.55.20:9900/ws\`、\`ws://192.168.31.116:9900/ws\`、\`ws://100.101.2.3:9900/ws\`。
- 主选 \`10.0.2.2\`，lan 地址 \`192.168.31.116\`：候选为 \`ws://10.0.2.2:9900/ws\`、\`ws://192.168.31.116:9900/ws\`。
- 主选 \`127.0.0.1\` 且只有回环地址：没有候选。
- 令牌 \`tok-1\`、密钥 \`tskey-auth-test-123\`：\`ts_authkey\` 等于 \`tskey-auth-test-123\`；无密钥时为空。
- 主机身份 \`AAAAAAAAAAAAAAAAAAAAAAAAAA\`、端口 \`9912\`、节点 \`node-1\`、名称 \`display-only\`：JSON 含 \`v\`、\`url\`、\`token\`、\`host_id\`、\`port\`（数字 9912）、\`ts_node_id\` 与 \`name\`。
- 令牌为 \`abc-legal-exit-token\` 的载荷包含该令牌，其图中有深色单元。

**主见证**：TestPayloadJSONContract、TestRenderQRStructure、TestLegalExitsCarryToken、TestOnboardingQRIncludesIdentityWithoutDroppingV1Fields、六个候选用例（其中包括 TestBuildCandidatesExcludesLoopbackAndLeadsPrimary 与 TestPayloadNoCandidatesOmitsKey），以及 TestOnboardingPayloadCarriesTSAuthKey 与 TestOnboardingPayloadEmptyAuthKeyStaysEmpty，两次账本运行中均为绿。`,
  },
  scripts: [t0, t1, t2, t3],
} satisfies L2;
