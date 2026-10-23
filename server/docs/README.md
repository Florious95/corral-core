# Corral 跨端需求与技术契约正本

适用 Android / iOS / Desktop / 服务端。版本 **1.0.0**，profile **corral_common_v1**。

**本包是规范设计交付，不是已实现/部署/性能通过声明。** 代码取证基于当前工作树和提交 `7f1df440db28199ead2bc567e17f3560b27391db`；当前旧协议不能直接接收新消息。需求来源仍为项目需求维基/原始记录，本轮明确任务将其归一为本范围的跨端对接正本；范围外需求不被本包覆盖。

## 入口与职责

- [`requirements/`](requirements/)：7份 What & Why；35个原子需求，体验/SLO、故障边界、各端验收场景。不在需求里规定字段/框架。
- [`contracts/`](contracts/)：8份 How & Wire；40个条款、完整JSON Schema、严格状态机、路由算法/错误/安全边界。不把设计目标冒充源码现状。
- [TRACEABILITY-MATRIX](TRACEABILITY-MATRIX.md)：35→40双向映射、7×8总览、兼容决议、分阶段集成门与性能不可判边界。
- [`contracts/schemas/`](contracts/schemas/)：10份可离线解析的JSON Schema Draft 2020-12；与契约内联JSON逐字结构一致。`wire.schema.json`选type并校验实际payload，HTTP按指定`$defs`。
- [`examples/fixtures.json`](examples/fixtures.json)：纯合成数据的结构有效/无效报文及完整WS示例；不是生产凭据。
- [`tools/validate.py`](tools/validate.py)：离线验证schema自身、所有引用、内联同步、报文fixture、文档链接与映射覆盖、Ed25519/ES256/JWS/HMAC、关键语义边界。
- [`validation-report.json`](validation-report.json)：本次校验结果与被校验文件SHA-256；只证明离线文档工具通过，不证明产品实现。

## 1.1正式版本化增量

Cursor、QuestionnaireCard、ThinkingCard、执行模式/配置动作已由Sol裁定为独立`corral_common_v1_1`规范，入口见 [CTR-1.1](contracts/CTR-1.1-CURSOR-INTERACTIONS.md)、[11份完整Schema](schemas/1.1/README.md)、[基础Go API](contracts/CURSOR-ACP-GO-API-v1.md)、[独立盲测交接](contracts/CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)。原v1十Schema/八契约SHA冻结；规范发布不等于运行时/双端验收通过。旧端投影不取消另一个1.1端的问卷，基础施工包保持`server/internal/cursoracp`。

## Cursor Android / Desktop 客户端施工入口

[M2/M3 客户端架构与双轨任务书](blueprints/CURSOR-GUI-CLIENT-SPEC.md) 固定 HostFacade/1.1 窗口水合、Android Compose / 共享 Web–Tauri 卡片、CAS Action Dispatcher 与独立测试路径。Thinking 不造 Token；问卷仅广告选项，自由文本明确取消后走普通消息。M1 host-only 验收不代表网络/UI完成。CR-01不要求新Core制品；后续DR-01在单owner下正式授权限定compat双槽（原legacy≤1/common≤1），保留exclusive模式原单槽，不把旧manager伪装1.1；服务端HostFacade仍在server。Desktop的common认证需要真实平台传输窄桥，普通浏览器能力不冒充原生能力。该任务书不改变冻结v1/1.1 wire，也不是客户端已验收声明。

## Cursor M4 真实接线与交付入口

[M4 网络接线任务书](blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)承接已验M0/M1与离线M2/M3，定义同9900的legacy/common TLS隔离、主机实例/历史/操作门面、Android/Web–Tauri生产接线及双轨23场景。以独立[工作区目录HTTP Schema](schemas/m4/workspaces.schema.json)补目录入口，后续扩展亦单独版本化，不改冻结v1/1.1 wire；[validate_m4.py](tools/validate_m4.py)核离线子集。现有swap helper在“无监听”下不能独立回滚、现有release为不可分发debug签名，任务书明确要求先补部署guard/分发授权；其它施工并行继续，不把这两项未过门冒充通过。DG-01允许经版本/SHA认领的首次旧基线只要求legacy健康，但候选必须legacy+common1.1，回滚恢复旧能力集；DG-02批准OS原始argv对固定helper完整流水线做逐字节round-trip，不可证则替换前拒绝，不有损重启。

## Android API26 Ed25519引入授权

