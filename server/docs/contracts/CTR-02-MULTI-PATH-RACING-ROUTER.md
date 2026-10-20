# CTR-02 · 多路径竞速、健康与无缝迁移

> 版本 1.0.0；关联 REQ-01.1/01.3、REQ-02.1～02.5、REQ-05.1。设计目标，不代表现有实现。反向追踪见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-02.1 · 候选池与可信路径

每个 `host_id` 独立维护最多 16 个 `Candidate`。`origin` 仅为 HTTPS authority（可带末尾 `/`），不得有 userinfo、query、fragment 或业务 path；端口 1..65535，拒绝未指定地址、广播、多播、非测试模式下的 loopback。IPv6 必须方括号，link-local 必须提供对应本机接口 `scope_id`；接口索引仅本机有效，不从另一设备照搬。相同 `(host_id, kind, normalized origin, scope_id, relay route)` 去重；候选 ID 稳定至被替换，不由每次广播重新随机生成。

发现来源：LAN DNS-SD `_agentmirror._tcp` TXT 只给 `host_id/v/port` 和地址提示；Tailscale API 提供授权 peer 可达地址；QR 提供 bootstrap；已认证主机返回签名 `CandidateSet`。未认证广播、tailnet 名称或缓存都不是身份。`CandidateSet.proof` 的 JWS payload 必须为与外层 host_id/generation/candidates 一致的 `CandidateClaims`，用已钉扎主机钥验证。过期候选不发起新连接，但过期/TTL/serviceLost 不关闭健康活动连接。

- 默认候选 TTL 120s；上限 10min；客户端按本地接收单调时钟限制 TTL，并结合签名时间信息/到期 UTC 校验。来源移除只移除该来源的引用，其余来源仍保留。
- 地址归一化：DNS 小写且 IDNA A-label、去末尾点、IPv6 RFC5952、显式默认端口 443 归一；不把不同域名解析到同 IP 当作同一身份。持久缓存最多每主机 16 条、256 台主机，LRU 淘汰只影响候选，不删除绑定。
- relay 候选的 `relay` 必须非 null；其他 kind 必须 null。Relay `proxy_origin/route_id` 仅用于建立透明字节隧道（CONNECT 或 WebSocket tunnel，由部署适配器选择并事先声明）；建立后仍运行主机钉扎的**内层 TLS**。中继域的认证独立，不将主机 Bearer 交给代理，不允许 TLS 在中继终止。未部署透明 Relay 适配器时不发布 relay 候选。

## CTR-02.2 · Happy Eyeballs 的确定性竞速

算法以“得到正确主机、已认证并完成 profile_ready 的连接”为成功，不以 TCP connect、HTTP 200 或名称相同为成功。活动健康路径永远不进入抢占竞速。

1. 同代候选按层级 `LAN=0 / Tailscale=1 / Relay=2`；层内先已认证成功且未过期的最近路径，再按最近 RTT 升序（未知排后），最终按 candidate_id 字典序。每层 IPv6/IPv4 交错，从上次成功地址族开始，无历史则 IPv6；DNS A/AAAA 并发查询，不等 AAAA 超时才启动 IPv4。
2. 相对于本轮开始，LAN 第一条在 0ms、Tailscale 在 50ms、Relay 在 150ms 可启动；无该层候选直接略过，不能为不存在的 LAN 增加等待。层内下一候选间隔 50ms；某尝试提前失败可立即补同层下一候选。
3. 全局最多 4 个在途、每层最多 2 个；到期候选按 `(计划启动时刻, 层级, 层内序号)` 补空位，不能因低优先级占满而永久饿死高优先级。单候选从启动起总预算 2500ms，本轮总预算 5s；DNS 也计入预算。
4. **第一个认证可用者立即胜出**，不额外等待“首选 LAN”。若同一次事件循环批次有多个成功，按 LAN > Tailscale > Relay、认证往返耗时、candidate_id 排序。层级是启动优先/同批裁决，不是用慢 LAN 抢占更快的可用路径。此定义消除了“严格优先”与“极速竞速”的矛盾。
5. 获胜后取消并关闭其余连接、撤销多余订阅，不终止主机 Provider；失败只淘汰该次候选。竞速代次每次网络变化/取消递增，旧代结果只清理不能获胜。一个客户端/主机只允许一个活动写入 epoch。
6. 可复用未过期短期认证减少 RTT；新候选仍先校验主机 TLS pin。未授权候选绝不参与提交输入。全部失败后本轮结束；后台重试间隔 1/2/4/8/16/30s，上限 30s，乘 `[0.8,1.2]` CSPRNG 抖动；网络可用事件可立刻触发一轮，但去重至 1s 最多一轮。

