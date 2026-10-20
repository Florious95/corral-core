# CTR-03 · 双通道、分帧、心跳、背压与公共类型

> 版本 1.0.0；关联 REQ-02.4/02.5、REQ-03.1/03.5、REQ-04.4、REQ-05.1/05.2/05.5、REQ-06.3、REQ-07.5。完整映射见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-03.1 · 逻辑双通道与能力边界

新 profile 为 `corral_common_v1`，外层 `v` 仍为 1；新增字段/消息只在新 profile 协商后出现，不篡改现有 WS v1 的二进制终端协议。新 profile 一条 WSS `/ws` 传控制与有界实时片段，HTTPS `/v1/` 传历史窗口、快照、完整卡片、文件和大正文。共用同一主机认证/路由，不额外建“每会话一根 WS”。HTTP 与 WS 可并发，不把历史下载排在输入回执前面。

- **每个完整 WS application message 的 UTF-8 JSON 字节数 ≤16384**（16KiB，包含 envelope）。JSON 必须单个对象，重复键、非法 UTF-8、BOM、尾随其他 JSON、非有限数拒绝。WebSocket RFC6455 传输层允许碎片，接收方重组累计字节同样受限，不能以碎片绕过上限。关闭 permessage-deflate，避免解压炸弹及比较口径混淆。
- 不在 WS 放全量历史/导出/图片/大工具结果；超过上限的语义事件转 `event_ref`，大内容转 `Blob`。不能任意把 JSON 截成多条无法独立解析的字符串。终端实时 raw bytes 使用 `terminal_delta.data_b64`，每条解码 ≤8192 字节，终端解析器跨片保留 ANSI/UTF-8 状态；大初始快照仍走 HTTP。
- 所有 UUID 是小写 UUIDv4；64 位序号/版本使用 16 字符小写 Hex，无 JSON uint64 精度损失；时间是 UTC 毫秒 RFC3339。所有 Blob 路径为同主机相对路径，不接受外部重定向。Schema 的字符长度不代替字节预算，编码后再检查总长。
- 前台主机连接共享、每设备/主机最多一个活动写入连接；竞速可短暂建 ≤4 个只读候选，只有获胜 epoch 能写。不同用户客户端可同时连接，不能互相 fence。

### 协商

客户端以短期 Bearer 建 WSS，随机创建 connection_epoch；第一条仅允许 profile_hello。服务器确认认证 client_id 与 payload 一致，并返回 profile_ready，回显同一 connection_epoch、active_epoch事实和能力交集；此时仅只读，首次唯一写者按CTR-02的previous_epoch=null prepare/commit激活；有旧写者的迁移另行协商path_migration_v1。3s 内未完成协商则关闭。`control_plane_v1` 和 `host_identity_v2` 是新 profile 的必需能力，缺一则拒绝新 profile；其他能力独立降级。能力只能在连接新建时变更，不能运行中假设存在。

能力依赖：path_migration_v1→control_plane_v1；conversation_window_v1→control_plane_v1；provider_spi_v1→control_plane_v1；rich_surface_v1→conversation_window_v1；terminal_stream_v2→control_plane_v1；notifications_resume_v1→control_plane_v1；session_management_v1→provider_spi_v1；push_apns_v1/push_fcm_v1/desktop_toast_v1→notifications_resume_v1。后三项仅在本设备平台匹配且实际配置对应系统传输时协商，不以应用内消息冒充。不满足依赖的能力从交集移除，不能发送相应消息。

`id` 每消息唯一；直接回复 `reply_to=请求 id`，异步事件为 null；客户请求 reply_to=null。error 中 request_id 与 reply_to 一致。所有帧的 connection_epoch 必须为本连接的协商值；message id 不是业务幂等 ID。操作使用 operation_id/input_id，重连后仍相同。

## CTR-03.2 · HTTP 大数据与资源完整性

除认证端点外所有 `/v1/` 需 Authorization: Bearer；scope 与资源归属逐项校验。错误统一 `Error` JSON，Content-Type application/json，Cache-Control no-store；成功 JSON 同样 no-store，缓存由私有应用存储管理。HTTP 3xx 不自动跨源跟随，不把 Bearer 转发给其他 origin。CORS 默认不开放；Web 客户端需显式 origin allowlist，不接受任意 Origin。

