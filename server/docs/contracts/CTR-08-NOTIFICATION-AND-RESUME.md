# CTR-08 · 跨平台通知、DeepLink 与 Epoch 恢复对账

> 版本 1.0.0；关联 REQ-01.5、REQ-02.3、REQ-03.4、REQ-06.1～06.5、REQ-07.2/07.4。能力 notifications_resume_v1，与现有 notifications_v1 分离。反向映射见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-08.1 · 事件身份、路由与幂等

Notification 为持久事实；notification_id 在主机上全局唯一，重送不变。通知 stream_id 独立于每会话对话/终端 stream；seq 为固定宽度 Hex64，不能拿旧 notifications_v1 十进制 seq 原样比较。host_id 为真实持久 Base32，session_id 为稳定会话身份；instance_id 指事件发生时运行实例，目标非会话时两者均 null。title/body 是通知可披露的安全摘要，不塞全文、主机路径、配对秘密或 raw commands。

服务端先事务持久化 Notification，再发布 WS notification 和送 push；同 Provider 原事件 id 去重，不能靠相同 title/time 猜重复。默认所有已登记且有通知权限的设备可收同一事件；同一设备 notification_id 只展示一次。用户正在前台观看同 session 时只更新应用内状态，不弹系统横幅；其他会话可展示。多端“只通知一台”不具原子保证，不默默发明 leader 设备租约。

通知投影默认保留30天或10000条（先到者），清理后 retained_from_seq 显示边界；通知已读与会话内容历史保留分开。读取投影不会停止任务、执行审批或删除通知；read 为每 client/device 的单调状态，同设备重复请求幂等，可同步“用户已在另一端读过”作为事实，但不能因此删除仍未到达设备的事件。

## CTR-08.2 · 系统传输、载荷与后台经济

| HTTP | 请求 `$defs` | 成功 | 规则 |
|---|---|---|---|
| PUT `/v1/devices/{device_id}` | DeviceRegistration | 204 | device_id 等 path 且属已认证 client；令牌变更原子替换 |
| DELETE `/v1/devices/{device_id}` | 无正文 | 204 | 重复删除幂等；只删本授权范围 |
| GET `/v1/notifications?stream_id=…&after=…&limit=100&snapshot_head=…` | 首次可省 stream_id/after/snapshot_head，after 默认0；limit 1..100 | 200 NotificationPage | 后续页固定 snapshot_head，单页HTTP≤1MiB |
| POST `/v1/notifications/{notification_id}/read` | NotificationRead | 204 | 客户端时间只展示，服务端接收时间作审计，不回滚已读 |
| POST `/v1/notifications/receipts` | DeliveryReceipt | 204 | 只能报告本设备 stage，不能代报另一设备已展示 |

通知列表查询的解码字段匹配 NotificationQuery；after为16位小写Hex，首次stream_id/snapshot_head为null且after为0；后续snapshot_head必须与stream_id一起提供，未知/重复query参数拒绝，limit仅规范十进制，不做双重percent解码。

Android push_provider 必须 fcm，iOS 必须 apns，Desktop 必须 desktop_local；前两者 push_token 非空，Desktop 为 null。push token 视为秘密加密存储，只发给受信传输服务，日志只记 device_id 和轮换结果。通知权限关闭/未注册仍持久保留消息，不伪称系统通知已支持。

**APNs**：文末 APNsAlert 是直接交 APNs 的完整 JSON body；HTTP/2 headers 必须 `apns-topic` 为实际 bundle id、`apns-push-type: alert`、`apns-priority: 10`、`apns-expiration` 为 UTC now+60s 整秒，`apns-id` 使用 notification_id。不同通知不得共用 apns-collapse-id；同 id 重试允许同 collapse id。Background body 用 APNsBackground，`push-type: background`、priority=5；仅作尽力增量提示，不拿 silent push 当必达或维持连接。

**Android/FCM**：FCMMessage 是 HTTP v1 `messages:send` body，data 所有值都是字符串；无 session 时 session_id/instance_id 为 `""`，不能输出 JSON null。选择 data-only，客户端接收后按 channel `agent_events`、tag=notification_id 创建系统通知；仅真实用户可见 completion/approval/attention/failure 可设 HIGH，普通刷新 NORMAL。ttl 默认60s、上限3600s。不得对不同事件设置同 collapse key；Android 13+ 尊重 POST_NOTIFICATIONS，后台限制/厂商省电可能延期，未收到不能上报已展示。pending intent 显式指定应用组件+不可变，action 只负责受控 DeepLink，不把 URI 当 shell。

