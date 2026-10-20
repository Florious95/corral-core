# CTR-01 · 主机身份、配对与认证

> 版本 1.0.0；设计正本，非现有服务端支持声明。关联 REQ-01.1～01.5、REQ-02.1/02.5、REQ-06.2/06.5、REQ-07.5；逐项反向映射见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-01.1 · 身份及材料生命周期

- `host_id` 是 128 位随机数的 RFC 4648 大写无填充 Base32（26 字符，最后字符仅 `AEIMQUY4`）；它就是 Machine ID，不再发明硬件序列号或基于地址/密钥的第二主键。
- 首次启动原子创建并持久化；现有 `host_id` 原样沿用。主机名称、地址、端口、Provider、配对授权、TLS 证书及主机签名密钥轮换均不改变它。绝不读取/上传 MAC、IMEI、磁盘序号作为身份。
- 私钥和身份文件目录仅主机账户可读写（Unix 0700/0600，Windows 等效 ACL）；写入采用临时文件、fsync、原子替换。并发首次创建用单实例锁，已有无效材料应报错，不得悄悄重生身份。
- 磁盘克隆时管理员必须显式选择“迁移原主机”或“创建新身份”。两台同时使用相同身份材料无法由协议分辨，不得声称物理防克隆。硬件丢失身份或无旧私钥的恢复属于重新物理认领。
- 客户端绑定键为 `host_id`，并钉住主机公钥与允许的 TLS SPKI SHA-256 集合；跨主机绝不共用认证/HTTP/缓存命名空间。`client_id` 为客户端安装级随机 UUIDv4，卸载并丢失私钥后重新授权。

## CTR-01.2 · 扫码与唯一授权

二维码是 UTF-8 单个 JSON 对象 `PairQR`，不是 URL 或执行命令。`v=2` 与旧 QR v1 明确区分。Schema 见文末；compact JSON 编码总长必须 ≤2331 **字节**，生成端先删去可重新发现的候选直到满足上限，不得截断 JSON。最多 16 个候选只是池上限，不是保证 QR 能装下 16 个地址。

`pair_secret` 为独立 CSPRNG 32 字节、无填充 Base64URL；`pair_id` 单次使用，默认有效期 120s、最大 300s。扫码载荷包含主机身份公钥、TLS 钉扎及有限的启动候选；候选是提示，不是认证证据。二维码本身是秘密，默认不写磁盘/日志/通知，不放进公开仓库。v2 不携带 Tailscale auth key；私网入网在独立授权流程完成，不能复用主机 secret。旧 v1 的 `ts_authkey` 只在明确的 legacy 通道处理，绝不复制到 v2。

客户端首先解析并验证完整结构、时间范围、长度和密钥，然后放入临时配对上下文；完整认证成功后才原子持久化绑定。更改已有绑定的公钥必须经过旧钥签名轮换，或由用户在可信现场明确重新认领；不能仅凭相同 `host_id` 覆盖钉扎。

## CTR-01.3 · 密码学与握手线缆

### 算法与签名精确规则

- 每端 MUST 实现 Ed25519 (`EdDSA`) 验签；ES256（ECDSA P-256/SHA-256）可作为具有硬件密钥需求的端的签名算法，三端与服务端 MUST 实现两种算法的验证。每把钥的 JWK `kty/crv` 唯一决定合法 `alg`，无算法自动回退。
- 公钥使用文末 `PublicKey` 的最小 JWK；`kid` 为 RFC 7638 SHA-256 JWK thumbprint 的无填充 Base64URL。不得从未受信 `kid` 动态下载密钥。
- 签名采用 RFC 7515 Flattened JWS JSON Serialization，恰好 `protected/payload/signature` 三个字段，无 unprotected header。Protected Header 解码后必须匹配 `ProtectedHeader`；所有 header 都受签，`none`、额外字段及 `crit` 均拒绝。
- 签名字节是 ASCII `protected + "." + payload`，Base64URL 无填充；验证使用收到的原始两段，**不得先解析再重新序列化**。payload 解码后按相应 Claims schema 验证；拒绝重复 JSON 键、非法 UTF-8、NaN、非最短 Base64URL。
- Ed25519 签名为 64 字节；ES256 JOSE 签名为 32 字节大端 r 后接 32 字节大端 s（不是 ASN.1 DER）；r/s 必须在曲线阶内。JWK 点必须有效且非无穷远点。签名比较由密码库执行；HMAC 使用常数时间比较。

### HTTP 端点及严格顺序