| HTTP | 请求 | 成功响应 | 边界 |
|---|---|---|---|
| POST `/v1/blobs` | BlobCreateRequest | 201 BlobCreated | 元数据 ≤16KiB；资源上限 64MiB |
| PUT `/v1/uploads/{upload_id}` | 原始文件，Content-Length 精确 | 204 | 对声明大小限流读取，10s 无进度失败，总预算 120s |
| POST `/v1/uploads/{upload_id}/complete` | BlobComplete | 201 Blob | SHA-256/size 一致才提交，否则 422 且清临时对象 |
| GET/HEAD `/v1/blobs/{sha256}` | 无正文 | 200 原始字节及 ETag | Blob 归属必须被当前客户端授权会话引用；知 hash 不获权限 |
| GET `/v1/operations/{operation_id}` | 无正文 | 200 Operation | 3s；权限隔离；未知或过期结果返回 INPUT_UNKNOWN，非“未执行” |

BlobCreateRequest 的 media_type 必须是合法 MIME type，无参数；charset 以内容协议固定 UTF-8。Blob GET 支持单个 HTTP Range（bytes），返回 206 + Content-Range；无效/多范围 416；If-Range 采用强 ETag `"sha256:<hex>"`。完整下载后校验 size/hash，Range 局部不能冒称通过整文件 hash。文本不以 MIME 声称可信，HTML/SVG/脚本默认下载或沙箱呈现。expires_at 是访问凭证/临时引用可刷新边界，不允许因此删除仍被历史引用的持久内容。

每客户端最多 2 个 bulk 请求并发，总上传临时区 128MiB；全局临时文件 1GiB，超出 507，不静默删用户资料。临时上传 TTL 10min；取消/失败清本上传，持久 Blob 按引用计数与明确保留政策回收。大于 64MiB 需用户另行处理，不能拆成无界隐藏上传。普通 JSON HTTP body ≤1MiB；目录/卡片集合转 Blob 时仍遵守各域条数/总字节限制。

## CTR-03.3 · 保活、断开与恢复状态机

前台空闲 25s 才发 heartbeat_ping；有效任意入站帧重置 idle 计时。ping nonce 与单调发出时间回显，10s 无对应 pong 或任何有效业务响应则标 suspect 并进入路由恢复。不能用墙钟算 RTT。移动后台 5s 内取消主机订阅并关闭 WS，不跑固定心跳；后台通知依靠 CTR-08。Desktop 常驻仅用户选择时保持，禁止用 sleep 轮询派生进程。

| 状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Connecting | WSS 已认证 | TLS pin、Bearer 有效 | 发 profile_hello，设 3s timer | Negotiating |
| Negotiating | profile_ready | epoch、host、能力依赖合法 | 分配有界队列，恢复必要订阅 | Open |
| Negotiating | 超时/不支持 | 未开放应用命令 | 可见失败并关闭 | Closed |
| Open | 25s 空闲 | 前台、无在途 ping | 发一个 ping | AwaitPong |
| AwaitPong | pong/有效业务帧 | epoch 正确；pong nonce 匹配或业务有效 | 清 timer | Open |
| AwaitPong | 10s 到 | 无健康证据 | 暂停写入，竞速 | Suspect |
| Open/AwaitPong | 移动后台 | 已保存本地应用游标 | ≤5s 退订/关闭，不终止 Provider | Closed |
| Open | 超大/非法报文 | 协议越界 | 发送可能容纳的 error，1009/1002 关闭 | Closed |
| Open/Suspect | token 到期/撤销 | 服务端鉴权状态变化 | 不接受新操作；重认证或关闭 | Closed |
| Closed | 前台/网络恢复 | 绑定仍有效 | 新 epoch，不自动重放非幂等命令 | Connecting |

没有业务请求可无限等待：收到语法合法命令后 3s 内必须给 applied/not_applied/unknown 或可查询 pending。pending 有总截止时间（普通 30s，上传 120s），超时结果不是自动失败，先查执行账本。

## CTR-03.4 · 背压、保序与可证明的输入

