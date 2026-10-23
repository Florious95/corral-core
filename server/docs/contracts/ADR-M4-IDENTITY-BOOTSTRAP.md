# BS-01 · identity_bootstrap_v1：已配对设备免 Bearer 恢复当前候选

> **Sol架构签署：新增独立HTTP扩展 `identity_bootstrap_v1`。已配对客户端以保存的主机信任根验证TLS，再用自己的已登记私钥签名请求获取当前真实CandidateSet。** 不需要Bearer、不需要旧candidate_id、不降低验签或候选TTL；不开放匿名地址清单。冻结v1/1.1文件不改，正常认证/路由仍按原契约。

关联：[CTR-01](CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-02](CTR-02-MULTI-PATH-RACING-ROUTER.md)、[M4任务书](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)。完整可用[JSON Schema](../schemas/m4/bootstrap.schema.json)；真实签名的纯合成[示例与验证收据](../blueprints/evidence/cursor/m4-bootstrap-reference.json)。示例私钥只用于内存合成并不落盘，不是生产凭据/信任根。

## 1. 根因、复现与变更边界

开发Runtime实测报告：长时间离线后Bearer/旧候选同时过期，DHCP换址；mDNS只发现主机ID和新地址，没有主机动态生成的candidate_id。`/v1/identity/candidates`要求Bearer，而`/v1/auth/challenge`要求当前候选ID，产生有向依赖环。

架构席独立源审查：开发工作树 `server/internal/commonapi/identity_http.go` 的 `ServeHTTP` 在candidates分支先Authenticate；challenge遍历当前CandidateSet按ID匹配、不匹配返回PATH_UNAVAILABLE。CTR-02.1也明确mDNS不是身份、过期候选不得发起新连接。这是协议缺口，不是让客户端补猜UUID的实现问题。

确定性红测：保存真实配对身份→可控时钟推进至候选/Bearer均过期→换当前LAN地址/候选ID并仅发布新DNS-SD提示→客户端从持久配对身份冷启；旧闭环应无法获得有效ID。绿测必须走本扩展、再走**原封不动的**challenge/complete；不得直接颁发Bearer代替认证。架构席仅运行离线真实签名/Schema/状态参考测试，没有重跑开发Runtime或生产网络。

此扩展解决的是**发现到了新地址但没有认证入口ID**。如果主机完全不可发现、物理网络不通、用户撤销配对、主机钥无可信轮换链，仍应明确报错/重新配对；不能宣称自动恢复所有离线网络。

## 2. 发现提示不等于候选：严格区分两类拨号

| 类型 | 来源、权限与生命周期 |
|---|---|
| `BootstrapHint` | 当前接口新收到的DNS-SD/mDNS、经授权tailnet当前发现、已配对配置中的可验证稳定域名/relay入口。只有地址/端口/host_id/来源/收到时间，不持有伪造candidate_id。只准用于有界的**TLS身份探测及本bootstrap HTTP**，不能直接当Candidate用于业务WS、challenge或写入epoch。 |
| `Candidate` | 本次或原流程取得的已验签CandidateSet成员；ID必须由host权威候选注册表生成，未过期且generation/host相符，才进入CTR-02竞速与原认证。 |

这是CTR-02的**显式增量例外**：允许从新发现提示发起bootstrap-only拨号；不允许给旧过期Candidate改名为Hint来规避TTL。旧缓存IP本身不是新发现；其origin仅可与新的合法发现记录匹配后用于此次探测。mDNS提示仅在相同当前接口/网络代次有效，最长30s；serviceLost/网络切换立即失效。远端域名使用本次受支持的DNS/tailnet解析及原有目标策略，不能把任意广播URL提升为稳定配置。