所有 `/v1/` 均为目标新端点；只走 TLS 1.3 或具备等效安全性的 TLS 1.2。自签名主机通过扫码钉扎的 SPKI 建立私有信任，不允许“忽略 TLS 错误”。首次握手未钉扎前只能显示物理认领，禁止发送主机授权材料。所有候选通过同一信任验证；透明 Relay 的内层 TLS 必须端到端终止于主机。

| HTTP | 请求 schema | 成功响应 | 超时与错误 |
|---|---|---|---|
| POST `/v1/auth/challenge` | `ChallengeRequest` | 200 `ChallengeResponse` | 1s；未知客户端的 auth 为 401；pair 不存在/过期为 410 |
| POST `/v1/auth/complete` | `CompleteRequest` | 200 `AuthResult` | 1s；验证失败 401，已消费 409 |
| GET `/v1/identity/candidates` | 无正文，Bearer | 200 `CandidateSet`（CTR-02） | 1s；未认证 401 |
| GET `/v1/identity/rotation` | 无正文，可未认证 | 200 `RotationRecord`，无变更 204 | 1s；它只是供旧钉扎验证的材料 |
| DELETE `/v1/clients/{client_id}` | 无正文，具 manage scope 的 Bearer | 204 | 3s；跨授权域 403，重复删除仍 204 |

1. Client 先校验目标 TLS pin，再发送 purpose、主机/客户端 ID、客户端公钥、32 字节随机 client_nonce、candidate_id；pair 时带 pair_id，auth 时 pair_id 必须为 null。
2. Server 对 auth 校验已登记且未撤销的客户端公钥；对 pair 校验一次性授权仍有效，生成独立 32 字节 server_nonce 与 challenge_id。`ChallengeClaims` 绑定客户端公钥 thumbprint、两端 nonce、候选、TLS pin、身份和用途；用主机私钥签为 `challenge`。挑战 TTL 30s，过期不容忍；客户端对主机时间允许 ±60s 校验但不能延长服务器 TTL。
3. Client 验主机签名与 Claims 每一绑定项，构造 `client_proof`：payload 必须和 challenge 的 payload **逐字节相同**，protected 的 typ 为 `corral-client+jws`，签名钥必须是该客户端公钥。
4. pair 额外带 `pair_hmac = Base64URL(HMAC-SHA256(pair_secret_bytes, UTF8("corral-pair-v2\n" + challenge.protected + "." + challenge.payload + "." + challenge.signature)))`；这里 `\n` 表示单个 LF 字节。auth 时 `pair_hmac=null`。secret 本身不经 HTTP 发送。
5. Server 原子校验未消费挑战、双签、用途、绑定项、TTL、TLS pin、pair HMAC。pair 将 pair_id 消费与客户端公钥登记写同一持久化事务，挑战也只可成功一次。失败不能留下半授权。未持久化前不能返回成功。
6. 返回 CSPRNG 至少 256 位的短期 `session_token`（最长 5min），绑定 host/client/scopes/撤销代次。可信现场QR默认授权read/input/manage/approve/notify五项，主机管理员可收紧，客户端请求不能自增scope；新auth沿已登记scope，不因重连扩权。Bearer 仅放 Authorization header；只向已钉扎主机发送，不能给 Relay 代理、URL、日志。打开 WSS 后按 CTR-03 协商能力；挑战认证不是会话订阅或 Provider 启动。

单 IP/客户端认证请求 5/s、burst 10，全局 100/s；429 带 Retry-After。未消费挑战内存最多 4096、TTL 淘汰；磁盘配对历史有界。不能以 QR secret 作为长期 token。客户端私钥使用 Android Keystore、iOS Keychain/Secure Enclave（算法可用时）、Desktop 系统凭据库；无安全存储时显式标记，不明文回退。

## CTR-01.4 · 认证状态机与轮换

