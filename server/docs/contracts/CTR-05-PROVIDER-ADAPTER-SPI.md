# CTR-05 · Provider Adapter SPI、动态能力与会话管理

> 版本 1.0.0；关联 REQ-04.1/04.2/04.5、REQ-07.1～07.5、REQ-06.2。能力 provider_spi_v1 与 session_management_v1 分开协商。反向映射见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-05.1 · Adapter 边界与生命周期状态机

客户端不理解主机 Provider 的私有文件路径、RPC 传输或进程树。Adapter 在服务端把**已经验证过的原生能力**规范化成 Manifest、ProviderState、WindowEvent、Card 与操作结果；tmux 仍是通用 TUI 镜像边界。读取/发现不得为了 GUI 自动替换 pane 命令，不要求 `agentmirrord gui-worker` 等私有包装。附着到已运行原生 CLI 和用户明确创建新 CLI 是两件事，前者不得隐式 spawn 第二个进程。

Manifest.provider 的闭集是 pi/grok/codex/claude_code/unknown；同一种 Provider 在不同版本/模式下能力可能不同。native_protocol 只是当前 Adapter 使用的协议分类，不能当作能力保证。Provider 名称来自已验证可执行程序/原生握手，不能凭窗口标题推断后直接执行命令。

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| 不存在 | 显式 create 或 attach 已有实例 | 授权 workspace；create 去重 ID；attach 不创建子进程 | 分配 instance_id、打开 Adapter 句柄，保留原生运行方式 | Spawn |
| Spawn | 进程/通道可用 | 原生程序仍存活、IO 可达 | 发受支持的原生初始化，设总启动 15s timer | Handshake |
| Spawn | 启动失败 | 未成功拥有目标 | 清本次创建资源并记录错误，不杀 attach 的外部进程 | Terminated |
| Handshake | 原生身份/能力确认 | 版本与协议校验完成 | 发布 Manifest，只启用实测存在能力 | Ready |
| Handshake | 15s 到/协议不兼容 | 未达到 Ready | 关闭 Adapter、回报 PROVIDER_TIMEOUT/UNAVAILABLE | Terminated |
| Ready | prompt 被原生端接收并观察到 turn_started | instance 与能力匹配 | 记录操作结果，启用流投影 | Streaming |
| Streaming | approval 请求 | 合法审批 schema、权限有效 | awaiting_approval=true，发布 ApprovalDialog；不另起进程 | Streaming（待审批子态） |
| Streaming（待审批） | 决策/过期 | 审批 CAS 成功或原生取消 | 转发一次决策/拒绝，记录结果，清标记 | Streaming |
| Streaming | turn_finished/aborted 原生确认 | 当前 turn 匹配 | 发布最终条目和用量，清等待状态 | Ready |
| Ready/Streaming | native exit | 确认进程退出 | 持久最后事件、回收本 Adapter 资源；会话历史不删 | Terminated |
| Ready/Streaming | IO 丢失 | 不能确认原生进程已退出 | 停止接受新命令、记录 transport_lost；**不声称任务已死**，保留历史与原 instance 查询映射 | Terminated（适配通道结束） |
| Terminated | 用户显式重新附着/恢复 | 检查原实例是否仍存活，原生支持恢复 | 新 Adapter instance，不能复活旧 epoch 命令 | Spawn |

任何未列出的事件/状态组合拒绝，不能静默转换。`Terminated` 描述 Adapter 通道生命周期，原进程是否退出必须从 reason 区分；无损 TUI 读取不依赖结构化 Adapter Ready。自动重连不能自动新建 Provider。一个运行实例一个写 IO owner，Stdout 持续排空并有界落盘，不用每客户端重复 attach 占 stdin。

## CTR-05.2 · 统一操作与原生映射

`provider_command` 使用文末 ProviderCommand；operation_id 是全局幂等业务键，expected_instance_id 在执行点核对。action 必须等于 arguments.kind。prompt 在 text/resource 中恰有一个非 null；text ≤4096 字符且编码后符合 WS 总上限，长内容从授权 Blob 流式读取。abort 不自带脚本；invoke_command 必须来自当前目录 revision 中 enabled 的 id，参数只作为对应原生协议的值，绝不拼进 shell。