- 每连接待发总字节 ≤256KiB、事件 ≤256；其中 64KiB 保留给认证、错误、input_ack、审批结果和 heartbeat。大数据不占控制队列。调度在**不同逻辑流**间按 urgent:terminal:conversation/notification = 8:4:1 加权轮转，每轮先 urgent 最多8条，再 terminal 最多4条，再 conversation/notification 轮转1条；空队列跳过，不让持续 urgent 饿死数据流。同一 stream 的 seq 严格升序，不因优先级跨越该 stream 的引用事件。
- 每 lane/stream 的 flow_credit 表示本消息**新增**可发字节，单次和未消费累计均 ≤256KiB。若没有足够信用发送下一条，发送方必须等信用，不能把ack_seq当成额外字节额度。按实际编码后的完整消息字节扣减，ack_seq 为接收方已连续持久应用的最高值，不能因收到但未应用就确认。credit 帧 id 在该连接内去重；新连接重新授信，不能跨 epoch 重加旧 credit。
- 初始双方给每订阅 64KiB credit；urgent 回执不扣数据 credit，但仍受保留队列与速率上限约束。零 credit 停该数据 lane，不阻塞输入/心跳。超过 3s 仍无 credit 或缓冲上限前无法保留时，暂停增量并发 stream_gap；丢弃只允许在宣布缺口以后，使用 HTTP 快照/窗口恢复。不能悄悄丢终端字节继续装作连续流。
- input_ack.applied 仅在实际写入目标 tmux/原生通道且可证时返回；不是已排队或网络已发送。tmux 接收不代表 Provider 已理解/模型已执行。部分写入、进程崩溃前后无法证明时返回 unknown，并记录 applied_bytes 的可证下界。
- 服务端先持久记录 operation/input 意图，再进入执行临界区，后持久化结果；不能原子横跨 tmux 与数据库，因此崩溃窗口必须保留 unknown，**不宣称 exactly-once 外部效果**。相同业务 ID+相同摘要返回原结果；同 ID 不同内容 409 REVISION_CONFLICT。非幂等未知结果绝不自动重发。
- 幂等账本保留 24h，按客户端最多 100000 条、全局 1GiB。达到上限先拒绝新动作 STORAGE_FULL，不删除 24h 内尚需去重的记录；24h 后查询不到返回 INPUT_UNKNOWN。已经收到可证结果的客户端也不得复用旧 ID。

## CTR-03.5 · 错误、类型表与兼容断言

Schema 中 Error.code 是封闭枚举；HTTP 状态映射见下表。错误 message 为面向用户的脱敏说明，不能回显 token、绝对路径、原始命令或完整 Provider 日志。`retryable` 只表示可在修正前提/等待后重试，不授权自动重发非幂等动作；outcome 才决定是否可能已产生效果。WS 无 HTTP status，用相同 code/outcome；非应用错误如超大帧可关闭，不能制造一个错误码即宣称已通知到用户。

| code | HTTP |
|---|---:|
| BAD_REQUEST | 400 |
| UNSUPPORTED_VERSION | 400 |
| UNSUPPORTED_CAPABILITY | 422 |
| UNAUTHORIZED | 401 |
| FORBIDDEN | 403 |
| HOST_MISMATCH | 403 |
| KEY_MISMATCH | 403 |
| INVALID_SIGNATURE | 401 |
| CHALLENGE_EXPIRED | 410 |
| CHALLENGE_REPLAY | 409 |
| PAIR_USED | 409 |
| PAIR_EXPIRED | 410 |
| RATE_LIMITED | 429 |
| PATH_UNAVAILABLE | 503 |
| MIGRATION_CONFLICT | 409 |
| STALE_EPOCH | 409 |
| FRAME_TOO_LARGE | 413 |
| BACKPRESSURE | 429 |
| CURSOR_INVALID | 400 |
| STREAM_RESET | 409 |
| HISTORY_GONE | 410 |
| NOT_FOUND | 404 |
| REVISION_CONFLICT | 409 |
| PROVIDER_UNAVAILABLE | 503 |
| PROVIDER_TIMEOUT | 504 |
| UNSUPPORTED_OPERATION | 422 |
| DISCOVERY_BUDGET | 422 |
| APPROVAL_EXPIRED | 410 |
| APPROVAL_RESOLVED | 409 |
| INPUT_UNKNOWN | 409 |
| STORAGE_FULL | 507 |
| RESOURCE_TOO_LARGE | 413 |
| HASH_MISMATCH | 422 |
| INTERNAL | 500 |