| 当前状态 | 事件 | 前置条件 | 原子动作 | 下一状态 / 失败 |
|---|---|---|---|---|
| Unbound | 扫码 | QR 完整、未过期、可信现场 | 暂存钥与单次授权，不写正式绑定 | Scanned；非法保持 Unbound |
| Scanned | TLS 建立 | SPKI 属扫码 pin 集合 | 建挑战上下文 | Challenging；不符→Rejected |
| Bound | token 到期/新认证 | 公钥钉扎有效 | 新 nonce，purpose=auth | Challenging |
| Challenging | 收到挑战 | 主机签名、用途、身份、nonce、pin、时间均匹配 | 签 client proof，pair 时附 HMAC | Proving；任一不符→Rejected |
| Proving | complete 成功 | 服务端事务已提交，结果 host/client 匹配 | 原子写绑定/保存短期凭据 | Bound |
| Proving | 超时/回包丢失 | 成功与否未决 | 保留临时上下文；auth 可新挑战；pair 先以同一 client_key 发 auth 探知是否已登记，不重复领新客户端 | Challenging 或 Rejected |
| Bound | 合法 rotation | old_key_proof 用旧钉扎验证；claims 与外层逐字段等价；generation 严格增；not_before 已到 | 原子更新公钥/pins，保留 host_id | Bound |
| Bound | 未签名新钥 | 无有效旧钥链 | 禁止连接与换绑，要求物理认领 | Rejected |
| Bound | 撤销 | 授权管理动作已持久化 | token 立即无效、≤5s 关闭该客户端所有连接 | Revoked |
| 任意临时状态 | TTL 到/用户取消 | 未提交绑定 | 擦除临时 secret 与挑战 | Unbound 或原 Bound |

轮换记录的 JWS payload 必须是 `RotationClaims`，typ=corral-host+jws；新钥或 pin 不可由普通发现广播决定。新旧 TLS pin 可重叠最多 24h，移除旧 pin 也需新一代旧信任链签名材料。旧钥丢失不支持远程自动恢复。

## CTR-01.5 · 边界断言、错误及兼容

- 扫码/挑战 JSON 请求体 ≤16KiB，QR 更严格；公共发现不返回 token、私钥、私网 auth key、会话正文。`HOST_MISMATCH`/`KEY_MISMATCH` 不可重试降级，`PAIR_EXPIRED` 可重新扫码，`CHALLENGE_REPLAY` 不重放旧证明。
- v1 现状是稳定 Base32 host_id、QR token 与 HMAC identify，不是非对称认证。新认证未协商/实现前不宣称“主机签名已上线”；旧 v1 只在用户已明确使用 legacy 配置时走原协议，不让新绑定静默降级。
- 配对 secret、Bearer、push token、TLS 私钥不记录；日志记 host_id、client_id、challenge_id、候选、过期比较两边时间与错误码，不记证明/nonce 原文。源代码现状与迁移差异见入口 README。
- 本契约不能防御已经完全控制主机账户/设备安全存储的攻击者；授权范围仍必须逐资源检查。

## 完整 JSON Schema