**Desktop**：DesktopToast 是系统适配器的完整输入，不是声称三种桌面 OS 有相同原生 API；macOS UNUserNotificationCenter、Windows Toast、Linux portal/notification daemon 各自映射 title/body/tag/activation_uri/silent。由登录用户会话内的 companion 调用，系统会话未运行则积累投影而不 fork 每秒找 GUI。tag 去重和点击目标遵本文，不依赖 Web toast 冒充 OS 通知。

移动 OS 不保证应用后台运行自建 socket；Server 必须能向 APNs/FCM 直接发送，或通过**明确配置、获授权的 outbound HTTPS 推送网关**发出。网关接收的只有设备路由和最小通知摘要，无主机 Bearer/配对材料/原会话正文；认证使用独立服务凭据。网关不可用/未配置则不协商系统推送能力，保留本地/前台 WS 提示。APNs 私钥、FCM service account 不打包进客户端。不得靠移动后台长连接维持“支持”。

推送锁屏预览默认隐私模式：body 是“会话有新进展/需要处理”的通用文案，敏感标题也脱敏；用户明确开启预览才使用安全摘要。payload 发送前检查 APNs/FCM 整体 UTF-8≤4096字节，超出先裁剪安全摘要（按 Unicode scalar，不断 UTF-8），元数据仍过大则不发 push 并记 RESOURCE_TOO_LARGE，持久消息不丢。push 成功不触发审批、输入或恢复 Provider。

## CTR-08.3 · Epoch、独立游标与恢复屏障

connection_epoch 是单条已认证 WS 生命周期 UUID，重连必变；conversation/terminal/notification stream_id 描述各自持久日志连续性，不因换路自动重生。Epoch 不相等并不要求删历史。客户端 cursor 是已**连续应用并持久化**的最大 seq，不能从 push hint 或 WS 收包直接提升。

`resume_request` 只在 profile_ready 后发，包含 previous_epoch、当前可见/订阅会话及各自 cursor、通知 cursor；最多32会话。profile_ready 的新 epoch 与 resume_ready.epoch/envelope.connection_epoch 必须一致。服务端固定各 stream 的 H，返回 checkpoint：
- replay：同 stream、游标仍保留，cursor 为本轮 H，resource=null、reason=none；发送 `(client_seq,H]`，并在注册实时订阅后追加 >H。
- reset：stream 已变/历史已截断/无旧 cursor，返回新 H 与同主机恢复资源（必须非 null），reason=epoch_changed（此处指**stream epoch**重建）或 compacted；客户端按窗口/终端快照重建，不能把旧 cursor 硬改成 H。
- unavailable：能力缺失/目标不存在，cursor/resource 为 null，reason=capability_unavailable 或 not_found；只关闭该逻辑流，不误清其他会话。

notification=null cursor 的首次恢复提供最新投影资源而非整个无限流；GET 通知分页固定 snapshot_head，按 seq升序连续取至 H，再接增量。reset checkpoint.resource 的媒体类型必须 application/json，conversation 内容匹配 WindowResponse，terminal 匹配 TerminalReady（其中 snapshot 再引用原始 ANSI），notification 匹配 NotificationPage；不能只给没有模式/尺寸信息的裸终端快照。终端不能证明可重放时一律 snapshot reset；conversation 按 CTR-04 snapshot-token 机制接续，不能用未知窗口的 cursor 直接变成窗口。收到 snapshot resource 后才恢复对应 subscription 的连续 cursor。