[CRYPTO-26](contracts/ADR-M4-ANDROID-ED25519.md)批准app单项固定依赖`org.bouncycastle:bcprov-jdk15to18:1.86`（MIT、零传递依赖），只用完整公钥校验与low-level验签，不注册全局Provider，不改Core/minSdk。决议公开7,177,698字节JAR成本及与Tink/旧I2P的实测取舍；151公开Wycheproof项的JVM结果不冒充API26/最终APK或性能通过。

## M4 Ingress Journal签署

[CRYPTO-GO-01](contracts/ADR-M4-GO-ED25519.md)批准复用已有`filippo.io/edwards25519 v1.2.0`并提升direct（BSD-3-Clause、零外部运行依赖），只作canonical/非identity/素数阶子群公钥门，仍由Go标准库验签；不手写曲线/点黑名单。独立复现identity伪签名、151公开向量及上游两包无缓存测试有收据，不冒充产品pair/auth/BS已修；[离线核验](tools/validate_server_ed25519.py)同时锁参考代码/许可/hash。

[IJ-01](contracts/ADR-M4-INGRESS-JOURNAL.md)批准有界durable-on-return交割、唯一顺序projector及A/D/P/固定F屏障；不改NF-01的3s和Client限制，不把page cache写入当持久化。公开Operation/Ready/决策与下一Prompt必须等真实投影，恢复幂等且不重发native动作。此为方案签署与参考判据，不是Journal红转绿或性能通过声明。

## Cursor披露命名空间与安全Fallback

[DP-01](contracts/ADR-M4-CURSOR-DISCLOSURE.md)固定P9/D3/S1共13个内部公开类型及来源/方向/内容证明，禁止cursor.*和远端method冒充内部类型。未知公开布局、prompt错误与未知stop reason只生成[封闭安全摘要](schemas/m4/safe-fallback.schema.json)，不归档原始秘密/未知字段，不把脱敏副本谎称完整原文；同一生产策略必须进入fixture网络验收。

## M4会话路由与受控兼容槽

[PG-01](contracts/ADR-M4-NATIVE-PANE-RESERVATION.md)批准before-create durable预约、共同guard fence及pane持久绑定后单次permit启动native；socket/server/PID-birth恢复逐阶段判定，不能先启动再打marker。隔离tmux合成FIFO门已实探，不冒充产品冷ref/崩溃验收；SIGSTOP不是已批准的授权门。

[BS-01](contracts/ADR-M4-IDENTITY-BOOTSTRAP.md)新增免Bearer但须已配对client签名的`POST /v1/identity/bootstrap`；新鲜发现提示只准bootstrap-only钉扎TLS，取得真实现行ID后完整走原认证，禁止过期候选延寿/猜ID/匿名地址泄露。[独立Schema](schemas/m4/bootstrap.schema.json)与[离线验证器](tools/validate_bootstrap_and_pane.py)提供双算法真签名与绑定反例，不代表端到端通过。

[DR-01](contracts/ADR-M4-DRIVER-COMPAT-ROUTING.md)正式修订全局单物理WS前置：默认旧Pi/Grok/TUI继续Legacy，已登记Cursor GUI走Common；同host唯一owner在限定COMPAT_DUAL下管理原legacy一根+common一根，凭据/端点/状态与会话来源隔离。只增加Cursor不再等待全量旧桥；common-only以后仍需完整桥门。文内明确internal/api最小private-pane guard/端口scope及后续权威UUID/incarnation映射，未声称新模式已实测通过。

## 三端接入顺序

1. 先读自己负责的REQ与矩阵；明确真实体验与SLO档位，再读关联CTR。
2. 实现host_id映射、信任材料/安全存储和扫码v2，保留旧v1独立配置。
3. 实现公共类型、短期认证、WS新profile能力协商、HTTP授权/Blob；单消息≤16KiB，不能将新schema强套旧帧。
4. 按声明能力接路由迁移、窗口、Provider、卡片、终端或通知。缺少能力隐藏/解释不支持，不猜原生Provider API。
5. 根据35场景写独立红测与三端互操作，先复现再实施修复；真实OS通知、终端/AVD、用户真机和性能A/B是后续独立门。

## 关键设计裁定

