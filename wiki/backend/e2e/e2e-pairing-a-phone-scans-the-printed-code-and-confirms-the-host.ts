import pairing from '@native/backend/l1/pairing/a-phone-pairs-with-the-host-by-scanning-a-code';
import { run, printPairingGuideWithIdentity } from '@repo/server/cmd/agentmirrord/main.go';
import { EnsureToken } from '@repo/server/internal/pairing/token.go';
import { EnsureHostID } from '@repo/server/internal/pairing/host_id.go';
import { PrintOnboardingAll } from '@repo/server/internal/pairing/probe.go';
import { RegisterDNSService } from '@repo/server/internal/pairing/dnssd.go';
import { IdentifyMAC } from '@repo/server/internal/api/identity.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A phone scans the code the daemon prints at start, confirms it reached the right host, and authenticates with the token in it',
    zh: '手机扫描守护进程启动时打印的码，确认连到的是正确的主机，并用码中的令牌完成认证',
  },
  text: {
    en: `Tentative: no driver walks this journey at f41ed2682. Validates ${pairing}.

**Executor**: none yet. A black-box harness could walk every step below with a real daemon binary and an HTTP and WebSocket client standing in for the phone; a real phone is needed only for the camera scan.

**Driver**: none. Every daemon-level driver at f41ed2682 starts the daemon with an explicit token (the root harness, the upload journey and the gated status-probe journey), so the generated-token path, the printed code, the identity endpoints and DNS-SD are reached only by unit tests of the contracts below.

**Code this scenario drives that no import can name**: the whoami and identify handlers and the DNS-SD responder loop are methods, so they appear here and not under drives.

**What a pass requires**: the token in the decoded code equals the token in the printed guide and survives a restart; whoami answers without the token; identify returns bound equal to the dialled address and a mac that the phone recomputes from the token; the WebSocket accepts that token; after the token file is deleted and the daemon restarted, the old token is refused.

**What this track cannot prove**: the camera decoding a terminal-rendered code, the order in which the app tries candidates, and DNS-SD discovery on a real network with real multicast.`,
    zh: `待定：f41ed2682 上没有任何驱动走过这段旅程。验证 ${pairing}。

**执行者**：暂无。黑盒夹具可以用真实守护进程二进制加一个代替手机的 HTTP 与 WebSocket 客户端走完下面每一步；只有用摄像头扫码这一步需要真实手机。

**驱动**：无。f41ed2682 上所有守护进程级驱动（根夹具、上传旅程、带门控的状态探针旅程）都以显式令牌启动守护进程，所以自动生成令牌、打印的码、身份端点和 DNS-SD 只被下面各契约的单元测试触达。

**本场景驱动但无法用导入点名的代码**：身份查询与身份证明的处理器以及 DNS-SD 应答循环都是方法，因此写在这里而不放进 drives。

**通过条件**：解码出的码中的令牌与打印指引中的令牌相同，并且重启后不变；身份查询不含令牌；身份证明返回的 bound 等于拨号地址，mac 能被手机用令牌重新算出；WebSocket 接受该令牌；删除令牌文件并重启后，旧令牌被拒绝。

**本轨道无法证明的内容**：摄像头能否解码终端渲染的码、App 尝试候选地址的顺序，以及真实网络、真实组播下的 DNS-SD 发现。`,
  },
  steps: [
    {
      en: 'Start agentmirrord with neither -token nor AGENTMIRROR_TOKEN and a scratch -state-dir; expect stdout to show the code art followed by the lines 服务端 ws 地址, 配对 token and the list of other reachable addresses, and expect the files token and host_id in the state directory with mode 0600.',
      zh: '在既没有 -token 也没有 AGENTMIRROR_TOKEN 的情况下，用临时 -state-dir 启动 agentmirrord；预期标准输出先是码图，随后是「服务端 ws 地址」「配对 token」两行和其他可达地址列表，并预期状态目录中出现权限为 0600 的 token 与 host_id 文件。',
    },
    {
      en: 'Decode the code; expect one JSON line with v 1, url, token equal to the printed token, ts_authkey empty, host_id equal to the content of the host_id file, port and name, plus candidates when a LAN address exists.',
      zh: '解码该码；预期得到一行 JSON，含 v 为 1、url、与打印令牌相同的 token、为空的 ts_authkey、与 host_id 文件内容相同的 host_id、port 与 name，存在局域网地址时还含 candidates。',
    },
    {
      en: 'Restart the daemon on the same state directory; expect the same token and the same host_id.',
      zh: '在同一状态目录上重启守护进程；预期令牌与 host_id 均不变。',
    },
    {
      en: 'From the phone side, GET /pair/whoami on a candidate address; expect v, host_id, name, port and addresses, and no token anywhere in the body.',
      zh: '从手机一侧对某个候选地址 GET /pair/whoami；预期得到 v、host_id、name、port 与 addresses，且答复中任何位置都没有令牌。',
    },
    {
      en: 'POST /pair/identify with v 1, the host_id, a fresh nonce of 32 lowercase hex characters and the dialled IPv4 as dest_ip; expect bound equal to that address and port, and a mac equal to the HMAC-SHA256 the phone computes from the token.',
      zh: '向 /pair/identify POST v 为 1、该 host_id、新生成的 32 位小写十六进制 nonce 以及拨号所用 IPv4 作为 dest_ip；预期 bound 等于该地址与端口，mac 等于手机用令牌算出的 HMAC-SHA256。',
    },
    {
      en: 'Connect to /ws and authenticate with the token from the code; expect the authentication to be accepted.',
      zh: '连接 /ws 并用码中的令牌认证；预期认证被接受。',
    },
    {
      en: 'Stop the daemon, delete the token file, start it again; expect a new token in the printed guide and the old token to be refused on /ws.',
      zh: '停止守护进程、删除令牌文件后再次启动；预期打印指引中出现新令牌，旧令牌在 /ws 上被拒绝。',
    },
  ],
  drives: [run, printPairingGuideWithIdentity, EnsureToken, EnsureHostID, PrintOnboardingAll, RegisterDNSService, IdentifyMAC],
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [28, 29] },
  ],
} satisfies Scenario;