| type | payload `$defs` | 方向 |
|---|---|---|
| `profile_hello` | `transport#/$defs/ProfileHello` | C>S |
| `profile_ready` | `transport#/$defs/ProfileReady` | S>C |
| `heartbeat_ping` | `transport#/$defs/Heartbeat` | both |
| `heartbeat_pong` | `transport#/$defs/Heartbeat` | both |
| `flow_credit` | `transport#/$defs/FlowCredit` | both |
| `stream_gap` | `transport#/$defs/StreamGap` | S>C |
| `event_ref` | `transport#/$defs/EventRef` | S>C |
| `error` | `common#/$defs/Error` | S>C |
| `operation_query` | `transport#/$defs/OperationQuery` | C>S |
| `operation_result` | `common#/$defs/Operation` | S>C |
| `path_prepare` | `router#/$defs/PathPrepare` | C>S |
| `path_prepared` | `router#/$defs/PathPrepared` | S>C |
| `path_commit` | `router#/$defs/PathCommit` | C>S |
| `path_committed` | `router#/$defs/PathCommitted` | S>C |
| `window_subscribe` | `paging#/$defs/WindowSubscribe` | C>S |
| `window_ready` | `paging#/$defs/WindowReady` | S>C |
| `window_event` | `paging#/$defs/WindowEvent` | S>C |
| `window_unsubscribe` | `paging#/$defs/WindowUnsubscribe` | C>S |
| `provider_command` | `provider#/$defs/ProviderCommand` | C>S |
| `provider_state` | `provider#/$defs/ProviderState` | S>C |
| `session_changed` | `provider#/$defs/SessionChanged` | S>C |
| `terminal_subscribe` | `terminal#/$defs/TerminalSubscribe` | C>S |
| `terminal_ready` | `terminal#/$defs/TerminalReady` | S>C |
| `terminal_delta` | `terminal#/$defs/TerminalDelta` | S>C |
| `terminal_input` | `terminal#/$defs/TerminalInput` | C>S |
| `input_ack` | `terminal#/$defs/InputAck` | S>C |
| `terminal_resize` | `terminal#/$defs/TerminalResize` | C>S |
| `terminal_unsubscribe` | `terminal#/$defs/TerminalUnsubscribe` | C>S |
| `presence_update` | `terminal#/$defs/Presence` | S>C |
| `notification` | `notification#/$defs/Notification` | S>C |
| `notification_hint` | `notification#/$defs/NotificationHint` | S>C |
| `resume_request` | `notification#/$defs/ResumeRequest` | C>S |
| `resume_ready` | `notification#/$defs/ResumeReady` | S>C |
| `delivery_receipt` | `notification#/$defs/DeliveryReceipt` | C>S |

未协商能力不得发送其类型；客户端收到未知 type 时返回/展示 UNSUPPORTED_CAPABILITY 并终止相关订阅，不猜测解析。新 profile 的未知字段拒绝（Schema additionalProperties=false）；扩展需新能力/新 schema 版本。**旧 v1 原有“忽略未知字段”规则不变**，不能给 legacy 消息套新 strict validator。未知卡片由 CTR-06 降级，不等于未知控制类型可以执行。

## 完整 JSON Schema

下列三个 schema 均为完整正本，外部 `$ref` 均可在本目录离线解析。wire 是所有 WS 消息的判别式，不可仅校验 envelope 而跳过 payload。Semantic assertions（字节数、状态/游标、签名与资源授权）必须在 schema 后执行。