- **主机身份不变**：沿用128位Base32 host_id；钥/地址/配对凭据轮换不改Machine ID。新配对是主机签名+客户端持钥证明，非从无信任网络自报身份。
- **LAN优先不阻塞竞速**：LAN/TS/Relay在0/50/150ms启动；先认证可用者立即胜出，同批按LAN>TS>Relay；健康不抢占。此次明确要求覆盖旧“TS优先”，不覆盖静默探索约束。
- **小控制/大内容分离**：新WS完整消息≤16KiB，历史/快照/产物走授权HTTP；旧binary v1不变，性能未验证不得替换生产。
- **窗口与视口解耦**：16位Hex定位器≠事件游标；一致快照H+增量接续，Follow/Reading稳定锚点，主机持久索引与端缓存有界。
- **Provider能力真实**：规范SPI不保证某版本具某native API；动态目录符号链接/文件/时间预算拦截，选择补全仅写草稿。
- **没有外部exactly-once谎言**：操作ID去重、迁移fence；tmux/原生IO与数据库不能原子提交，崩溃结果未知必须明确，不自动重发。
- **系统通知独立后台保活**：APNs/FCM/Desktop载荷、受控DeepLink、Epoch/独立游标恢复；系统accepted/displayed/read分别举证，未配置不冒充支持。
- **现有尺寸哲学不变**：Presence只广播事实，客户端礼让，服务端无新增尺寸权利仲裁。
- **tmux控制与输出不混淆**：隔离tmux3.7c已证一条-C不能接收另一session的%output；因此每socket的-C仅做命令并no-output，实时字节复用既有按pane输出桥，不能误订阅丢会话输出。

## 已核事实与实现缺口

以下源码出处按monorepo路径引用，仅用于事实溯源；全部规范与schema可离线独立分发，不依赖仓库外链接。

| 直接代码/材料 | 读取到的事实 | 新设计缺口，不是已实现 |
|---|---|---|
| `server/internal/pairing/host_id.go`、`pairing/qr.go`、`api/identity.go` | 稳定Base32 host_id；QR v1和token/HMAC identify | QR v2、非对称双向证明、TLS pin/撤销 |
| `server/internal/protocol/frames.go`、`binary.go` | WS v1 envelope；raw binary编码payload上限1MiB | profile协商、16KiB新lane、HTTP bulk及跨epoch操作账本 |
| `server/internal/protocol/conversation.go`、`guirpc/worker.go` | conversation_v1；内存历史8MiB/4000条，单原生record32MiB；get_commands投影 | window_v1持久分页、统一rich surface、三端SPI及所有Provider能力实测 |
| `server/internal/guirpc/supervisor.go` | 当前仍有私有worker监督 | 纯原生透明桥接是目标，不假称本次已经移除包装器 |
| `server/internal/api/reflow_gate.go` | 跨分片DEC2026、resize epoch与新鲜快照防护 | 新持久-C控制、跨端阻尼、背压schema需要独立实现和回归 |
| `server/internal/notify/store.go` | 通知独立host-id、1000条保留；旧协议十进制seq | 统一Machine ID、Hex通知新profile、全平台系统push/DeepLink/恢复 |
| `docs/多端协同与尺寸驻留契约规范.md` | retain、Presence、客户端礼让、服务端零策略拦截 | 扩展明确Android/iOS，不能增设新仲裁层 |
| `requirement-wiki/wiki/concepts/host-auto-discovery-routing.md` | 旧TS优先、健康不抢占、全不可达不额外提示 | 本轮明确LAN>TS>Relay；只改变优先方向 |

## 离线核验

运行目录为仓库根；工具不联网、不读密钥、不启动tmux/daemon、不碰生产9900，不跑Go/Gradle/性能测试。

```bash
python3 -m pip install -r server/docs/tools/requirements.txt
python3 server/docs/tools/validate.py
```

若依赖已安装只执行第二行。

另有显式隔离行为探针 `python3 server/docs/tools/probe_tmux_scope.py`：只创建并自检项目内私有socket，复现一条-C的session输出范围，结束仅清理自建server；不由离线validate自动执行，不是性能/产品验收。收据位于 [tmux-control-scope.json](examples/tmux-control-scope.json)。修改收据后重跑validate以更新hash报告。缺依赖/任何引用、fixture、映射错误都非零退出，不以跳过视为绿。`--report`可指定项目内报告路径，默认写本目录validation-report.json。基于Schema的结构约束不能验证网络可达、状态机并发、OS送达、性能和真实Provider能力；工具明确只核离线子集。

文档规范词 MUST/必须、MUST NOT/不得是实现验收约束；SHOULD/建议允许带理由偏离。SLO是待验证目标，非现网承诺，更不是未经授权的供应商SLA。历史失效null性能JSON不具门禁权威。