本次 LAN 优先来自本轮明确任务，取代旧需求 101 的 TS 优先；不抢占健康连接和全不可达静默保持不变。

## CTR-02.3 · 健康探测与路由状态机

健康证据是已认证连接的任意有效入站帧/heartbeat pong；DNS 存在、tailnet 在线图标不算应用层健康。心跳预算按 CTR-03，OS 已报告 link-down/ECONNRESET 可立即失效；有有效普通流量时不额外发 probe。

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Offline | 网络可用/用户打开 | 有候选、无同代竞速 | 启动有界竞速 | Racing |
| Racing | profile_ready | 身份/能力/代次匹配，active_epoch=null | 选唯一赢家、关闭败者，发previous_epoch=null的prepare/commit | Activating |
| Activating | path_committed | migration_id/epoch对应，CAS成功 | 开放本连接写入 | Active |
| Activating | 激活冲突/3s超时 | 未确认活动写者 | 只查结果，不写；必要时新一轮握手取新active_epoch | Racing |
| Racing | 本轮 5s 到/全失败 | 没有合法赢家 | 记录逐候选失败，工作区空且不弹探索错误 | Offline |
| Active | 新候选/首选恢复 | 当前路径健康 | 只更新候选，不换连接 | Active |
| Active | 心跳到期 | 按 CTR-03 确认无响应 | 暂停新输入，开始替代路径竞速 | Suspect |
| Active | 明确断路/接口失效 | 活动路径确已不可用 | 同上，保留本地内容与草稿 | Racing |
| Suspect | 原连接有效回复 | 未提交迁移 | 取消竞速，恢复写入 | Active |
| Suspect/Racing | 替代路径 ready | active_epoch非null且具有迁移能力 | 对新连接 prepare，旧连接冻结新写入 | Migrating |
| Suspect/Racing | 替代路径 ready | active_epoch非null且无迁移能力 | 关闭旧连接并确认写者清空，新握手后以null激活；不重放未知输入 | Activating |
| Migrating | commit 成功 | 服务端 CAS 成功 | 激活新 epoch、关闭旧连接、恢复所需订阅 | Active |
| Migrating | prepare失败/超时 | 旧连接健康、服务端已确认commit未发生且旧epoch仍活动 | 取消本次prepare，恢复旧写者 | Active |
| Migrating | commit超时/旧路径失效 | 未能确认活动epoch或旧路径不再健康 | 保持写入暂停，只查migration_id结果/新握手，不盲回旧连接 | Racing |
| 任意 | 用户解绑/退出目标 | 已取消所有代次 | 关闭本主机连接/定时器，保留运行任务 | Offline |

探索失败静默与主动操作失败可见分开：后台不可达不发横幅；用户输入/配对/打开操作按 CTR-03 返回 timeout/unknown，不能用“静默”吞掉动作。日志记录每次比较的 RTT、超时预算、代次和选择原因；不记录凭据。

## CTR-02.4 · Make-before-break 与写者 fencing