- Hint目标必须满足既有可达地址策略：拒绝unspecified、multicast、broadcast，mDNS来源须当前接口/网络可达；IPv6 link-local的scope必须是该接口。loopback只允许显式本地测试/已配置本机用途，不因广播自动接纳。DNS重解析后的地址同样重验；“来源于本接口”仍不是服务器身份。
- 先TLS、再任何HTTP身份材料。TLS必须钉扎配对记录中的`tls_spki_sha256`，并按CTR-01验证其与已存host key/host_id绑定；自签证书不能用“信任所有”回调。禁止TOFU、仅系统CA即采信、下载新钥后自证、改用明文。
- `host_id`广播只是选取本地记录的提示；真正身份由已保存信任根和签名决定。SPKI未知/变更无有效轮换链时不发送client proof，提示需可信轮换/重新配对。
- bootstrap-only请求不带Bearer、Cookie、配对HMAC、session ID、prompt、私密RPC或设备描述。拒绝HTTP重定向、URL userinfo/query/fragment；origin只允许规范HTTPS origin，不接受路径。禁止`Host`/`Forwarded`/TXT任意内容变成服务端候选授权。
- 单次冷恢复总预算5s（DNS/TLS/HTTP/验签都计入），最多4个在途、每层最多2个，沿用LAN0/Tailscale50ms/Relay150ms启动优先。某提示身份失败只淘汰该提示，不污染同host其他提示；首个完整合法bootstrap结果胜出，取消其余。取消/网络切换后旧代结果不能入池。正常候选竞速与原认证另有原预算，不能把bootstrap偷偷循环成无限恢复。
- 重试仅由用户/网络变化/既有有界退避策略触发，不加空闲固定轮询或重复后台唤醒。

## 3. HTTP与完整签名语义

### 3.1 Endpoint

`POST /v1/identity/bootstrap`；真实TLS，`Content-Type: application/json`，无Content-Encoding；请求原始UTF-8 body≤4096bytes，响应≤32768bytes，超限中止。JSON拒绝重复键、无效UTF-8、未知属性、非规范Base64URL、额外protected header。响应`Content-Type: application/json`、`Cache-Control: no-store`；不得缓存于公共代理/CDN，不开启全来源CORS。Web/Tauri沿用其原生受信HTTP/TLS桥，不能为浏览器方便发明query token或关闭pin。

此入口必须在Bearer middleware**之前显式挂载**，但仍执行真实TLS、Origin策略、大小/速率限制及下面的client签名授权。不是把整个`/v1/identity/*`设为public。`GET /v1/identity/candidates`仍需Bearer；challenge的candidate_id必填且真实匹配要求不变。

Request是`BootstrapRequest`，唯一字段`proof`为CTR-01同格式flattened JWS。分别按新`ClientHeader`、`ClientClaims`验证解码内容，再验签。不得拿v1 `ProtectedHeader`的typ枚举拒绝已明确定义的本扩展，也不得反向放宽普通auth的typ。

### 3.2 ClientClaims / 请求验签

Schema已穷举字段，全部必需，无`candidate_id`和Bearer：

| 字段 | 严格含义 |
|---|---|
| `schema_version` / `purpose` | 固定1 / `candidate_bootstrap` |
| `host_id` / `client_id` | 保存的已配对主机/客户端标识；host按client_id查**本地已登记、未撤销**公钥，不从请求接收新钥 |
| `client_nonce` | 每次尝试新的CSPRNG32bytes Base64URL无填充；不能与auth nonce混用 |
| `request_origin` | 此次HTTPS连接的规范origin（scheme/host/显式非默认端口，IPv6按标准括号形式）；客户端严格比较所拨origin，不可跟随重定向 |
| `tls_spki_sha256` | 实际TLS peer SPKI SHA-256，同时必须等于已配对pin |
| `issued_at` / `expires_at` | UTC时间戳，`0 < expires_at-issued_at ≤ 30s`；server要求issued_at不早于now-60s、不晚于now+60s，且expires_at>now。不得因过期接受签名换长TTL；时钟错误明确提示校时 |

ClientHeader：`alg`仅EdDSA(Ed25519)/ES256(P-256)，必须匹配已登记key类型；`kid`为该key按CTR-01的RFC7638 thumbprint；`typ`固定`corral-bootstrap-client+jws`。签名输入、ES256原始64字节R||S及曲线阶内r/s、Ed25519严格公钥/签名验证完全沿用CTR-01/CRYPTO-26，不接受DER签名、`none`、远程jku/x5u、新key自签或算法回退。

Go服务端的完整公钥门按[CRYPTO-GO-01](ADR-M4-GO-ED25519.md)实施：固定复用`filippo.io/edwards25519 v1.2.0`，完整canonical/非identity/素数阶子群校验后才调用标准库Verify；普通pair/auth与持久化旧key不能绕过，不只在BS检查。

server必须在验签通过后原子消费 `(client_id, client_nonce)`，同一nonce重复返回409；断线/响应丢失由client生成新nonce重试，不重放旧请求。nonce cache最多4096项，保留到其请求expires_at，未过期项不能为新请求逐出；满则429。未验签客户端不能占用nonce槽。重启可清除此短期cache，但每次响应仍绑定新client请求且**本接口不授予业务权限**；需要跨重启防重放时可复用现有持久nonce实现，不能把cache清除当作重新授权配对。