机器正本：[identity.schema.json](schemas/identity.schema.json)。共享类型见 [CTR-03](CTR-03-TRANSPORT-AND-FRAMING.md) 的 common schema。每个 HTTP 请求/响应按本节端点指定的 `$defs` 校验；根 anyOf 仅用于类型集合检查，不能替代端点选择。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/identity.schema.json",
  "title": "Corral common v1: identity",
  "$defs": {
    "PublicKey": {
      "oneOf": [
        {
          "type": "object",
          "properties": {
            "kty": {
              "const": "OKP"
            },
            "crv": {
              "const": "Ed25519"
            },
            "x": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
            }
          },
          "required": [
            "kty",
            "crv",
            "x"
          ],
          "additionalProperties": false
        },
        {
          "type": "object",
          "properties": {
            "kty": {
              "const": "EC"
            },
            "crv": {
              "const": "P-256"
            },
            "x": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
            },
            "y": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
            }
          },
          "required": [
            "kty",
            "crv",
            "x",
            "y"
          ],
          "additionalProperties": false
        }
      ]
    },
    "JWS": {
      "type": "object",
      "properties": {
        "protected": {
          "type": "string",
          "maxLength": 1024,
          "pattern": "^[A-Za-z0-9_-]+$"
        },
        "payload": {
          "type": "string",
          "maxLength": 8192,
          "pattern": "^[A-Za-z0-9_-]+$"
        },
        "signature": {
          "type": "string",
          "maxLength": 86,
          "pattern": "^[A-Za-z0-9_-]{85}[AQgw]$"
        }
      },
      "required": [
        "protected",
        "payload",
        "signature"
      ],
      "additionalProperties": false
    },
    "ProtectedHeader": {
      "type": "object",
      "properties": {
        "alg": {
          "enum": [
            "EdDSA",
            "ES256"
          ]
        },
        "kid": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "typ": {
          "enum": [
            "corral-host+jws",
            "corral-client+jws"
          ]
        }
      },
      "required": [
        "alg",
        "kid",
        "typ"
      ],
      "additionalProperties": false
    },
    "PairQR": {
      "type": "object",
      "properties": {
        "v": {
          "const": 2
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "display_name": {
          "type": "string",
          "maxLength": 80
        },
        "host_key": {
          "$ref": "#/$defs/PublicKey"
        },
        "tls_spki_sha256": {
          "type": "array",
          "items": {
            "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hash256"
          },
          "maxItems": 4,
          "minItems": 1,
          "uniqueItems": true
        },
        "pair_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "pair_secret": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "issued_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "candidates": {
          "type": "array",
          "items": {
            "$ref": "https://corral.dev/contracts/v1/router.schema.json#/$defs/Candidate"
          },
          "maxItems": 16,
          "minItems": 0
        }
      },
      "required": [
        "v",
        "host_id",
        "display_name",
        "host_key",
        "tls_spki_sha256",
        "pair_id",
        "pair_secret",
        "issued_at",
        "expires_at",
        "candidates"
      ],
      "additionalProperties": false
    },
    "ChallengeRequest": {
      "type": "object",
      "properties": {
        "purpose": {
          "enum": [
            "pair",
            "auth"
          ]
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "client_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "client_key": {
          "$ref": "#/$defs/PublicKey"
        },
        "client_nonce": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "pair_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "candidate_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "purpose",
        "host_id",
        "client_id",
        "client_key",
        "client_nonce",
        "pair_id",
        "candidate_id"
      ],
      "additionalProperties": false
    },
    "ChallengeClaims": {
      "type": "object",
      "properties": {
        "purpose": {
          "enum": [
            "pair",
            "auth"
          ]
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "client_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "client_key_thumbprint": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "client_nonce": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "server_nonce": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "challenge_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "pair_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "candidate_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "tls_spki_sha256": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hash256"
        },
        "issued_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "purpose",
        "host_id",
        "client_id",
        "client_key_thumbprint",
        "client_nonce",
        "server_nonce",
        "challenge_id",
        "pair_id",
        "candidate_id",
        "tls_spki_sha256",
        "issued_at",
        "expires_at"
      ],
      "additionalProperties": false
    },
    "ChallengeResponse": {
      "type": "object",
      "properties": {
        "challenge": {
          "$ref": "#/$defs/JWS"
        }
      },
      "required": [
        "challenge"
      ],
      "additionalProperties": false
    },
    "CompleteRequest": {
      "type": "object",
      "properties": {
        "challenge": {
          "$ref": "#/$defs/JWS"
        },
        "client_proof": {
          "$ref": "#/$defs/JWS"
        },
        "pair_hmac": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "challenge",
        "client_proof",
        "pair_hmac"
      ],
      "additionalProperties": false
    },
    "AuthResult": {
      "type": "object",
      "properties": {
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "client_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_token": {
          "type": "string",
          "maxLength": 256,
          "pattern": "^[A-Za-z0-9_-]{43,256}$"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "granted_scopes": {
          "type": "array",
          "items": {
            "enum": [
              "read",
              "input",
              "manage",
              "approve",
              "notify"
            ]
          },
          "maxItems": 5,
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "host_id",
        "client_id",
        "session_token",
        "expires_at",
        "granted_scopes"
      ],
      "additionalProperties": false
    },
    "RotationClaims": {
      "type": "object",
      "properties": {
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "old_key_thumbprint": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "new_key": {
          "$ref": "#/$defs/PublicKey"
        },
        "tls_spki_sha256": {
          "type": "array",
          "items": {
            "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hash256"
          },
          "maxItems": 4,
          "minItems": 1,
          "uniqueItems": true
        },
        "generation": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "not_before": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "host_id",
        "old_key_thumbprint",
        "new_key",
        "tls_spki_sha256",
        "generation",
        "not_before"
      ],
      "additionalProperties": false
    },
    "RotationRecord": {
      "type": "object",
      "properties": {
        "claims": {
          "$ref": "#/$defs/RotationClaims"
        },
        "old_key_proof": {
          "$ref": "#/$defs/JWS"
        }
      },
      "required": [
        "claims",
        "old_key_proof"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/PublicKey"
    },
    {
      "$ref": "#/$defs/JWS"
    },
    {
      "$ref": "#/$defs/ProtectedHeader"
    },
    {
      "$ref": "#/$defs/PairQR"
    },
    {
      "$ref": "#/$defs/ChallengeRequest"
    },
    {
      "$ref": "#/$defs/ChallengeClaims"
    },
    {
      "$ref": "#/$defs/ChallengeResponse"
    },
    {
      "$ref": "#/$defs/CompleteRequest"
    },
    {
      "$ref": "#/$defs/AuthResult"
    },
    {
      "$ref": "#/$defs/RotationClaims"
    },
    {
      "$ref": "#/$defs/RotationRecord"
    }
  ]
}
```