| 恢复状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Suspended | 回前台/DeepLink | 绑定已存在 | 先画缓存，不启动 Provider；新连接认证 | Connecting |
| Connecting | profile_ready | host/client/epoch 正确 | 发 resume_request，暂停非幂等旧输入 | Reconciling |
| Reconciling | resume_ready | epoch 对应当前代次，各checkpoint合法 | 为每流建 H 屏障；并行取 reset 资源/补 replay | Applying |
| Applying | seq=last+1 或完整快照 | 同 host/session/stream、资源 hash合法 | 本地内容+cursor 同事务提交；Reading 保锚点 | Applying |
| Applying | 所有目标到 H | 尚有活动连接；无gap | 启用实时流和新输入；已确认旧输入只查结果 | Live |
| Applying/Live | 缺口/乱序超缓存 | 不能连续应用；乱序缓存≤64帧/256KiB | 停该流，重新窗口/快照，其他流继续 | Reconciling（该流） |
| 任意 | 旧 epoch 回包/解绑 | 回包不属于当前连接代次 | 丢弃并清其资源，不修改游标或导航 | 原状态/Closed |

前台恢复的 HTTP 元数据/快照并发最多2个，当前目标优先；后台不扫所有会话。未命中本地缓存的冷会话不会伪称<100ms。恢复3s未有可用目标时展示可重试状态，任务仍在主机运行；网络已断则保持草稿与读位。

## CTR-08.4 · DeepLink URI 与冷启动导航

使用以下两种规范 URI（字段值必须按 schema 验证，固定顺序，不接受额外参数）：

```text
corral://hosts/AAAQEAYEAUDAOCAJBIFQYDIOB4/sessions/11111111-1111-4111-8111-111111111111?notification_id=22222222-2222-4222-8222-222222222222&instance_id=33333333-3333-4333-8333-333333333333
corral://hosts/AAAQEAYEAUDAOCAJBIFQYDIOB4/notifications/22222222-2222-4222-8222-222222222222
```

session 目标必须有 session_id 与 instance_id；主机/通知收件箱目标二者 null。host_id/session_id/instance_id/notification_id 与 payload 一一匹配；路径不接收 tmux ref、主机文件路径、Provider命令、HTTP URL、凭据或 redirect。只允许 scheme=corral、authority=hosts；ASCII 规范表示，不允许双重 percent decoding、重复参数、用户名、端口、fragment。外部应用可伪造自定义 scheme，所以 URI **只是一条导航提示，不是授权/真实性证明**。

处理次序：验证 URI→从本地已绑定 host 查找→如未绑定展示“未配对主机”而不向 URI 指定任意地址发凭据→通过原绑定主机拉取对应 notification/session→校验关联→打开真实会话。已归档只读打开且标归档；原 instance 已结束仍可看历史，输入只在用户明确选择仍有效会话后开放。原 session 已删/无权则打开原主机通知详情并说明不可用，不落到当前恰好同 pane 的新会话。

冷启动把导航 intent 持久到本地一次性待处理项，再初始化唯一 host coordinator；热启动复用，不重复创建 WS/订阅。重复点击同通知不叠多个相同页面。只有成功展示目标后上报 opened；用户确已阅读才能标 read，接到 push/点击被拒都不能标已读。三端返回键回到各自原来源，不改变其他主机当前目标。

## CTR-08.5 · 交付层级、重试与断言

通知持久化→传输队列→传输服务 accepted→设备 received→系统 displayed→用户 opened/read 是不同事实。日志/统计必须记录每层身份、时间与失败码，APNs/FCM accepted 不代表 displayed；没有 displayed receipt 的 iOS 系统展示不能虚构，只能记 transport accepted，实际展示由实机验收证据证明。

传输状态严格如下；交付证据是独立已证stage集合，不是从opened反推displayed的单一递增枚举。

| 当前传输状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Queued | 取到发送槽 | token/权限/平台能力有效、未过期 | attempt加1，提交对应平台body | Sending |
| Sending | 平台accepted | id对应本attempt | 只记录transport accepted，不伪报displayed | Accepted |
| Sending | 429/5xx/网络未知 | attempt<5且事件年龄<60s | 记录原始状态与下次时间，同id去重 | RetryWait |
| RetryWait | timer到 | 授权/TTL仍有效 | 再发送同事件，不新建通知id | Sending |
| Sending/RetryWait/Queued | 永久错误/过期/无权/预算尽 | 本次不能继续送push | 清发送队列项，保留通知投影供前台补账 | Deferred |
| Accepted/Deferred/任意已证层 | 设备receipt | 属已认证本设备、通知目标一致 | 只增加实际报告的stage与时间；允许乱序，opened不虚构displayed | 原传输状态，证据集合更新 |

