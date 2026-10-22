# CRYPTO-26 · Android API 26 Ed25519依赖选型与引入授权

> **Sol正式裁定，版本1.0.0。授权Developer在app添加下述唯一implementation；不要求改Core、升minSdk或放宽CTR-01。** 本次完成公共制品/源码/许可证/通告审查与JVM原语探针，不等于Android设备、APK体积或握手端到端已验收。

## 1. 唯一批准坐标

```kotlin
implementation("org.bouncycastle:bcprov-jdk15to18:1.86") { version { strictly("1.86") } }
```

| 项目 | 冻结值 |
|---|---|
| group/artifact/version | `org.bouncycastle:bcprov-jdk15to18:1.86`，无动态版本/区间/SNAPSHOT |
| 来源 | Maven Central；现有mavenCentral仓库即可，无JitPack/自建镜像/二进制复制 |
| 许可证 | **MIT**（Maven名Bouncy Castle Licence）；[上游1.86原文](https://raw.githubusercontent.com/bcgit/bc-java/r1rv86/LICENSE.html)、[本包版权/许可副本](../licenses/bcprov-jdk15to18-1.86-LICENSE.txt) |
| JAR SHA-256 | `fc50334d4d87b4272e72fa95ca748ead05bdef02ef760a5b13f64ffee317cd81` |
| 实测JAR大小 | **7,177,698 bytes**；不是APK增量，更不宣称“只有几十KB” |
| Maven非test传递依赖 | **0**（实际1.86 POM） |
| 所用原语类 | `org.bouncycastle.math.ec.rfc8032.Ed25519`，实测classfile major49（Java5字节码） |
| 使用范围 | app客户端CTR-01的Ed25519公钥完整校验与原始Ed25519验签；不承担TLS/JCA全局替换 |

`strictly`防同坐标被冲突解析静默换版。Developer应留实际resolved artifact/版本/SHA收据，并用dependencyInsight核没有同时混入bcprov-jdk18on/jdk15on/SpongyCastle等重复实现。不得把jar放libs、修改/裁剪jar或复制密码源码进app，也不得额外添加bcpkix/bcutil/Provider插件。Sol不抢占Developer正在施工的app模块来编辑Gradle。

## 2. 体积与安全取舍：不是把“轻量API”说成“轻量制品”

实际对比 [来源与执行收据](../blueprints/evidence/cursor/android-ed25519-dependency-ruling.json)：

| 候选 | 实测JAR字节/直接非test依赖 | 审查结果 |
|---|---|---|
| `net.i2p.crypto:eddsa:0.3.0` | 63,292 / 0 | **不批准。** OSV命中GHSA-p53j-g8pw-4w5f / CVE-2020-36843；实际原语接受S+群阶变体。不为小几十KB引入已知可塑性缺陷或自己补密码数学 |
| `com.google.crypto.tink:tink-android:1.24.0` | 3,508,938 / 4个POM依赖（annotation-jvm/jsr305/gson/error_prone_annotations） | 受维护、Apache-2.0且很有实战背景；**本轮不选**。raw Ed25519Verify只核签名，不提供本轮所需的完整公钥验证入口；合成identity公钥/签名通过raw verify，仍需另外可靠地实施JWK点策略 |
| `org.bouncycastle:bcprov-jdk18on:1.86` | 7,224,011 / 0 | 同源算法，但不选Java8+变体；对本次旧Android没有必要 |
| **`org.bouncycastle:bcprov-jdk15to18:1.86`** | **7,177,698 / 0** | **批准。** 受维护、单制品零传递依赖、Java5兼容变体，直接提供完整公钥验证+普通Ed25519 verify，无需手写曲线/小阶点黑名单 |

**取舍公开：不是声称BC比Tink文件更小，也不是穷尽全世界密码库。** 本轮把“严格有效公钥、无自研密码补丁、受维护、单一零传递依赖”作为合规过滤，再选已审查BC变体中较小且适合旧Android者。BC的lightweight指可直接调用原语、不注册JCA Provider，**不是存在一个只含Ed25519的官方小Maven包**。当前release未启minify，不能借R8假设承诺APK只增加用到的几类；不顺带开启全app R8/混淆来隐藏体积成本。

Tink测试现象**不在此宣称为Tink CVE或普通可信公钥下的任意消息伪造漏洞**：raw verifier有其公钥前提。本契约还要求先验证不可信JWK为有效非无穷远公钥；选择有现成完整验证API的库避免把额外曲线检查交给业务代码。OSV对固定Tink/BC坐标本次返回空集也不等于无漏洞保证，收据明确此边界。

## 3. 使用契约：只用low-level，不改全局Provider

与[CTR-01](CTR-01-HOST-IDENTITY-AND-PAIRING.md)和[M4接线任务书](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)共同生效，wire/JWK/JWS字段不变。

1. 先按既定规则核JWK `kty=OKP/crv=Ed25519`、alg=EdDSA、kid thumbprint、最短Base64URL与32字节x。未知算法不回退ES256；不能在Ed25519失败时试另一个算法直到某个通过。
2. **验签前必须完整公钥验证：** 使用`Ed25519.validatePublicKeyFull(publicKey, 0)`，false即拒绝绑定/认证。不是仅核32字节长度，不换成Partial，不接受identity/小阶或非法编码点。完整验证覆盖本轮JWK公钥策略；不得手写ECC或为了压包维护一份自己抄的小阶点表。
3. 签名必须恰好64字节；签名字节是收到的ASCII `protected + "." + payload`，按RFC7515原始两段组成，不能将payload JSON重排后验。使用普通Ed25519 `Ed25519.verify(signature, 0, publicKey, 0, signingInput, 0, signingInput.size)`；不用Ed25519ph/ctx、不额外hash、不加Tink前缀、不把签名当ASN.1 DER。
4. 校验失败/异常统一fail-closed为可见的密钥/签名错误，不返回true、不进入已绑定/ready；长度/编码先受预算限制，错误日志不含原key材料、JWS或nonce。验签成功仍需核claims全部绑定项、TTL/nonce/client/host/candidate/pin及challenge未消费；密码原语正确不代替认证状态机。
5. **禁止**`Security.addProvider/insertProviderAt/removeProvider`、替换Android内置BC、全局注册BouncyCastleProvider或强制所有JCA查找走BC。只调用上述静态纯Java原语，避免影响OkHttp/TLS/既有Core。依赖不需要JNI或网络服务。
6. ES256继续用已实现的Android JCA/Keystore P-256路径：客户端可选择Keystore ES256签名，仍必须验证Ed25519与ES256两种主机证明。JOSE 64字节r||s与JCA DER的既定严格转换、曲线/范围校验不省略。不为了这次依赖把ES256/TLS也改为BC实现。
7. 密码工作在握手后台线程做，不能阻塞Compose首帧，也不放进token/卡片渲染热路径。首用预计算/初始化成本单独量；已验证公钥缓存仅按完整key+信任代次、有界，吊销/轮换失效，不无限缓存不可信网络key。

## 4. 已执行的客观核验

- 公共Maven POM/JAR/sources的大小与SHA、1.86发行tag MIT许可；未读真实凭据、未改app/Core依赖。
- JDK17上直接装载三种候选实际jar，以公开RFC8032向量验证合法签名、错误消息、S+群阶及合成identity key。BC完整公钥校验+verify拒绝后两类；Tink拒绝S+群阶；I2P接受S+群阶，和已知通告一致。
- 选定BC组合执行公开Wycheproof **151项：88 valid接受、63 invalid拒绝、0偏差**。向量固定提交`5722833ca004983abd1a91bcb6c24596d50ac0f9`，URL/hash见收据。没有JCA全局Provider列表变化。

这些是JVM原语证据，**不是API26设备通过、APK体积已测、全部密码系统审计或CTR-01端到端验收**。下载的jar/源码仅在项目研究scratch中，不作为产品vendored二进制提交。

## 5. Developer / Tester 交接与放行

授权Developer立即添加§1这一项implementation并接已有握手verify边界；不等待Core发版，不提高minSdk，不增加第二密码库。先保留最小diff，其它M4工作继续。

Tester独立扩充M4-02/现有`SurfaceM4NetworkAcceptanceTest`，不把Sol公开参考探针当私有红测实现：

| ID | 必测实际边界 |
|---|---|
| C26-01 | **真实API26运行环境**加载所选原语，RFC8032与JWS实际ASCII两段通过；不能只在JDK17/Robolectric伪装API26 |
| C26-02 | API26与当前API设备都能验证Ed25519/ES256；现有Keystore客户端签名路径不回退或失效 |
| C26-03 | 错误长度/消息、S≥L（含S+L）、非法/非规范/identity/小阶公钥、算法混淆、错误kid、重复JSON键等严格拒绝；复用公开Wycheproof与另行独立边界生成 |
| C26-04 | Ed25519有效签名但nonce/TTL/client/host/candidate/TLS pin错误，认证仍拒绝；失败不触发绑定/ready |
| C26-05 | JCA Provider列表顺序不变，legacy TLS/Pi/Grok/TUI/Core制品不变；不存在第二BC变体/额外传递依赖 |
| C26-06 | 新鲜构建测APK/DEX实际增量、初始化耗时、主线程阻塞/内存；按原性能门非回归，不能把JAR大小当最终包差值 |
| C26-07 | 最终APK包含MIT版权许可，固定制品SHA/版本在构建收据可追溯；发布签名/115门仍原样成立 |

```bash
./gradlew :app:dependencyInsight --configuration debugRuntimeClasspath --dependency bcprov --rerun-tasks
./gradlew :app:testDebugUnitTest --rerun-tasks
./gradlew :app:connectedDebugAndroidTest --rerun-tasks -Pandroid.testInstrumentationRunnerArguments.class=dev.agentmirror.app.conversation.surface.SurfaceM4NetworkAcceptanceTest
```

Runner明确选择API26设备serial、再跑当前API设备；启动前资源/环境按既定M4门。不在未经确认的用户设备上安装/清数据。Developer将本文件的[MIT副本](../licenses/bcprov-jdk15to18-1.86-LICENSE.txt)纳入app现有开源许可展示/分发物（建议资产`app/src/main/assets/licenses/bcprov-jdk15to18-1.86.txt`），不为许可证引入新Gradle插件。

体积/性能或API26发现真实失败则先复现定位、再回到此决议作有证据的小增量；不能跳验签、换已知有缺陷的小库或扩大Provider替换来“跑绿”。本批准是依赖引入授权，不是无条件发布许可。
