import images from '@native/backend/l1/input/images-sent-from-the-phone-land-on-the-host';
import daemon from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import play0 from '@repo/e2e/harness/upload_transport_probe_test.go';
import { run } from '@repo/server/cmd/agentmirrord/main.go';
import { New } from '@repo/server/internal/tsnetd/tsnetd.go';

export default {
  semanticStatus: 'tentative',
  title: {
    en: 'A phone on cellular uploads an image to its host’s tailnet address through the app’s own tailnet tunnel, and the image lands on the host',
    zh: '处于蜂窝网络的手机经 App 自带的 tailnet 隧道把图片上传到主机的 tailnet 地址，图片落到主机上',
  },
  text: {
    en: `Tentative: its only scenario script does not build at f41ed2682, and even when it built it would exercise no product code. Validates ${images} and ${daemon}.

**Executor**: the scenario script runs entirely in-process on loopback: a mock HTTP server that stands in for /upload and always answers {"path":"/tmp/probe-upload.txt"}, and a minimal SOCKS5 proxy that counts the connections it accepts. No daemon, no app and no tailnet node take part.

**Driver**: the scenario script, two cases. TestUploadTransportProbe: subtest A_no_proxy_probe_must_HIT expects a direct POST not to touch the proxy, B_with_proxy_probe_must_NOT_HIT expects a POST through the SOCKS5 dialer to reach it. TestUploadTransportProbeSelfCert: X_tailnet_direct_probe_HIT posts directly to 100.64.0.1:65533 with a 500 ms timeout and expects the proxy untouched, Y_lan_direct_probe_NOT_HIT expects a direct POST to the loopback server to succeed without the proxy. Both cases are RED in the witness ledger because the harness module does not compile.

**What a pass requires** (of the script): the proxy connection count rises only in the proxied subtest, and the direct loopback POST succeeds.

**What this track cannot prove**: that the app's uploader sends 100.64.0.0/10 targets through the embedded node's loopback SOCKS5 tunnel, that the daemon's tailnet listener serves /upload on the LAN port number, and that the bearer token, the size limits and the stored name behave there as on the LAN. Even a passing script shows only that a Go HTTP client honours a configured SOCKS5 dialer. The functions under drives are what the scenario itself would drive; the script drives none of them.`,
    zh: `待定：唯一的场景脚本在 f41ed2682 上无法编译，而且即使能编译也不会触达任何产品代码。验证 ${images} 与 ${daemon}。

**执行者**：场景脚本完全在进程内、在回环地址上运行：一个代替 /upload 的模拟 HTTP 服务器，总是回答 {"path":"/tmp/probe-upload.txt"}；一个统计入站连接数的最小 SOCKS5 代理。守护进程、App 与 tailnet 节点都不参与。

**驱动**：场景脚本中的两个用例。TestUploadTransportProbe：子用例 A_no_proxy_probe_must_HIT 预期直连 POST 不经过代理，B_with_proxy_probe_must_NOT_HIT 预期经 SOCKS5 拨号器的 POST 到达代理。TestUploadTransportProbeSelfCert：X_tailnet_direct_probe_HIT 以 500 毫秒超时直连 100.64.0.1:65533 并预期代理未被触达，Y_lan_direct_probe_NOT_HIT 预期直连回环服务器的 POST 不经代理即成功。由于夹具模块无法编译，两个用例在见证账本中均为红。

**通过条件**（对脚本而言）：代理连接数只在走代理的子用例中增加，直连回环服务器的 POST 成功。

**本轨道无法证明的内容**：App 的上传器是否把 100.64.0.0/10 目标经内嵌节点的回环 SOCKS5 隧道发出、守护进程的 tailnet 监听器是否在与局域网相同的端口号上提供 /upload，以及令牌、大小限额和落盘文件名在那里是否与局域网上一致。脚本即使通过，也只说明 Go 的 HTTP 客户端会遵从配置好的 SOCKS5 拨号器。drives 中的函数是场景本身会驱动的代码，脚本一个也没有驱动。`,
  },
  steps: [
    {
      en: 'Pair the phone by scanning a code that carries a ts_authkey, so the app brings up its own tailnet node; put the phone on cellular so its host is reachable only at a 100.64.0.0/10 address.',
      zh: '扫描携带 ts_authkey 的码完成配对，使 App 拉起自己的 tailnet 节点；把手机切到蜂窝网络，使主机只能经 100.64.0.0/10 地址到达。',
    },
    {
      en: 'Attach an image and send it; expect the app to open the upload connection through the embedded node’s loopback SOCKS5 tunnel rather than straight out of the cellular interface.',
      zh: '附上一张图片并发送；预期 App 经内嵌节点的回环 SOCKS5 隧道建立上传连接，而不是直接从蜂窝网卡发出。',
    },
    {
      en: 'Expect the daemon’s tailnet listener to answer 200 with {"path": ...} and the image to exist at that path on the host.',
      zh: '预期守护进程的 tailnet 监听器返回 200 与 {"path": ...}，且主机上该路径存在这张图片。',
    },
  ],
  script: play0,
  drives: [run, New],
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [21, 22] },
  ],
} satisfies Scenario;