| 规范能力 | Pi | Grok | Codex | Claude Code |
|---|---|---|---|---|
| TUI 原生读写 | 原生交互终端 | 原生交互终端 | 原生交互终端 | 原生交互终端 |
| 结构化对话 | 版本支持的原生 RPC | 版本支持的 ACP/原生结构化通道 | 版本支持的 app-server/原生结构化通道 | 版本支持的 stream-json/原生结构化通道 |
| 真实目录发现 | 原生 get_commands 等 Adapter 已验证接口 | 运行时公开目录/已验证扩展协议 | 运行时公开能力/已验证资源清单 | 原生公开命令/技能资源清单 |
| 不存在的原生能力 | Manifest 省略能力、明确 unsupported；不编造命令 | 同左 | 同左 | 同左 |

此表是接入边界，不是四者的当前支持矩阵；某原生 API 未获该版本证据时，只能 terminal_only 或部分能力，不能发明 `_x.ai/commands/list` 等接口作为已存在事实。Pi get_commands 的当前代码证据在 README；其他 Provider 必须在各 Adapter 独立接入时补 native version、握手与回复 fixture。SPI 规范线缆是本文 schema，不把原生未规范对象直接暴露给三端。

prompt/abort/mode_switch 最迟 3s 返回 Operation（可能 pending）；观察原生完成才能 applied。停止不把“写入 Ctrl-C”冒充“已停止模型”。mode_switch 必须声明能力；运行中 force=false 返回 REVISION_CONFLICT，force=true 也只在用户明确确认后中断并用原生会话恢复。不能从消息标题/终端文本推断审批或已完成。界面动态命令选择只更新本地草稿，后续用户发送才执行。

## CTR-05.3 · 动态命令、技能与发现预算

| HTTP | 请求 | 成功 | 边界 |
|---|---|---|---|
| GET `/v1/sessions/{session_id}/provider` | 无正文 | 200 Manifest | 1.5s，不启动 Provider |
| GET `/v1/sessions/{session_id}/commands` | If-None-Match 可选 | 200 CommandCatalog 或 304 | ETag 为目录 revision；1.5s 内完整或部分结果 |
| GET `/v1/sessions/{session_id}/usage` | 无正文 | 200 Usage | 1.5s；无报告以 null，不阻塞输入 |

目录 scope 固定当前 host/workspace/session/provider/runtime-instance。依次：版本验证的运行时目录→Provider 原生公开且受授权的资源清单；不支持则返回 complete=false+PROVIDER_UNSUPPORTED（可含用户安全快捷键，但不得冒充 Provider 内置命令）。不以跨版本硬编码大全代替真实发现，不扫描进程内存、环境变量或秘密配置来补名单。

文件型技能扫描必须先冻结允许的 canonical roots：当前授权 workspace 与 Adapter 明确公开的本用户 Provider 资源根。不存在就跳过，不上探父目录、不遍历整个 home；root 本身经用户授权且不能是任意请求传入路径。每次扫描硬预算如下：

| 维度 | 上限 | 达界动作 |
|---|---:|---|
| 枚举目录 entry | 4096 | ENTRY_LIMIT，停止本轮扫描 |
| 普通文件数 | 1024 | FILE_LIMIT |
| 目录深度 | 8 | DEPTH_LIMIT，该分支停止 |
| 单文件读取 | 256KiB | BYTE_LIMIT，跳过文件 |
| 全轮实际读取 | 2MiB | BYTE_LIMIT，停止 |
| 符号链接解析跳数 | 4 | SYMLINK_LOOP 或 DEPTH_LIMIT，停止该链接 |
| 文件发现 wall time | 200ms | TIME_LIMIT，返回已验证部分 |
| 原生目录请求 | 1.5s | TIME_LIMIT，返回已缓存结果并标部分 |
| 返回命令/技能 | 512 | ENTRY_LIMIT，完整标记 false |

每次跳链接均 canonicalize，目标必须仍在授权 roots 之一；跨 root 也须属于这次已授权集合。检测 inode/file-id 环，Unix 用 dirfd/openat 与 no-follow/等价安全打开来避免检查后替换逃逸；Windows 拒绝未批准 reparse target。只读普通文件，不读 device/FIFO/socket，不执行 skill 脚本，不跟远程 URL，不回传绝对路径。目录解析只提取可验证名称/描述/安全元数据，不把任意 Markdown 当执行代码。