`path_prepare/path_prepared/path_commit/path_committed` 是 CTR-03 wire 消息，先在新连接完成认证。所有 profile_ready 连接起初仅可读，不能凭握手先后自动抢写者。首次连接或旧连接已彻底关闭、服务端当前无活动写者时，previous_epoch=null，以相同 prepare/commit 激活唯一赢家；这一路径是 control_plane_v1 的必需机制。previous_epoch 非 null 的 make-before-break 迁移额外要求 path_migration_v1。profile_ready.active_epoch 提供同一 host/client 当前写者事实，其他客户端连接不受影响。新路径 prepare 后可预取窗口，但不可写终端、发送 Provider 命令或审批。最多一个 prepare，ticket 32 随机字节，TTL 3s、单次使用，绑定 migration_id、old/new epoch 和 client_id。

1. 客户端冻结新的非幂等输入，保留最多 32 个未决 input_id，列出每条逻辑流的已连续持久化游标。不能带超过本地已经应用的游标。
2. 服务端返回这些 input_id 的真实状态。持久化 `applied/not_applied` 可断言；跨崩溃无法证明的返回 `unknown`，绝不把没有查询到当作未执行。
3. commit 使用 `previous_epoch`（包含 null）CAS 本客户端/主机活动写者；事务原子消费 ticket 并 fence 旧 epoch。之后旧 epoch 的新输入返回 STALE_EPOCH，排队但未执行的输入也须在执行点检查 fence。
4. 先在 commit 前已进入执行临界区的操作必须完成结果写回再提交新写者，或记录 unknown；不能把“旧 WS 断开”当作已撤回主机输入。input_id 和 operation_id 的幂等账本跨 epoch 共享。
5. 服务端回 path_committed 后，客户端才开放新写入，按 CTR-08 对账恢复。未确认输入只查询，不自动重发；只有明确 not_applied 且用户仍希望发送时可重新提交同一 id。unknown 要用户决定，提示可能已经执行。
6. commit 回包丢失时 GET `/v1/operations/{migration_id}` 查询；commit 的 operation_id 就是 migration_id。服务端对同 migration_id 的重复 commit 返回同一结果，不能再次换代。无迁移能力时降级为先断旧连接、等服务端清其写者、认证、previous_epoch=null激活及重订阅，保留未知输入保护，不能冒称无缝。连接关闭清 active_epoch 时须在同一执行锁内 fence 旧连接，未决执行仍按操作账本对账，不把断开当撤销输入。

## CTR-02.5 · 限制、错误与验收断言

- 池 ≤16、并发 ≤4、单次搜索 ≤5s、prepare ≤3s；连接失败不能创建 Provider、改名、重排或删主机。无尾部孤儿连接/线程/定时器。
- `PATH_UNAVAILABLE` 可自动限频重试；`HOST_MISMATCH/KEY_MISMATCH/INVALID_SIGNATURE` 禁止降级；`MIGRATION_CONFLICT/STALE_EPOCH` 先对账，不能抢写。
- 幂等结果保留 24h，容量/拒绝策略见 CTR-03；到期不可知返回 INPUT_UNKNOWN，不推断未执行。
- 必须覆盖：先快后慢、同批成功、IPv6 黑洞、过期源、旧代晚到、迁移期间输入回执丢失、提交回包丢失、全离线与恢复。每个断言对应矩阵的 NET 场景。

## 完整 JSON Schema