### 3.3 Response与绑定

200 body为`BootstrapResponse`，仅：

- `candidate_set`：**原CTR-02 CandidateSet完整对象**，包括原host JWS proof；原schema、payload≤8192的JWS边界、最多16项等约束全部保持。返回当前权威快照，不延长旧候选TTL、不让client生成ID。
- `bootstrap_proof`：新HostHeader / HostClaims。header `typ=corral-bootstrap-host+jws`，alg/kid匹配已钉扎host key，不接受响应提供的新信任根。

HostClaims含schema_version1、purpose`candidate_bootstrap_result`，**精确回显**host_id/client_id/client_nonce/request_origin/tls_spki_sha256，新增以下两个哈希，并给出host签名issued_at/expires_at（有效期>0且≤30s）：

1. `request_sha256 = Base64URL(SHA256(ASCII(request.proof.protected + "." + request.proof.payload + "." + request.proof.signature)))`；无填充。计算原JWS字段字节，不重新序列化请求JSON。
2. `candidate_claims_sha256 = Base64URL(SHA256(Base64URLDecode(candidate_set.proof.payload)))`。先按CTR-02核对CandidateClaims与外层host_id/generation/candidates**深度一致**，再验此哈希；不需要发明JCS canonicalizer，也不能只hash generation遗漏地址。

client先验证两层host签名、Schema、pin/host/client/nonce/origin/两哈希及时间，再提升候选。签名结果仅绑定当前尚在等待的nonce；旧响应、别的client响应、混拼CandidateSet均不采信。首个合法结果获胜时关闭其余请求/丢弃其nonce。

host signed时间与本地时钟差须落在CTR-01的±60s允许范围。签名寿命最长30s，且整次请求5s单调预算；对已验签issued_at可建立本次host时钟估计，候选剩余寿命按保守的`issued_at + 整次请求已耗时`比较，单调截止不晚于请求开始时刻加`candidate.expires_at-issued_at`。不能因设备时钟校准给候选增加寿命；时间无法判定时失败可见，不假装永不过期。candidate.expires_at≤该保守host时间的项不进入可拨集合。空CandidateSet可以是结构合法响应，但不能算恢复成功。

### 3.4 权威候选刷新与新LAN地址

服务端可在本入口内部触发**有限一次**当前候选快照刷新，前提是client签名已验证、未撤销且速率限制通过。新增ID只能由既有host候选注册表生成，沿原generation/TTL/签名规则提交；不能把客户端传来的UUID/origin原样注册。

请求origin至少对应一个当前有效、该客户端允许使用的候选，才可返回成功恢复。host必须依据实际本机监听/接口地址、已配置tailnet/relay路由等可信来源确认origin的归属；不能信任HTTP Host、X-Forwarded-*或mDNS文本作为证据。DHCP更新尚未进入权威注册表时，可基于可信接口快照刷新再返回；仍不可证/无法形成合法现行集合则503，不放宽challenge。

该接口只返回该已配对client原本有权发现的主机地址与relay route元数据，绝不包含relay access secret、tailscale authkey、配对secret或Bearer。relay来源须既定受信路由映射，不能因为浏览器签了任意origin就把私人代理地址加入。

## 4. 错误与状态机

错误为`BootstrapError`（复用冻结Error shape，不新增v1错误码），`message`等于固定code、request_id可为null，outcome固定`not_applied`，无原始异常/地址/签名/私钥：

| HTTP | code | 行为 |
|---|---|---|
| 400 | BAD_REQUEST | schema/size/header/时间文法错误；不consume nonce |
| 401 | UNAUTHORIZED | 未登记/撤销/错host/key/pin/签名、过期proof统一响应，避免枚举client；不颁token |
| 409 | CHALLENGE_REPLAY | 本bootstrap命名空间nonce已消费；生成新nonce，不能重发旧proof |
| 429 | RATE_LIMITED | Retry-After至少1s；retryable=true/retry_after_ms在原上限内 |
| 503 | PATH_UNAVAILABLE | 当前权威候选不可用/刷新预算耗尽；不能猜ID继续auth |
| 404 | UNSUPPORTED_CAPABILITY或旧host的NOT_FOUND | 明确主机不支持恢复扩展；保留可用已认证连接，提示升级/重新配对；不能自动降级为不验签 |