相同 trigger 冲突按 runtime > project > user > system，最后按稳定 id 字典序；客户端用户快捷键可独立显示“个人”分组，不覆盖原生 id。目录稳定排序：前缀匹配优先、其次包含匹配、同组 Unicode case-fold 后自然排序、最终 id。触发符支持命名空间，大小写执行遵原生定义，不私自 lowercase 发回。

revision 在内容实质变化时增，目录未变不加。原生变更通知或受限文件 watcher 触发 200ms 去抖刷新；无 watcher 时只在用户打开补全/显式刷新发现，不设定时 fork 轮询。缓存 TTL 60s；换 instance/provider 立即失效；过期缓存可展示“未刷新”但 disabled，不能执行已无法确认存在的命令。complete=false 必须含至少一个 warnings，完整结果 warnings 可记录被排除的安全项，但不得误称全量。

## CTR-05.4 · 用量规范化与错误

Usage 中 unknown 一律 null；input/output/cache/total 是 Provider **报告**的值，不强行相加。`input_includes_cache` 未报告即 null；只有明确不重叠时 UI 可另作标记推导，不能改写 provider total。整数用规范十进制字符串，必须 ≤18446744073709551615；JSON 数值上下文容量 ≤2^53-1。cost 用十进制定点字符串 6..9 位小数，无浮点累计；cost 非 null 时 currency 必须非 null，反之两者都 null。source=unavailable 时所有计数、成本、context、quota 均 null。

按 `(provider, session_id, revision)` 去重快照，不能将每次累计快照相加成总费用。不同币种、模型计价、不同时区/重置周期额度分组显示；quota.used/limit 为非负规范定点十进制，currency 配额必须说明对应 currency。context_used 可能大于 context_limit，诚实显示原值并标超限，不能 clamp 数据后假装正常。用户只看到来源可用的数据，不从未验证 TUI 文本猜价格。

PROVIDER_UNAVAILABLE/PROVIDER_TIMEOUT 可读缓存但不接受未知状态写入；不支持能力为 UNSUPPORTED_OPERATION；旧目录/实例为 REVISION_CONFLICT/STALE_EPOCH；扫描预算以 CommandCatalog.complete=false 与 warnings 返回，不让扫描失败变成全会话失效。秘密字段、完整原生命令参数和主机绝对路径不得出现在错误/目录中。

## CTR-05.5 · 会话身份、分支、重命名、归档和幂等管理

Session 是三端统一元数据；session_id 长期稳定，instance_id 在运行实例更换时变，Provider 的 native session ID 只作为 opaque 值。user title 是服务端权威投影，不让终端瞬时标题覆盖；rename/archive 是主机元数据操作，即使 Provider 无对应命令也可支持。删除、kill、compaction 不是 archive 的别名。

| HTTP | 请求 `$defs` | 成功响应 | 前置条件/副作用 |
|---|---|---|---|
| GET `/v1/sessions?workspace_id=…&archived=false&limit=100&page_token=…` | 无正文；workspace_id 必需，limit 1..100；其余缺省 false/null | 200 SessionList | read scope；page token 60s 绑定工作区、快照与过滤条件 |
| GET `/v1/sessions/{id}` | 无正文 | 200 Session | 不用 pane_id 代查另一个会话 |
| POST `/v1/sessions` | SessionCreate | 201 Session 或 202 Operation | manage；用户明确创建；启动 ≤15s |
| PATCH `/v1/sessions/{id}` | SessionRename | 200 Session | expected_revision CAS；只改 title，trim 后非空、NFC、1..120字符、UTF-8≤480字节 |
| POST `/v1/sessions/{id}/clone` | SessionClone | 201 Session 或 202 Operation | 原生 clone 能力；cut_locator 必须存在且属当前快照版本 |
| POST `/v1/sessions/{id}/resume` | SessionResume | 200 Session 或 202 Operation | 原生 resume 能力；先检查现存实例，已活则附着，不启动重复进程 |
| POST `/v1/sessions/{id}/archive` | SessionArchive | 200 Session | 只设置 archived，false 即恢复列表，不结束运行任务 |

