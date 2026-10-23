# CRYPTO-GO-01 · Go服务端Ed25519完整公钥验证与依赖授权

> **Sol正式裁定，版本1.0.0。批准复用已在server依赖图中的`filippo.io/edwards25519 v1.2.0`，由indirect提升为direct；公钥严格校验后仍用`crypto/ed25519.Verify`验签。** 不换整套密码系统，不写曲线/域运算，不维护小阶点黑名单，不改冻结wire。与[BS-01](ADR-M4-IDENTITY-BOOTSTRAP.md)、[CTR-01](CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[Android CRYPTO-26](ADR-M4-ANDROID-ED25519.md)共同生效。

## 1. 客观根因与复现边界

Developer收据：`.team/nodes/cursor-gui-m4-dev/tmp/weak-ed25519-check.txt`记录`standard_verify_identity_key=true`。Sol使用独立Go模块、无真实身份/凭据的合成向量，已在**Go1.27.1**独立复现：A为identity，R为标准basepoint，S=1，`crypto/ed25519.Verify(A, 任意合成消息, R||S)`返回true。

需要纠正一个细节：**该版本标准库并非“只查32字节长度”。** 实际`crypto/internal/fips140/ed25519.newPublicKey`还调用`SetBytes`检查on-curve；缺少的是本产品要求的canonical/nonidentity/prime-subgroup公钥策略。不要把公钥注册前提缺失误报成标准库在正常可信公钥下的任意签名伪造CVE。

identity使验证等式中的消息相关项为零，因此“原生verify返回true”不能证明对方持有一个合规公钥对应的私钥。CTR-01的输入包括不可信JWK，必须在绑定/持久化/授权前完成严格公钥检查。`crypto/x509`解析或`VerifyWithOptions`也没有公开的等价完整点验证开关；不能通过导入Go的`internal`包或复制其曲线源码绕过依赖治理。

本裁定中的**完整验证不是要求点阶为8L**。Ed25519合法公钥须canonical、非identity且处于**素数阶L子群**，拒绝纯小阶与带torsion分量的mixed-order点；目标与Android的`validatePublicKeyFull`一致。

## 2. 唯一批准依赖：复用而非新增一套库

```go
require filippo.io/edwards25519 v1.2.0
```

这是go.mod声明，不是第二份require：将现有`v1.2.0 // indirect`移动到direct require组，删旧行，保留唯一相同版本。**本次授权不是`go get -u`/latest，不允许顺便升级Tailscale或其它模块。** Go minimal-version-selection不是安全锁；CI需核`go list -m`实际选中版本仍精确等于1.2.0，发现更高版本应单独复核，不以旧sum冒充新版本验证。

| 项目 | 固定事实 |
|---|---|
| Module / version | `filippo.io/edwards25519 v1.2.0`，已存在于本仓库`server/go.mod`间接依赖与go.sum |
| 上游 | [版本源码](https://github.com/FiloSottile/edwards25519/tree/v1.2.0)、[固定版本API](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) |
| VCS commit | `b182a6575cfd9f4fbb1d1d4e487a6b00a3ec06f7`，模块缓存版本元数据指向此tag |
| License | **BSD-3-Clause**；[1.2.0原文副本](../licenses/filippo-edwards25519-v1.2.0-LICENSE.txt) |
| go.sum | `h1:crnVqOiS4jqYleHd9vaKZ+HKtHfllngJIiOpNpoJsjo=` |
| go.mod sum | `h1:xzAOLCNug/yB62zG1bQ8uziwrIqIuxhctzJT18Q77mc=` |
| 模块ZIP | **56,057 bytes**；SHA-256 `98f2d3ca9b88daa031b0fb2fb521b7ea386af1fed61b6f445a20bef7fa381c17`，不是最终daemon的体积增量 |
| Go要求/本机 | 模块最低Go1.24.0；项目go1.26.5、本次实跑Go1.27.1 |
| 外部运行依赖 | **0**；模块go.mod无require，纯Go，不用cgo/JNI/系统密码Provider |

该模块跟踪并扩展Go标准库对应edwards25519实现，有上游回流历史；README也明确一般签名应优先用标准库。本轮只需其公开点/标量校验原语。**这是基于源码/API/既有依赖的工程选型，不伪称Go团队对本产品校验组合的官方认证或完整密码审计。** 不选另一套宽松ZIP-215签名语义替代本产品JWK策略。

[选型与执行收据](../blueprints/evidence/cursor/server-ed25519-dependency-ruling.json)保留源/许可/hash与OSV精确版本查询。此次OSV返回空对象；这不证明无漏洞。不得vendor/裁剪/复制库源码，不加replacement覆盖，不导入其field包实现业务曲线数学。

## 3. 完整校验算法：只组合上游公开原语

1. 原始公钥必须恰好32bytes，`Point.SetBytes`成功，且`Point.Bytes()`与输入逐字节相同。**SetBytes本身允许非canonical编码，单独调用不够。** 输入不能被canonicalize后偷偷替换JWK x/thumbprint。
2. 与`NewIdentityPoint()`比较，identity直接拒绝。
3. 用库的`MultByCofactor`求`[8]A`，用库的`Scalar.Invert`求`8⁻¹ mod L`，再以库的`ScalarMult`求`Q=ScalarMult(inverseEight, MultByCofactor(A))`。只在`Q == A`时接受。
4. 公钥通过后，签名仍必须64bytes，随后标准库普通`ed25519.Verify`核收到的原始JWS ASCII两段；不预hash、无ctx/ph、不宽松重编码签名。

理由：曲线群中`A=A_L+T`，T属于8-torsion；库cofactor运算消去T，逆8将素数阶分量还原，因此Q等于A当且仅当T=0；再排除identity即可。此处只定义**接受策略**并使用库实现所有算术，不自行写曲线加倍、域逆元、解码器、order乘法位循环或常量点黑名单。

两个禁止的捷径：仅`[8]A != identity`不能排除mixed-order；把L送入模L Scalar后求`[L]A`会先化成零而失去判别力。不得“清除cofactor后把新点当用户公钥”，那会改变身份/JWK与签名输入绑定。

### 已编译并实跑的完整参考代码

以下为独立探针的完整`strict.go`，不是伪代码。产品可按现有commonapi helper风格重命名，但前后置语义必须保持。没有私有红测实现；其SHA在收据中与本段逐字节核验。

```go
package edcheck

// @contract
// @pre encoded is an untrusted Ed25519 compressed public key, not a signature R.
// @post Only canonical, nonidentity, prime-subgroup keys pass before stdlib verification.
// @err Invalid encoding, identity, torsion or mixed-torsion points return false.
// @inv All curve/scalar arithmetic uses the fixed library's exported primitives.
import (
	"bytes"
	"crypto/ed25519"

	"filippo.io/edwards25519"
)

func validEd25519PublicKey(encoded []byte) bool {
	if len(encoded) != ed25519.PublicKeySize {
		return false
	}
	p, err := new(edwards25519.Point).SetBytes(encoded)
	if err != nil || !bytes.Equal(p.Bytes(), encoded) || p.Equal(edwards25519.NewIdentityPoint()) == 1 {
		return false
	}
	eightBytes := [32]byte{8}
	eight, err := new(edwards25519.Scalar).SetCanonicalBytes(eightBytes[:])
	if err != nil {
		return false
	}
	inverseEight := new(edwards25519.Scalar).Invert(eight)
	cofactorMultiple := new(edwards25519.Point).MultByCofactor(p)
	projected := new(edwards25519.Point).ScalarMult(inverseEight, cofactorMultiple)
	return projected.Equal(p) == 1
}

func strictVerify(public, message, signature []byte) bool {
	return validEd25519PublicKey(public) && len(signature) == ed25519.SignatureSize && ed25519.Verify(ed25519.PublicKey(public), message, signature)
}
```

公钥策略不等于对签名R调用同一helper：合法Ed25519签名的R理论上可为identity，不能新增“R必须非identity”的无依据限制。对已验证的素数阶A，标准库现有canonical S与验证等式继续负责签名验证；本轮不重写验签算法。

## 4. 接线位置、失败及资源约束

- 授权write scope：`server/go.mod`/必要的`go.sum`、`server/internal/commonapi/**`现有PublicKey/JWS统一helper与identity加载验证、对应普通auth/BS回归；仅因公用helper确有归属再小范围调整其现有包，不开新密码子系统。架构席没有代Developer修改产品依赖/代码。
- 在PublicKey统一校验入口中复用**同一个**完整策略，覆盖初次pair请求、Thumbprint的有效key前提、auth/BS proof、签名验证前及已登记/持久化client key重载。仅在bootstrap一个handler里检查而让普通pair/auth或旧store绕过不合规。
- 旧store中的非法key必须可见地拒绝授权或按既定无效状态规则失败；不能自动生成新host_id/私钥、清空配对库或静默把非法key正规化。已由标准库生成的正常key均满足素数阶前提，legacy token/HMAC不受影响。
- BS-04按BS-01的401 UNAUTHORIZED统一错误；pair/auth沿原契约受控错误。失败不能consume配对/发Bearer/进入Ready，也不打印原key/JWS/signature/nonce。编码长度/JSON预算/alg/kid检查继续前置；公钥通过不是claims/TTL/nonce/candidate/pin通过。
- ES256、TLS证书/SPKI验证、Go标准库签名生成保持原路径；不能因这次授权修改Android依赖/Core或全局TLS行为。
- 计算只在身份/握手后台路径，不在每个终端按键、卡片delta或渲染中重复做。可复用不可变inverse-eight或有界完整key+信任代次缓存；不是本轮实现前提。缓存成功结果不得绕过撤销/轮换；不缓存无限网络输入。仍需原预验签限流/有界body与deadline。

## 5. 已执行核验及其边界

Go1.27.1、GOWORK=off、GOPROXY=off、所有go test都带`-count=1`：

| 实验 | 客观结果 |
|---|---|
| identity+A任意合成消息的原生验证 | 标准库true；严格组合false |
| 纯8-torsion子群 | 8点全部拒绝，含identity |
| basepoint+非零torsion | 7点全部拒绝，尽管各自`[8]A != identity`；证明只查小阶不足 |
| 非canonical/坏长度/无效点 | 1个negative-zero别名、3个坏长度/坏点输入全部拒绝 |
| 标准生成的有效key/签名 | 64个全部通过；192个坏签名、64个错误消息全部拒绝；私钥仅内存存在 |
| 固定公开Wycheproof151项 | **88valid接受、63invalid拒绝，0偏差**；向量hash与Android同源 |
| 选定库自己的测试 | `filippo.io/edwards25519`及`/field`两个包重新运行通过；不把缓存算本次绿 |

order-eight测试点来自上游`extra_test.go`，仅是**公开测试fixture**；产品参考helper没有任何坏点列表。依赖与收据均未引入生产凭据、真实模型或网络连接；唯一外部HTTP为公开OSV精确版本查询。

这些是独立参考helper/库的证据，**不是commonapi产品红转绿、真实配对/Bootstrap端到端、三端一致性、性能或生产已修复**。未修改go.mod的架构授权不等于实际resolved直接依赖已交付。

## 6. 双轨交接与放行

Developer立即将现有依赖提升direct，接统一key入口；Tester在独立worktree按既定私有红测纪律施工，不把其实现交给Developer。公开参考探针不替代私有场景测试。最终`go test -count=1`汇合：

| ID | 必测产品边界 |
|---|---|
| GED-01 | pair→持久化→auth→BS真实HTTP：正常Ed25519/ES256都能工作，原claims/nonce/pin/撤销门不松 |
| GED-02 | identity、全部纯小阶、mixed-order、noncanonical、非法点/长度，在初次pair/已登记key/重载store均拒绝，不能只检查BS |
| GED-03 | 错alg/kid、重复JSON键、S≥L、错误消息/R/S/长度，仍按原JWS规则失败；不把key check冒充完整验签 |
| GED-04 | 有效签名但绑定/TTL/nonce错误、撤销/轮换后命中缓存，仍不授权；失败没有半写/假Ready |
| GED-05 | Go严格策略与Android BC full对公开边界向量一致；Desktop真实native桥按既有要求验证，不借本Go结果替客户端过门 |
| GED-06 | 实际`go list -m`为1.2.0/direct唯一行，sum/许可证可追溯；无新外部模块、replace/vendored复制或宽松consensus替换 |
| GED-07 | 冷握手/并发失败限流、CPU/内存/缓存有界；空闲零新增固定轮询；热终端没有密码计算/子进程 |
| GED-08 | legacy Pi/Grok/TUI及原TLS/P-256不变；包测试与既定网络回归全部无缓存绿后才纳入产品验收 |

性能仍先环境门、再既定同批A/B；不可判不放行。CI/交付许可中纳入本BSD版权与disclaimer，无需为此新增许可证插件。