预验签按真实peer IP有界token-bucket：burst10、补充1次/s；验签后每client burst3、补充1次/10s；IP桶最多4096、空闲10min淘汰；容量满拒绝新桶，不无限分配。连接/错误body预算复用主HTTP边界。不得信任任意Forwarded绕过限流或把未知客户端细节写日志。

| 状态 | 事件/前置 | 动作 | 后继 |
|---|---|---|---|
| `PairedOffline` | 无当前可拨Candidate/Bearer；有已保存信任根 | 当前网络代次收集新Hint，启动一次5s恢复 | `Discovering` |
| `Discovering` | 新鲜Hint；有并发空位 | bootstrap-only TLS pin验证；失败关闭该连接 | `Pinned`或继续本轮；耗尽→可见Offline |
| `Pinned` | pin/主机绑定已证；client私钥可用 | 生成新nonce、签名上述claims；POST固定endpoint | `AwaitingBootstrap` |
| `AwaitingBootstrap` | 全部Schema/签名/回显/哈希/时间/候选约束通过且仍本代 | 原子安装权威CandidateSet；取消其他bootstrap | `CandidatesReady` |
| `CandidatesReady` | 至少一项当前有效且已验签 | **原CTR-01**以真实candidate_id challenge/complete；不省略任一验签 | `Authenticated`或按原有限失败流程 |
| `Authenticated` | 原profile_hello/ready成功 | 原路由/epoch、恢复窗口、CAS/IJ规则 | 业务Ready |
| 任意等待态 | cancel/网络代次变化/timeout/撤销 | 关闭自己连接、销毁此次nonce/未采用响应；保留配对信任记录 | Offline或新代；旧代不能获胜 |

## 5. 实施范围与双轨验收

授权write scope：`server/internal/commonapi/**` identity bootstrap专用handler、已登记client校验与候选权威刷新seam；`server/internal/discovery/**` 新鲜Hint/接口变化元数据；`server/cmd/agentmirrord/**` 精确路由/限流组装；`app/`与`web/` v2 HostDriver冷启动恢复。不要求修改Core，不开放整个identity前缀，不重写frozen schema。

开发先服务端handler/签名与独立fixture，再Android/Tauri网络恢复；Client复用已有Ed25519/P-256与TLS pin，不新增密码依赖。旧的authenticated candidates仍正常。Tester独立worktree与私有红测，Developer只读此公开矩阵；最终无缓存`go test -count=1`及Gradle `--rerun-tasks`汇合。真正连通性/性能前仍需环境门与同批A/B。

| ID | 场景 | 必须断言 |
|---|---|---|
| BS-01 | 冷启、候选/Bearer双过期、LAN换址、新mDNS提示 | 无旧地址业务拨号；bootstrap得真实新ID；原双向auth完成 |
| BS-02 | 正确私钥但无Bearer/无candidate_id | bootstrap成功；普通candidates仍401；bootstrap本身不给Bearer |
| BS-03 | 假mDNS/错误TLS pin/假host公钥 | 不发client proof、不写业务数据、不存新信任根 |
| BS-04 | revoked/未知client/算法错配/非法Ed25519点或ES256签名 | 统一401；没有候选/nonce槽/配对身份泄漏 |
| BS-05 | 重放nonce、response错client/nonce/origin/pin、混拼CandidateSet | 不安装；原nonce不得再次成功；新nonce可按预算尝试 |
| BS-06 | 当前地址尚未注册、恶意Host/Forwarded/签名任意origin | 只从真实接口/授权relay源刷新；不可证503，不造ID |
| BS-07 | 两层签名任一坏、外层与claims不一致、hash错、duplicate key | 全部失败；不可只验TLS或只验bootstrap_proof |
| BS-08 | 过期/将过期候选、时钟偏差、请求5s到期 | 不延寿、不无限重试；旧代响应不覆盖当前代 |
| BS-09 | 空集合、候选超界、body超限、nonce/rate桶满 | 资源有界、明确错误，不把空200当业务Ready |
| BS-10 | Relay/Tailscale/LAN提示竞争与取消 | 有界并发/正确优先；hint从不直接变业务Candidate |
| BS-11 | 旧host404、私钥不可用、无任何新发现/无可信轮换链 | 明确恢复边界，保留旧可用连接；不绕过认证或要求盲信 |
| BS-12 | 主机/应用重启、前后台、省电恢复、多端同时启动 | nonce互不串台，旧连接/epoch不双写，无新固定唤醒循环 |

**验收边界：本文是授权增量与测试交接。离线真签名向量通过不等于Android真机、真实DHCP、网络端到端或生产部署通过。**