### common.schema.json

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/common.schema.json",
  "title": "Corral common v1: common",
  "$defs": {
    "HostID": {
      "type": "string",
      "maxLength": 26,
      "pattern": "^[A-Z2-7]{25}[AEIMQUY4]$"
    },
    "UUID": {
      "type": "string",
      "maxLength": 36,
      "pattern": "^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
    },
    "Hex64": {
      "type": "string",
      "maxLength": 16,
      "pattern": "^[0-9a-f]{16}$"
    },
    "Hash256": {
      "type": "string",
      "maxLength": 64,
      "pattern": "^[0-9a-f]{64}$"
    },
    "B64URL32": {
      "type": "string",
      "maxLength": 43,
      "pattern": "^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$"
    },
    "Timestamp": {
      "type": "string",
      "maxLength": 24,
      "format": "date-time",
      "pattern": "^\\d{4}-\\d\\d-\\d\\dT\\d\\d:\\d\\d:\\d\\d\\.\\d{3}Z$"
    },
    "OpaqueID": {
      "type": "string",
      "maxLength": 255,
      "pattern": "^[A-Za-z0-9._~-]{1,255}$"
    },
    "Cursor": {
      "type": "object",
      "properties": {
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        }
      },
      "required": [
        "stream_id",
        "seq"
      ],
      "additionalProperties": false
    },
    "Blob": {
      "type": "object",
      "properties": {
        "path": {
          "type": "string",
          "maxLength": 74,
          "pattern": "^/v1/blobs/[0-9a-f]{64}$"
        },
        "size": {
          "type": "integer",
          "minimum": 0,
          "maximum": 67108864
        },
        "sha256": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hash256"
        },
        "media_type": {
          "type": "string",
          "maxLength": 127,
          "pattern": "^[a-z0-9!#$&^_.+-]+/[a-z0-9!#$&^_.+-]+$"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "path",
        "size",
        "sha256",
        "media_type",
        "expires_at"
      ],
      "additionalProperties": false
    },
    "Error": {
      "type": "object",
      "properties": {
        "code": {
          "enum": [
            "BAD_REQUEST",
            "UNSUPPORTED_VERSION",
            "UNSUPPORTED_CAPABILITY",
            "UNAUTHORIZED",
            "FORBIDDEN",
            "HOST_MISMATCH",
            "KEY_MISMATCH",
            "INVALID_SIGNATURE",
            "CHALLENGE_EXPIRED",
            "CHALLENGE_REPLAY",
            "PAIR_USED",
            "PAIR_EXPIRED",
            "RATE_LIMITED",
            "PATH_UNAVAILABLE",
            "MIGRATION_CONFLICT",
            "STALE_EPOCH",
            "FRAME_TOO_LARGE",
            "BACKPRESSURE",
            "CURSOR_INVALID",
            "STREAM_RESET",
            "HISTORY_GONE",
            "NOT_FOUND",
            "REVISION_CONFLICT",
            "PROVIDER_UNAVAILABLE",
            "PROVIDER_TIMEOUT",
            "UNSUPPORTED_OPERATION",
            "DISCOVERY_BUDGET",
            "APPROVAL_EXPIRED",
            "APPROVAL_RESOLVED",
            "INPUT_UNKNOWN",
            "STORAGE_FULL",
            "RESOURCE_TOO_LARGE",
            "HASH_MISMATCH",
            "INTERNAL"
          ]
        },
        "message": {
          "type": "string",
          "maxLength": 512
        },
        "request_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "retryable": {
          "type": "boolean"
        },
        "retry_after_ms": {
          "type": "integer",
          "minimum": 0,
          "maximum": 60000
        },
        "outcome": {
          "enum": [
            "not_applied",
            "applied",
            "unknown",
            "not_applicable"
          ]
        }
      },
      "required": [
        "code",
        "message",
        "request_id",
        "retryable",
        "retry_after_ms",
        "outcome"
      ],
      "additionalProperties": false
    },
    "Operation": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "state": {
          "enum": [
            "pending",
            "applied",
            "not_applied",
            "unknown"
          ]
        },
        "result_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "error": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Error"
            },
            {
              "type": "null"
            }
          ]
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "operation_id",
        "state",
        "result_resource",
        "error",
        "expires_at"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/HostID"
    },
    {
      "$ref": "#/$defs/UUID"
    },
    {
      "$ref": "#/$defs/Hex64"
    },
    {
      "$ref": "#/$defs/Hash256"
    },
    {
      "$ref": "#/$defs/B64URL32"
    },
    {
      "$ref": "#/$defs/Timestamp"
    },
    {
      "$ref": "#/$defs/OpaqueID"
    },
    {
      "$ref": "#/$defs/Cursor"
    },
    {
      "$ref": "#/$defs/Blob"
    },
    {
      "$ref": "#/$defs/Error"
    },
    {
      "$ref": "#/$defs/Operation"
    }
  ]
}
```

### transport.schema.json

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/transport.schema.json",
  "title": "Corral common v1: transport",
  "$defs": {
    "ProfileHello": {
      "type": "object",
      "properties": {
        "profile": {
          "const": "corral_common_v1"
        },
        "client_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "platform": {
          "enum": [
            "android",
            "ios",
            "desktop"
          ]
        },
        "capabilities": {
          "type": "array",
          "items": {
            "enum": [
              "control_plane_v1",
              "host_identity_v2",
              "path_migration_v1",
              "conversation_window_v1",
              "provider_spi_v1",
              "rich_surface_v1",
              "terminal_stream_v2",
              "notifications_resume_v1",
              "session_management_v1",
              "push_apns_v1",
              "push_fcm_v1",
              "desktop_toast_v1"
            ]
          },
          "maxItems": 12,
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "profile",
        "client_id",
        "platform",
        "capabilities"
      ],
      "additionalProperties": false
    },
    "ProfileReady": {
      "type": "object",
      "properties": {
        "profile": {
          "const": "corral_common_v1"
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
        },
        "active_epoch": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "capabilities": {
          "type": "array",
          "items": {
            "enum": [
              "control_plane_v1",
              "host_identity_v2",
              "path_migration_v1",
              "conversation_window_v1",
              "provider_spi_v1",
              "rich_surface_v1",
              "terminal_stream_v2",
              "notifications_resume_v1",
              "session_management_v1",
              "push_apns_v1",
              "push_fcm_v1",
              "desktop_toast_v1"
            ]
          },
          "maxItems": 12,
          "minItems": 1,
          "uniqueItems": true
        },
        "max_message_bytes": {
          "const": 16384
        },
        "server_time": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "profile",
        "host_id",
        "active_epoch",
        "capabilities",
        "max_message_bytes",
        "server_time"
      ],
      "additionalProperties": false
    },
    "Heartbeat": {
      "type": "object",
      "properties": {
        "nonce": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "sent_monotonic_ms": {
          "type": "integer",
          "minimum": 0,
          "maximum": 9007199254740991
        }
      },
      "required": [
        "nonce",
        "sent_monotonic_ms"
      ],
      "additionalProperties": false
    },
    "FlowCredit": {
      "type": "object",
      "properties": {
        "lane": {
          "enum": [
            "terminal",
            "conversation",
            "notification"
          ]
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "grant_bytes": {
          "type": "integer",
          "minimum": 0,
          "maximum": 262144
        },
        "ack_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        }
      },
      "required": [
        "lane",
        "stream_id",
        "grant_bytes",
        "ack_seq"
      ],
      "additionalProperties": false
    },
    "StreamGap": {
      "type": "object",
      "properties": {
        "lane": {
          "enum": [
            "terminal",
            "conversation",
            "notification"
          ]
        },
        "session_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "last_contiguous_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "reason": {
          "enum": [
            "overflow",
            "compacted",
            "epoch_changed"
          ]
        },
        "recovery": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
        }
      },
      "required": [
        "lane",
        "session_id",
        "stream_id",
        "last_contiguous_seq",
        "reason",
        "recovery"
      ],
      "additionalProperties": false
    },
    "EventRef": {
      "type": "object",
      "properties": {
        "lane": {
          "enum": [
            "conversation",
            "notification"
          ]
        },
        "session_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "event": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
        }
      },
      "required": [
        "lane",
        "session_id",
        "stream_id",
        "seq",
        "event"
      ],
      "additionalProperties": false
    },
    "OperationQuery": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "operation_id"
      ],
      "additionalProperties": false
    },
    "BlobCreateRequest": {
      "type": "object",
      "properties": {
        "size": {
          "type": "integer",
          "minimum": 0,
          "maximum": 67108864
        },
        "sha256": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hash256"
        },
        "media_type": {
          "type": "string",
          "maxLength": 127,
          "pattern": "^[a-z0-9!#$&^_.+-]+/[a-z0-9!#$&^_.+-]+$"
        }
      },
      "required": [
        "size",
        "sha256",
        "media_type"
      ],
      "additionalProperties": false
    },
    "BlobCreated": {
      "type": "object",
      "properties": {
        "upload_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "put_path": {
          "type": "string",
          "maxLength": 48,
          "pattern": "^/v1/uploads/[0-9a-f-]{36}$"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "upload_id",
        "put_path",
        "expires_at"
      ],
      "additionalProperties": false
    },
    "BlobComplete": {
      "type": "object",
      "properties": {
        "upload_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "upload_id"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/ProfileHello"
    },
    {
      "$ref": "#/$defs/ProfileReady"
    },
    {
      "$ref": "#/$defs/Heartbeat"
    },
    {
      "$ref": "#/$defs/FlowCredit"
    },
    {
      "$ref": "#/$defs/StreamGap"
    },
    {
      "$ref": "#/$defs/EventRef"
    },
    {
      "$ref": "#/$defs/OperationQuery"
    },
    {
      "$ref": "#/$defs/BlobCreateRequest"
    },
    {
      "$ref": "#/$defs/BlobCreated"
    },
    {
      "$ref": "#/$defs/BlobComplete"
    }
  ]
}
```