传输重试1/2/4/8s至最多60s、总5次，带抖动且幂等 event id；429/5xx可重试，过期/无效token注销该设备通道，权限关闭不循环重试。推送总队列全局最多10000个/64MiB，满时保留持久通知、停止 push 入队并报 STORAGE_FULL；不能清消息投影伪装成功。用户事件不因新事件覆盖而丢；可降级到下次前台增量补齐。每设备持久去重 id 保留30天/10000条，与通知保留边界一致，清理边界前收到旧push只对账不重复横幅。

测试覆盖 APNs/FCM/Desktop 各真实系统通知、未配置通道、权限拒绝、隐私预览、杀进程冷启动、未知主机、被复用pane、重复/乱序/漏push、游标gap、epoch旧回包、断线期间大量事件。通知点击不能自动 resume/clone/approve/发送输入。体验 SLO 见 REQ-06，不承诺平台不可控最终送达 SLA。

## 完整 JSON Schema

[notification.schema.json](schemas/notification.schema.json)。APNs/FCM 是真实服务 body 的结构；Desktop 是适配器入参。HTTP headers、字节预算、URI关系、scope 与平台限制需额外语义校验。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/notification.schema.json",
  "title": "Corral common v1: notification",
  "$defs": {
    "Notification": {
      "type": "object",
      "properties": {
        "notification_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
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
        "instance_id": {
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
        "created_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "kind": {
          "enum": [
            "completion",
            "approval",
            "attention",
            "failure"
          ]
        },
        "title": {
          "type": "string",
          "maxLength": 80
        },
        "body": {
          "type": "string",
          "maxLength": 512
        },
        "deeplink": {
          "type": "string",
          "maxLength": 512,
          "format": "uri",
          "pattern": "^corral://hosts/[A-Z2-7]{25}[AEIMQUY4]/(?:sessions/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\\?notification_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}&instance_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|notifications/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})$"
        }
      },
      "required": [
        "notification_id",
        "host_id",
        "session_id",
        "instance_id",
        "stream_id",
        "seq",
        "created_at",
        "kind",
        "title",
        "body",
        "deeplink"
      ],
      "additionalProperties": false
    },
    "NotificationHint": {
      "type": "object",
      "properties": {
        "v": {
          "const": "1"
        },
        "notification_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "host_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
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
        "instance_id": {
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
        "deeplink": {
          "type": "string",
          "maxLength": 512,
          "format": "uri",
          "pattern": "^corral://hosts/[A-Z2-7]{25}[AEIMQUY4]/(?:sessions/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\\?notification_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}&instance_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|notifications/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})$"
        }
      },
      "required": [
        "v",
        "notification_id",
        "host_id",
        "session_id",
        "instance_id",
        "stream_id",
        "seq",
        "deeplink"
      ],
      "additionalProperties": false
    },
    "DeviceRegistration": {
      "type": "object",
      "properties": {
        "device_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "platform": {
          "enum": [
            "android",
            "ios",
            "desktop"
          ]
        },
        "push_provider": {
          "enum": [
            "apns",
            "fcm",
            "desktop_local"
          ]
        },
        "push_token": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 4096
            },
            {
              "type": "null"
            }
          ]
        },
        "notifications_enabled": {
          "type": "boolean"
        },
        "foreground": {
          "type": "boolean"
        },
        "locale": {
          "const": "zh-CN"
        }
      },
      "required": [
        "device_id",
        "platform",
        "push_provider",
        "push_token",
        "notifications_enabled",
        "foreground",
        "locale"
      ],
      "additionalProperties": false
    },
    "APNsAlert": {
      "type": "object",
      "properties": {
        "aps": {
          "type": "object",
          "properties": {
            "alert": {
              "type": "object",
              "properties": {
                "title": {
                  "type": "string",
                  "maxLength": 80
                },
                "body": {
                  "type": "string",
                  "maxLength": 512
                }
              },
              "required": [
                "title",
                "body"
              ],
              "additionalProperties": false
            },
            "sound": {
              "const": "default"
            },
            "thread-id": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
            },
            "category": {
              "const": "CORRAL_SESSION"
            }
          },
          "required": [
            "alert",
            "sound",
            "thread-id",
            "category"
          ],
          "additionalProperties": false
        },
        "corral": {
          "$ref": "#/$defs/NotificationHint"
        }
      },
      "required": [
        "aps",
        "corral"
      ],
      "additionalProperties": false
    },
    "APNsBackground": {
      "type": "object",
      "properties": {
        "aps": {
          "type": "object",
          "properties": {
            "content-available": {
              "const": 1
            }
          },
          "required": [
            "content-available"
          ],
          "additionalProperties": false
        },
        "corral": {
          "$ref": "#/$defs/NotificationHint"
        }
      },
      "required": [
        "aps",
        "corral"
      ],
      "additionalProperties": false
    },
    "FCMMessage": {
      "type": "object",
      "properties": {
        "message": {
          "type": "object",
          "properties": {
            "token": {
              "type": "string",
              "maxLength": 4096
            },
            "android": {
              "type": "object",
              "properties": {
                "priority": {
                  "enum": [
                    "HIGH",
                    "NORMAL"
                  ]
                },
                "ttl": {
                  "type": "string",
                  "maxLength": 8,
                  "pattern": "^(0|[1-9][0-9]{0,5})s$"
                }
              },
              "required": [
                "priority",
                "ttl"
              ],
              "additionalProperties": false
            },
            "data": {
              "type": "object",
              "properties": {
                "v": {
                  "const": "1"
                },
                "notification_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
                },
                "host_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/HostID"
                },
                "session_id": {
                  "type": "string",
                  "maxLength": 36,
                  "pattern": "^(?:[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})?$"
                },
                "instance_id": {
                  "type": "string",
                  "maxLength": 36,
                  "pattern": "^(?:[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})?$"
                },
                "stream_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
                },
                "seq": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
                },
                "deeplink": {
                  "type": "string",
                  "maxLength": 512,
                  "format": "uri",
                  "pattern": "^corral://hosts/[A-Z2-7]{25}[AEIMQUY4]/(?:sessions/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\\?notification_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}&instance_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|notifications/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})$"
                },
                "title": {
                  "type": "string",
                  "maxLength": 80
                },
                "body": {
                  "type": "string",
                  "maxLength": 512
                }
              },
              "required": [
                "v",
                "notification_id",
                "host_id",
                "session_id",
                "instance_id",
                "stream_id",
                "seq",
                "deeplink",
                "title",
                "body"
              ],
              "additionalProperties": false
            }
          },
          "required": [
            "token",
            "android",
            "data"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "message"
      ],
      "additionalProperties": false
    },
    "DesktopToast": {
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "maxLength": 80
        },
        "body": {
          "type": "string",
          "maxLength": 512
        },
        "tag": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "activation_uri": {
          "type": "string",
          "maxLength": 512,
          "format": "uri",
          "pattern": "^corral://hosts/[A-Z2-7]{25}[AEIMQUY4]/(?:sessions/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\\?notification_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}&instance_id=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|notifications/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})$"
        },
        "silent": {
          "type": "boolean"
        },
        "expires_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "title",
        "body",
        "tag",
        "activation_uri",
        "silent",
        "expires_at"
      ],
      "additionalProperties": false
    },
    "ResumeRequest": {
      "type": "object",
      "properties": {
        "client_id": {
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
        "subscriptions": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "session_id": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
              },
              "conversation_cursor": {
                "anyOf": [
                  {
                    "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
                  },
                  {
                    "type": "null"
                  }
                ]
              },
              "terminal_cursor": {
                "anyOf": [
                  {
                    "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
                  },
                  {
                    "type": "null"
                  }
                ]
              }
            },
            "required": [
              "session_id",
              "conversation_cursor",
              "terminal_cursor"
            ],
            "additionalProperties": false
          },
          "maxItems": 32,
          "minItems": 0
        },
        "notification_cursor": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "client_id",
        "previous_epoch",
        "subscriptions",
        "notification_cursor"
      ],
      "additionalProperties": false
    },
    "ResumeReady": {
      "type": "object",
      "properties": {
        "epoch": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "notification": {
          "type": "object",
          "properties": {
            "mode": {
              "enum": [
                "replay",
                "reset",
                "unavailable"
              ]
            },
            "cursor": {
              "anyOf": [
                {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
                },
                {
                  "type": "null"
                }
              ]
            },
            "resource": {
              "anyOf": [
                {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                },
                {
                  "type": "null"
                }
              ]
            },
            "reason": {
              "enum": [
                "none",
                "epoch_changed",
                "compacted",
                "not_found",
                "capability_unavailable"
              ]
            }
          },
          "required": [
            "mode",
            "cursor",
            "resource",
            "reason"
          ],
          "additionalProperties": false
        },
        "sessions": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "session_id": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
              },
              "conversation": {
                "type": "object",
                "properties": {
                  "mode": {
                    "enum": [
                      "replay",
                      "reset",
                      "unavailable"
                    ]
                  },
                  "cursor": {
                    "anyOf": [
                      {
                        "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "resource": {
                    "anyOf": [
                      {
                        "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "reason": {
                    "enum": [
                      "none",
                      "epoch_changed",
                      "compacted",
                      "not_found",
                      "capability_unavailable"
                    ]
                  }
                },
                "required": [
                  "mode",
                  "cursor",
                  "resource",
                  "reason"
                ],
                "additionalProperties": false
              },
              "terminal": {
                "type": "object",
                "properties": {
                  "mode": {
                    "enum": [
                      "replay",
                      "reset",
                      "unavailable"
                    ]
                  },
                  "cursor": {
                    "anyOf": [
                      {
                        "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "resource": {
                    "anyOf": [
                      {
                        "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "reason": {
                    "enum": [
                      "none",
                      "epoch_changed",
                      "compacted",
                      "not_found",
                      "capability_unavailable"
                    ]
                  }
                },
                "required": [
                  "mode",
                  "cursor",
                  "resource",
                  "reason"
                ],
                "additionalProperties": false
              }
            },
            "required": [
              "session_id",
              "conversation",
              "terminal"
            ],
            "additionalProperties": false
          },
          "maxItems": 32,
          "minItems": 0
        }
      },
      "required": [
        "epoch",
        "notification",
        "sessions"
      ],
      "additionalProperties": false
    },
    "NotificationPage": {
      "type": "object",
      "properties": {
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "snapshot_head": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "items": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/Notification"
          },
          "maxItems": 100,
          "minItems": 0
        },
        "next_cursor": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Cursor"
        },
        "has_more": {
          "type": "boolean"
        },
        "retained_from_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        }
      },
      "required": [
        "stream_id",
        "snapshot_head",
        "items",
        "next_cursor",
        "has_more",
        "retained_from_seq"
      ],
      "additionalProperties": false
    },
    "NotificationQuery": {
      "type": "object",
      "properties": {
        "stream_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "after": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "limit": {
          "type": "integer",
          "minimum": 1,
          "maximum": 100
        },
        "snapshot_head": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "stream_id",
        "after",
        "limit",
        "snapshot_head"
      ],
      "additionalProperties": false
    },
    "NotificationRead": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "read_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "operation_id",
        "read_at"
      ],
      "additionalProperties": false
    },
    "DeliveryReceipt": {
      "type": "object",
      "properties": {
        "notification_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "device_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "stage": {
          "enum": [
            "received",
            "displayed",
            "opened",
            "read"
          ]
        },
        "at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        }
      },
      "required": [
        "notification_id",
        "device_id",
        "stage",
        "at"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/Notification"
    },
    {
      "$ref": "#/$defs/NotificationHint"
    },
    {
      "$ref": "#/$defs/DeviceRegistration"
    },
    {
      "$ref": "#/$defs/APNsAlert"
    },
    {
      "$ref": "#/$defs/APNsBackground"
    },
    {
      "$ref": "#/$defs/FCMMessage"
    },
    {
      "$ref": "#/$defs/DesktopToast"
    },
    {
      "$ref": "#/$defs/ResumeRequest"
    },
    {
      "$ref": "#/$defs/ResumeReady"
    },
    {
      "$ref": "#/$defs/NotificationPage"
    },
    {
      "$ref": "#/$defs/NotificationQuery"
    },
    {
      "$ref": "#/$defs/NotificationRead"
    },
    {
      "$ref": "#/$defs/DeliveryReceipt"
    }
  ]
}
```