列表查询的解码字段匹配 SessionListQuery；原始query布尔仅true/false，limit仅规范十进制，page_token按RFC3986编码，未知/重复参数拒绝，禁止重复解码。所有管理请求 ≤3s 有明确回复，202 必含 operation_id，GET operation 轮询由前台按 0.25/0.5/1/2s 有界退避（总 ≤30s），后台不持续轮询；到期仍未能证明外部效果返回 unknown，不能重复 create。业务 ID 的去重和 outcome 规则沿 CTR-03。

Clone 原子固定源会话 revision 与 cut_locator，调用原生分支机制保留上下文；不能复制终端可见文本后假冒原生分支，不能默认复制后续父分支消息或主机秘密。成功分配新 session_id、新 stream_id；parent_session_id/parent_locator 均非 null 且指向源，形成有向无环树；根二者均 null。不支持指定分叉点时 UNSUPPORTED_OPERATION，不自动变成空会话。父会话无修改，当前父 Provider 可继续运行。源工作区权限是授权边界，客户端绝不传绝对文件路径或可执行路径。

rename/archive 成功 revision 严格增加；相同 operation_id 的重试返回同一 revision，不再次增加。并发不符 409 REVISION_CONFLICT，响应错误后客户端先刷新再由用户决定，不以 last-write-wins 静默覆盖。archive 仍可只读打开和通知直达，显式标归档；resume 运行与取消归档是独立行为。

| 元数据状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Absent | create/clone | 授权、幂等 ID 新、能力合法 | 持久 intent，成功后创建元数据/来源树 | Active 或 Pending |
| Pending | 原生成功/失败/总超时 | 操作 id 与实例对应 | 写结果；可证失败清本次资源；不可证为 unknown | Active / Absent / Unknown |
| Active | rename | revision 匹配 | 原子写 title+revision，广播后续对账可见变更 | Active |
| Active | archive=true | revision 匹配 | 仅改元数据，不 kill | Archived |
| Archived | archive=false | revision 匹配 | 恢复列表，不 spawn | Active |
| Active/Archived | resume | 原生可恢复，先查运行实例 | 复用或显式创建唯一实例 | 原元数据状态 |
| 任意已有 | 冲突/越权/旧实例 | 前置条件不成立 | 不产生任何新副作用 | 原状态并可见错误 |

Session 元数据变化通过已协商的对账刷新或客户端发起重新 GET 传播，不能拿未定义 WS 类型假称广播。实时会话管理推送需后续独立能力，前台收到下述 session_changed 后按需刷新，不要求固定高频轮询全列表；事件丢失通过下一次前台/重连对账全量元数据（不是全部历史）修复。跨端自动 ≤1s 的目标须实测事件+刷新，不能以另一端手动刷新冒充。

session_changed 是本能力的元数据失效事件，payload 含 session_id、revision、changed（created/renamed/archived/resumed/cloned）、operation_id；收到后按需 GET 元数据，不混入 conversation stream。事件不持久重放，断线由 resume 对账按最新 Session revision 刷新当前列表；不能依赖它计算历史计量。

## 完整 JSON Schema