### wire.schema.json

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/wire.schema.json",
  "title": "Corral common v1 WebSocket message",
  "type": "object",
  "properties": {
    "v": {
      "const": 1
    },
    "type": {
      "enum": [
        "profile_hello",
        "profile_ready",
        "heartbeat_ping",
        "heartbeat_pong",
        "flow_credit",
        "stream_gap",
        "event_ref",
        "error",
        "operation_query",
        "operation_result",
        "path_prepare",
        "path_prepared",
        "path_commit",
        "path_committed",
        "window_subscribe",
        "window_ready",
        "window_event",
        "window_unsubscribe",
        "provider_command",
        "provider_state",
        "session_changed",
        "terminal_subscribe",
        "terminal_ready",
        "terminal_delta",
        "terminal_input",
        "input_ack",
        "terminal_resize",
        "terminal_unsubscribe",
        "presence_update",
        "notification",
        "notification_hint",
        "resume_request",
        "resume_ready",
        "delivery_receipt"
      ]
    },
    "id": {
      "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
    },
    "reply_to": {
      "anyOf": [
        {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        {
          "type": "null"
        }
      ]
    },
    "connection_epoch": {
      "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
    },
    "payload": {
      "type": "object"
    }
  },
  "required": [
    "v",
    "type",
    "id",
    "reply_to",
    "connection_epoch",
    "payload"
  ],
  "additionalProperties": false,
  "allOf": [
    {
      "if": {
        "properties": {
          "type": {
            "const": "profile_hello"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/ProfileHello"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "profile_ready"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/ProfileReady"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "heartbeat_ping"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/Heartbeat"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "heartbeat_pong"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/Heartbeat"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "flow_credit"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/FlowCredit"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "stream_gap"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/StreamGap"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "event_ref"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/EventRef"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "error"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Error"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "operation_query"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/transport.schema.json#/$defs/OperationQuery"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "operation_result"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Operation"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "path_prepare"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/router.schema.json#/$defs/PathPrepare"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "path_prepared"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/router.schema.json#/$defs/PathPrepared"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "path_commit"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/router.schema.json#/$defs/PathCommit"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "path_committed"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/router.schema.json#/$defs/PathCommitted"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "window_subscribe"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/paging.schema.json#/$defs/WindowSubscribe"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "window_ready"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/paging.schema.json#/$defs/WindowReady"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "window_event"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/paging.schema.json#/$defs/WindowEvent"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "window_unsubscribe"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/paging.schema.json#/$defs/WindowUnsubscribe"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "provider_command"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/provider.schema.json#/$defs/ProviderCommand"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "provider_state"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/provider.schema.json#/$defs/ProviderState"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "session_changed"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/provider.schema.json#/$defs/SessionChanged"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_subscribe"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalSubscribe"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_ready"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalReady"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_delta"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalDelta"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_input"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalInput"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "input_ack"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/InputAck"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_resize"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalResize"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "terminal_unsubscribe"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/TerminalUnsubscribe"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "presence_update"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/terminal.schema.json#/$defs/Presence"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "notification"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/notification.schema.json#/$defs/Notification"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "notification_hint"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/notification.schema.json#/$defs/NotificationHint"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "resume_request"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/notification.schema.json#/$defs/ResumeRequest"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "resume_ready"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/notification.schema.json#/$defs/ResumeReady"
          }
        }
      }
    },
    {
      "if": {
        "properties": {
          "type": {
            "const": "delivery_receipt"
          }
        }
      },
      "then": {
        "properties": {
          "payload": {
            "$ref": "https://corral.dev/contracts/v1/notification.schema.json#/$defs/DeliveryReceipt"
          }
        }
      }
    }
  ]
}
```