[router.schema.json](schemas/router.schema.json)；HTTP CandidateSet 与解码签名 Claims 均须验证，不用根 anyOf 猜报文类型。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/router.schema.json",
  "title": "Corral common v1: router",
  "$defs": {
    "Candidate": {
      "type": "object",
      "properties": {
        "candidate_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "kind": {
          "enum": [
            "lan",
            "tailscale",
            "relay"
          ]
        },
        "origin": {
          "type": "string",
          "maxLength": 512,
          "format": "uri",
          "pattern": "^https://[^/@?#]+/?$"
        },
        "source": {
          "enum": [
            "mdns",
            "tailnet",
            "qr",
            "authenticated",
            "cache"
          ]
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "scope_id": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 32,
              "pattern": "^[A-Za-z0-9_.-]+$"
            },
            {
              "type": "null"
            }
          ]
        },
        "relay": {
          "anyOf": [
            {
              "type": "object",
              "properties": {
                "proxy_origin": {
                  "type": "string",
                  "maxLength": 512,
                  "format": "uri",
                  "pattern": "^https://[^/@?#]+/?$"
                },
                "route_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
                }
              },
              "required": [
                "proxy_origin",
                "route_id"
              ],
              "additionalProperties": false
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "candidate_id",
        "host_id",
        "kind",
        "origin",
        "source",
        "expires_at",
        "scope_id",
        "relay"
      ],
      "additionalProperties": false
    },
    "CandidateSet": {
      "type": "object",
      "properties": {
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "generation": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "candidates": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/Candidate"
          },
          "maxItems": 16,
          "minItems": 0
        },
        "proof": {
          "$ref": "https://corral.dev/contracts/v1/identity.schema.json#/$defs/JWS"
        }
      },
      "required": [
        "host_id",
        "generation",
        "candidates",
        "proof"
      ],
      "additionalProperties": false
    },
    "CandidateClaims": {
      "type": "object",
      "properties": {
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "generation": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "candidates": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/Candidate"
          },
          "maxItems": 16,
          "minItems": 0
        }
      },
      "required": [
        "host_id",
        "generation",
        "candidates"
      ],
      "additionalProperties": false
    },
    "PathPrepare": {
      "type": "object",
      "properties": {
        "migration_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "previous_epoch": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "cursors": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "session_id": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
              },
              "lane": {
                "enum": [
                  "terminal",
                  "conversation",
                  "notification"
                ]
              },
              "cursor": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
              }
            },
            "required": [
              "session_id",
              "lane",
              "cursor"
            ],
            "additionalProperties": false
          },
          "maxItems": 32,
          "minItems": 0
        },
        "pending_input_ids": {
          "type": "array",
          "items": {
            "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
          },
          "maxItems": 32,
          "minItems": 0,
          "uniqueItems": true
        }
      },
      "required": [
        "migration_id",
        "previous_epoch",
        "cursors",
        "pending_input_ids"
      ],
      "additionalProperties": false
    },
    "PathPrepared": {
      "type": "object",
      "properties": {
        "migration_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "ticket": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "inputs": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "input_id": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
              },
              "status": {
                "enum": [
                  "applied",
                  "not_applied",
                  "unknown"
                ]
              }
            },
            "required": [
              "input_id",
              "status"
            ],
            "additionalProperties": false
          },
          "maxItems": 32,
          "minItems": 0
        }
      },
      "required": [
        "migration_id",
        "ticket",
        "expires_at",
        "inputs"
      ],
      "additionalProperties": false
    },
    "PathCommit": {
      "type": "object",
      "properties": {
        "migration_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "ticket": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/B64URL32"
        },
        "previous_epoch": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "migration_id",
        "ticket",
        "previous_epoch"
      ],
      "additionalProperties": false
    },
    "PathCommitted": {
      "type": "object",
      "properties": {
        "migration_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "active_epoch": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "migration_id",
        "active_epoch"
      ],
      "additionalProperties": false
    },
    "PathHealth": {
      "type": "object",
      "properties": {
        "candidate_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "rtt_ms": {
          "type": "integer",
          "minimum": 0,
          "maximum": 60000
        },
        "consecutive_misses": {
          "type": "integer",
          "minimum": 0,
          "maximum": 3
        },
        "state": {
          "enum": [
            "healthy",
            "suspect",
            "unavailable"
          ]
        }
      },
      "required": [
        "candidate_id",
        "rtt_ms",
        "consecutive_misses",
        "state"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/Candidate"
    },
    {
      "$ref": "#/$defs/CandidateSet"
    },
    {
      "$ref": "#/$defs/CandidateClaims"
    },
    {
      "$ref": "#/$defs/PathPrepare"
    },
    {
      "$ref": "#/$defs/PathPrepared"
    },
    {
      "$ref": "#/$defs/PathCommit"
    },
    {
      "$ref": "#/$defs/PathCommitted"
    },
    {
      "$ref": "#/$defs/PathHealth"
    }
  ]
}
```