[provider.schema.json](schemas/provider.schema.json)；完整 WS 类型入口见 CTR-03。SPI 不暴露未验证的 native 任意 JSON 给客户端执行。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/provider.schema.json",
  "title": "Corral common v1: provider",
  "$defs": {
    "Manifest": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "provider": {
          "enum": [
            "pi",
            "grok",
            "codex",
            "claude_code",
            "unknown"
          ]
        },
        "adapter_version": {
          "type": "string",
          "maxLength": 64
        },
        "executable_version": {
          "type": "string",
          "maxLength": 128
        },
        "native_protocol": {
          "enum": [
            "pi_rpc",
            "acp",
            "codex_app_server",
            "claude_stream_json",
            "terminal_only"
          ]
        },
        "capabilities": {
          "type": "array",
          "items": {
            "enum": [
              "prompt",
              "abort",
              "approve",
              "commands",
              "skills",
              "clone",
              "rename",
              "resume",
              "archive",
              "usage",
              "artifacts",
              "mode_switch"
            ]
          },
          "maxItems": 12,
          "minItems": 0,
          "uniqueItems": true
        },
        "command_revision": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "state": {
          "enum": [
            "Spawn",
            "Handshake",
            "Ready",
            "Streaming",
            "Terminated"
          ]
        }
      },
      "required": [
        "session_id",
        "provider",
        "adapter_version",
        "executable_version",
        "native_protocol",
        "capabilities",
        "command_revision",
        "state"
      ],
      "additionalProperties": false
    },
    "CommandCatalog": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "provider": {
          "enum": [
            "pi",
            "grok",
            "codex",
            "claude_code",
            "unknown"
          ]
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "complete": {
          "type": "boolean"
        },
        "warnings": {
          "type": "array",
          "items": {
            "enum": [
              "ROOT_ESCAPE",
              "SYMLINK_LOOP",
              "DEPTH_LIMIT",
              "ENTRY_LIMIT",
              "FILE_LIMIT",
              "BYTE_LIMIT",
              "TIME_LIMIT",
              "PROVIDER_UNSUPPORTED",
              "INVALID_MANIFEST"
            ]
          },
          "maxItems": 9,
          "minItems": 0,
          "uniqueItems": true
        },
        "commands": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "id": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
              },
              "trigger": {
                "type": "string",
                "maxLength": 128,
                "pattern": "^/[A-Za-z0-9][A-Za-z0-9_:/.-]{0,126}$"
              },
              "description": {
                "type": "string",
                "maxLength": 256
              },
              "kind": {
                "enum": [
                  "command",
                  "skill"
                ]
              },
              "source": {
                "enum": [
                  "runtime",
                  "project",
                  "user",
                  "system"
                ]
              },
              "requires_args": {
                "type": "boolean"
              },
              "enabled": {
                "type": "boolean"
              }
            },
            "required": [
              "id",
              "trigger",
              "description",
              "kind",
              "source",
              "requires_args",
              "enabled"
            ],
            "additionalProperties": false
          },
          "maxItems": 512,
          "minItems": 0
        }
      },
      "required": [
        "session_id",
        "provider",
        "revision",
        "complete",
        "warnings",
        "commands"
      ],
      "additionalProperties": false
    },
    "ProviderCommand": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_instance_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "action": {
          "enum": [
            "prompt",
            "abort",
            "invoke_command",
            "mode_switch"
          ]
        },
        "arguments": {
          "oneOf": [
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "prompt"
                },
                "text": {
                  "type": "string",
                  "maxLength": 4096,
                  "minLength": 1
                },
                "resource": {
                  "type": "null"
                }
              },
              "required": [
                "kind",
                "text",
                "resource"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "prompt"
                },
                "text": {
                  "type": "null"
                },
                "resource": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                }
              },
              "required": [
                "kind",
                "text",
                "resource"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "abort"
                }
              },
              "required": [
                "kind"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "invoke_command"
                },
                "command_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
                },
                "catalog_revision": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
                },
                "argument_text": {
                  "type": "string",
                  "maxLength": 4096
                }
              },
              "required": [
                "kind",
                "command_id",
                "catalog_revision",
                "argument_text"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "mode_switch"
                },
                "mode": {
                  "enum": [
                    "tui",
                    "rpc"
                  ]
                },
                "force": {
                  "type": "boolean"
                }
              },
              "required": [
                "kind",
                "mode",
                "force"
              ],
              "additionalProperties": false
            }
          ]
        }
      },
      "required": [
        "operation_id",
        "session_id",
        "expected_instance_id",
        "action",
        "arguments"
      ],
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "properties": {
              "action": {
                "const": "prompt"
              }
            }
          },
          "then": {
            "properties": {
              "arguments": {
                "properties": {
                  "kind": {
                    "const": "prompt"
                  }
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "action": {
                "const": "abort"
              }
            }
          },
          "then": {
            "properties": {
              "arguments": {
                "properties": {
                  "kind": {
                    "const": "abort"
                  }
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "action": {
                "const": "invoke_command"
              }
            }
          },
          "then": {
            "properties": {
              "arguments": {
                "properties": {
                  "kind": {
                    "const": "invoke_command"
                  }
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "action": {
                "const": "mode_switch"
              }
            }
          },
          "then": {
            "properties": {
              "arguments": {
                "properties": {
                  "kind": {
                    "const": "mode_switch"
                  }
                }
              }
            }
          }
        }
      ]
    },
    "ProviderState": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "instance_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "state": {
          "enum": [
            "Spawn",
            "Handshake",
            "Ready",
            "Streaming",
            "Terminated"
          ]
        },
        "reason": {
          "enum": [
            "created",
            "attached",
            "handshake_ok",
            "turn_started",
            "turn_finished",
            "aborted",
            "exited",
            "startup_failed",
            "protocol_failed",
            "transport_lost"
          ]
        },
        "awaiting_approval": {
          "type": "boolean"
        }
      },
      "required": [
        "session_id",
        "instance_id",
        "state",
        "reason",
        "awaiting_approval"
      ],
      "additionalProperties": false
    },
    "Usage": {
      "type": "object",
      "properties": {
        "provider": {
          "enum": [
            "pi",
            "grok",
            "codex",
            "claude_code",
            "unknown"
          ]
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "reported_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "input_tokens": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 20,
              "pattern": "^(0|[1-9][0-9]{0,19})$"
            },
            {
              "type": "null"
            }
          ]
        },
        "output_tokens": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 20,
              "pattern": "^(0|[1-9][0-9]{0,19})$"
            },
            {
              "type": "null"
            }
          ]
        },
        "cache_read_tokens": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 20,
              "pattern": "^(0|[1-9][0-9]{0,19})$"
            },
            {
              "type": "null"
            }
          ]
        },
        "cache_write_tokens": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 20,
              "pattern": "^(0|[1-9][0-9]{0,19})$"
            },
            {
              "type": "null"
            }
          ]
        },
        "total_tokens": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 20,
              "pattern": "^(0|[1-9][0-9]{0,19})$"
            },
            {
              "type": "null"
            }
          ]
        },
        "input_includes_cache": {
          "anyOf": [
            {
              "type": "boolean"
            },
            {
              "type": "null"
            }
          ]
        },
        "cost": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 32,
              "pattern": "^(0|[1-9][0-9]{0,19})\\.[0-9]{6,9}$"
            },
            {
              "type": "null"
            }
          ]
        },
        "currency": {
          "anyOf": [
            {
              "type": "string",
              "maxLength": 3,
              "pattern": "^[A-Z]{3}$"
            },
            {
              "type": "null"
            }
          ]
        },
        "context_used": {
          "anyOf": [
            {
              "type": "integer",
              "minimum": 0,
              "maximum": 9007199254740991
            },
            {
              "type": "null"
            }
          ]
        },
        "context_limit": {
          "anyOf": [
            {
              "type": "integer",
              "minimum": 1,
              "maximum": 9007199254740991
            },
            {
              "type": "null"
            }
          ]
        },
        "source": {
          "enum": [
            "provider_reported",
            "unavailable"
          ]
        },
        "quota": {
          "anyOf": [
            {
              "type": "object",
              "properties": {
                "unit": {
                  "enum": [
                    "tokens",
                    "requests",
                    "currency"
                  ]
                },
                "used": {
                  "anyOf": [
                    {
                      "type": "string",
                      "maxLength": 32,
                      "pattern": "^(0|[1-9][0-9]*)(\\.[0-9]{1,9})?$"
                    },
                    {
                      "type": "null"
                    }
                  ]
                },
                "limit": {
                  "anyOf": [
                    {
                      "type": "string",
                      "maxLength": 32,
                      "pattern": "^(0|[1-9][0-9]*)(\\.[0-9]{1,9})?$"
                    },
                    {
                      "type": "null"
                    }
                  ]
                },
                "resets_at": {
                  "anyOf": [
                    {
                      "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
                    },
                    {
                      "type": "null"
                    }
                  ]
                }
              },
              "required": [
                "unit",
                "used",
                "limit",
                "resets_at"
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
        "provider",
        "session_id",
        "revision",
        "reported_at",
        "input_tokens",
        "output_tokens",
        "cache_read_tokens",
        "cache_write_tokens",
        "total_tokens",
        "input_includes_cache",
        "cost",
        "currency",
        "context_used",
        "context_limit",
        "source",
        "quota"
      ],
      "additionalProperties": false
    },
    "Session": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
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
        "workspace_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
        },
        "provider": {
          "enum": [
            "pi",
            "grok",
            "codex",
            "claude_code",
            "unknown"
          ]
        },
        "provider_session_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
            },
            {
              "type": "null"
            }
          ]
        },
        "title": {
          "type": "string",
          "maxLength": 120
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "parent_session_id": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            {
              "type": "null"
            }
          ]
        },
        "parent_locator": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "archived": {
          "type": "boolean"
        },
        "created_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "updated_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "lifecycle": {
          "enum": [
            "Spawn",
            "Handshake",
            "Ready",
            "Streaming",
            "Terminated"
          ]
        }
      },
      "required": [
        "session_id",
        "instance_id",
        "workspace_id",
        "provider",
        "provider_session_id",
        "title",
        "revision",
        "parent_session_id",
        "parent_locator",
        "archived",
        "created_at",
        "updated_at",
        "lifecycle"
      ],
      "additionalProperties": false
    },
    "SessionList": {
      "type": "object",
      "properties": {
        "items": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/Session"
          },
          "maxItems": 100,
          "minItems": 0
        },
        "next_page_token": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "items",
        "next_page_token"
      ],
      "additionalProperties": false
    },
    "SessionListQuery": {
      "type": "object",
      "properties": {
        "workspace_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
        },
        "archived": {
          "type": "boolean"
        },
        "limit": {
          "type": "integer",
          "minimum": 1,
          "maximum": 100
        },
        "page_token": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
            },
            {
              "type": "null"
            }
          ]
        }
      },
      "required": [
        "workspace_id",
        "archived",
        "limit",
        "page_token"
      ],
      "additionalProperties": false
    },
    "SessionChanged": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "changed": {
          "enum": [
            "created",
            "renamed",
            "archived",
            "resumed",
            "cloned"
          ]
        },
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "session_id",
        "revision",
        "changed",
        "operation_id"
      ],
      "additionalProperties": false
    },
    "SessionCreate": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "workspace_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
        },
        "provider": {
          "enum": [
            "pi",
            "grok",
            "codex",
            "claude_code"
          ]
        },
        "title": {
          "type": "string",
          "maxLength": 120
        }
      },
      "required": [
        "operation_id",
        "workspace_id",
        "provider",
        "title"
      ],
      "additionalProperties": false
    },
    "SessionRename": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "title": {
          "type": "string",
          "maxLength": 120
        }
      },
      "required": [
        "operation_id",
        "expected_revision",
        "title"
      ],
      "additionalProperties": false
    },
    "SessionClone": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "cut_locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "title": {
          "type": "string",
          "maxLength": 120
        }
      },
      "required": [
        "operation_id",
        "expected_revision",
        "cut_locator",
        "title"
      ],
      "additionalProperties": false
    },
    "SessionResume": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        }
      },
      "required": [
        "operation_id",
        "expected_revision"
      ],
      "additionalProperties": false
    },
    "SessionArchive": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "archived": {
          "type": "boolean"
        }
      },
      "required": [
        "operation_id",
        "expected_revision",
        "archived"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/Manifest"
    },
    {
      "$ref": "#/$defs/CommandCatalog"
    },
    {
      "$ref": "#/$defs/ProviderCommand"
    },
    {
      "$ref": "#/$defs/ProviderState"
    },
    {
      "$ref": "#/$defs/Usage"
    },
    {
      "$ref": "#/$defs/Session"
    },
    {
      "$ref": "#/$defs/SessionList"
    },
    {
      "$ref": "#/$defs/SessionListQuery"
    },
    {
      "$ref": "#/$defs/SessionChanged"
    },
    {
      "$ref": "#/$defs/SessionCreate"
    },
    {
      "$ref": "#/$defs/SessionRename"
    },
    {
      "$ref": "#/$defs/SessionClone"
    },
    {
      "$ref": "#/$defs/SessionResume"
    },
    {
      "$ref": "#/$defs/SessionArchive"
    }
  ]
}
```
