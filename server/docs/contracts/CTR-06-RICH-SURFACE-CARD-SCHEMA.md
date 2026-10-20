# CTR-06 · 丰富内容卡片、审批与安全降级

> 版本 1.0.0；关联 REQ-04.3～04.5、REQ-03.2、REQ-06.5。能力 rich_surface_v1，见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-06.1 · 卡片身份与更新

每张卡片必须匹配文末 Card.oneOf 中恰好一个类型；schema_version=1，card_id 为稳定 UUID，session_id/locator 对齐承载条目，revision 单调递增。summary 为纯文本可访问摘要，raw_resource 是完整原始**允许披露**资料的授权 Blob（可 null），不得拿 provider 内部秘密/未授权思维链作为“原始资料”公开。卡片自身不含 arbitrary URL、HTML 视图或可执行回调。

大卡片在 ConversationItem 的 resource 内容中引用 application/json Blob；解析后再验证 Card。每张解码 JSON ≤1MiB；raw 工具输出/产物仍是 Blob，不把整文件 embed 进卡片。WS 的 16KiB 上限优先于任何 schema maxItems。partial/incremental UI 更新必须提交一个完整新 revision 的卡片，再由 window_event.replace 推送；不能只改一个客户端的局部状态导致三端歧义。

## CTR-06.2 · 标准卡片语义

| 类型 | 必须呈现 | 操作边界 | 状态及一致性 |
|---|---|---|---|
| ToolExecutionCard | 工具名、状态、输入/输出安全预览、完整资料入口 | 默认只读，不能点击重跑；无工具执行按钮隐式注入命令 | queued→running→succeeded/failed/cancelled；无法确认用 unknown；同 execution_id 不制造多个并发工具 |
| FileDiffCard | 路径、变更类型、分段差异、是否截断 | 只读 diff，不自动 apply；完整 diff 从 diff_resource | hunk 的 context+remove 数=old_lines，context+add 数=new_lines；0 起点只用于相应空侧 |
| ArtifactCard | 文件名、大小、媒体类型、校验信息、预览类型 | 点击才下载/分享；不是主机绝对路径；下载不执行 | hash/size 校验成功才交系统；MIME 不可信时按下载处理 |
| ApprovalDialog | 审批范围、允许一次/拒绝、截止时间和实际状态 | 只有 approve scope 可操作，按用户显式选择发送 | default deny；不能自动点击、预选批准或把普通工具卡升级成审批 |
| FallbackRawCard | 来源类型、降级原因、安全文本预览、原始资料入口（若有） | 纯展示，无执行/审批动作 | 未知类型、无效卡片、超限、端能力缺失均可规范化降级 |

路径只能是相对项目路径，拒绝 `/`、盘符、反斜线、NUL/控制字符、`.`/`..` 路径组件；old_path 也同样检查。文件重命名 old_path 必须非 null，其他状态 null；预览文本按字面渲染，不当成路径命令。diff.truncated=true 时 diff_resource 必须非 null；若无法保留完整资料，降级为 FallbackRawCard 并说明缺失，不能写“完整”。Artifact filename 必须安全 basename，禁止 `.`/`..`，共享临时文件使用沙盒随机名字，不照搬危险文件名。

工具的 started_at/finished_at 可未知；若均存在则结束不早于开始。queued/running 的 exit_code 必须 null；成功 exit_code 可以未知，不凭工具文本猜。事件迟到不允许从已完成状态退回 running，除非一个新的 execution_id；unknown 状态可被更高 revision 的可证结果修正。

## CTR-06.3 · 审批协议与状态机

审批有效期由原生请求决定，服务端最大 120s；原生期限更短用短者。审批内容、作用域与 expected_revision 一起绑定，不能 UI 展示旧范围后授权新范围。服务端授权和原生审批 owner 是执行边界，客户端禁用按钮不是安全检查。

| HTTP | 请求 | 成功 | 边界 |
|---|---|---|---|
| POST `/v1/approvals/{approval_id}/decisions` | ApprovalDecision，Bearer approve | 200 ApprovalDialog 或 202 Operation | 3s 内确认；同 operation_id 幂等；不返回“已批准”直到原生确认 |
| GET `/v1/approvals/{approval_id}` | 无正文，read | 200 ApprovalDialog | 3s；卡片归属会话/客户端范围必须校验 |

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| 不存在 | 原生审批请求 | schema 合法且受支持，审批 owner 有效 | 持久化范围与截止时间，生成 id | pending |
| pending | 用户 allow_once | approve scope、revision 相等、未过期、未决策 | CAS 预占、转原生许可一次；提交结果；操作完成前其他决策冲突 | allow_once（原生确认后） |
| pending | 用户 deny | 同上 | CAS 预占、转原生拒绝、写结果 | denied（原生确认后） |
| pending | 截止到期 | 服务端 now≥expires_at | 发送一次原生拒绝/取消，记 timeout，不因客户端离线默认同意 | expired |
| pending | 原生取消/进程结束 | 同审批 id | 取消未执行决策，清可交互状态 | cancelled |
| 任意已完成 | 同 operation_id 重送 | 摘要相同 | 返回已记录结果，无新执行 | 原状态 |
| 任意已完成 | 另一决策 | 审批已解决 | 409 APPROVAL_RESOLVED，不覆盖前者 | 原状态 |
| pending | 决策传输未知 | 原生效果不可证 | operation=unknown，保持 UI 待对账并禁重复提交；向原生查询，过期仍按拒绝兜底 | pending 或可证终态 |

预占中状态记录在操作账本，不把“已发送”伪装为 allow_once。过期与决策竞态以服务端持久 CAS 的时间/顺序决定，执行前再次检查截止时间；一旦原生许可已执行不得通过后来过期伪装从未批准。未知新交互（select/input/editor/可执行 widget）不能映射成 allow_once，明确 unsupported/cancel，再给可读降级。

## CTR-06.4 · 渲染降级、阅读与可访问性

1. 服务端先根据真实 Provider 内容构建已知 Card；未知/非法 provider 对象构建 FallbackRawCard，text_preview 安全截到预算并以完整 raw_resource 保留允许的内容。不丢整页，不在业务字段内塞“猜测的 Diff”。
2. 客户端收到未知 type 或 schema_version 时，不尝试执行；优先 summary 和授权 raw_resource，客户端生成只读 FallbackRawCard 视图，保留原对象在受限本地诊断存储，且不向服务器伪报卡片已支持。若未知卡片缺失共通字段，显示固定“内容无法显示”并可报告错误，不 eval JSON。
3. 已知卡片 schema/语义无效时同样降级，记录 card_id/失败字段（不记录敏感原值）；签名/授权失败属于安全失败，不能以 fallback 绕过读取。
4. HTML、SVG、Markdown 内联 HTML 默认不执行；Markdown 过滤外链/图片自动加载，外部链接需用户确认。任何预览不自动发网络请求、读本地文件、打开自定义 URI。可展示 PNG/JPEG 等经过资源大小/解码像素预算检查的图片，像素上限 16MP，单次解码内存 ≤64MiB。
5. 下载/分享均用本机沙盒、受限 FileProvider/系统 share sheet/系统文档 API；Artifact 内的脚本下载后也不自动执行。绝不把宿主路径当客户端 URL。
6. 卡片展开/图片加载/状态更新在 Reading 保持稳定 locator+offset；布局补偿后锚点漂移 ≤1dp。三端必须支持语义可访问名称、状态与审批按钮焦点；触控与键盘均可明确拒绝。未知卡片无动作，不依赖颜色表达成功/失败。

## CTR-06.5 · 断言、错误与覆盖

card_id 与条目归属、revision 与事件一致，时间与 diff 计数正确、审批状态转移合法，必须在 schema 后做语义校验。卡片总大小/条目预算超限先资源化，无法安全呈现再 fallback；原始数据也不绕过 Blob 授权与64MiB上限。

需覆盖每一类型、未知版本、错误 diff 行数、路径逃逸、海量工具输出、审批竞争/重放/过期/未知结果、恶意 HTML/SVG/外链、渲染器不支持与 Reading 中高度变化。错误按 CTR-03，APPROVAL_EXPIRED/RESOLVED 不自动重试决策。Schema 校验只保证结构，不能证明已执行批准或文件安全。

## 完整 JSON Schema

[surface.schema.json](schemas/surface.schema.json)，渲染入口为 `$defs/Card`，审批 POST 为 `$defs/ApprovalDecision`，不要用宽泛根 anyOf 代替。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/surface.schema.json",
  "title": "Corral common v1: surface",
  "$defs": {
    "ToolExecutionCard": {
      "type": "object",
      "properties": {
        "schema_version": {
          "const": 1
        },
        "card_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "summary": {
          "type": "string",
          "maxLength": 256
        },
        "raw_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "type": {
          "const": "ToolExecutionCard"
        },
        "body": {
          "type": "object",
          "properties": {
            "tool_name": {
              "type": "string",
              "maxLength": 128
            },
            "execution_id": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
            },
            "status": {
              "enum": [
                "queued",
                "running",
                "succeeded",
                "failed",
                "cancelled",
                "unknown"
              ]
            },
            "input_preview": {
              "type": "string",
              "maxLength": 2048
            },
            "output_preview": {
              "type": "string",
              "maxLength": 2048
            },
            "resources": {
              "type": "array",
              "items": {
                "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
              },
              "maxItems": 8,
              "minItems": 0
            },
            "exit_code": {
              "anyOf": [
                {
                  "type": "integer",
                  "minimum": -2147483648,
                  "maximum": 2147483647
                },
                {
                  "type": "null"
                }
              ]
            },
            "started_at": {
              "anyOf": [
                {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
                },
                {
                  "type": "null"
                }
              ]
            },
            "finished_at": {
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
            "tool_name",
            "execution_id",
            "status",
            "input_preview",
            "output_preview",
            "resources",
            "exit_code",
            "started_at",
            "finished_at"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "schema_version",
        "card_id",
        "session_id",
        "locator",
        "revision",
        "summary",
        "raw_resource",
        "type",
        "body"
      ],
      "additionalProperties": false
    },
    "FileDiffCard": {
      "type": "object",
      "properties": {
        "schema_version": {
          "const": 1
        },
        "card_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "summary": {
          "type": "string",
          "maxLength": 256
        },
        "raw_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "type": {
          "const": "FileDiffCard"
        },
        "body": {
          "type": "object",
          "properties": {
            "files": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "path": {
                    "type": "string",
                    "maxLength": 1024,
                    "pattern": "^(?!/)(?![A-Za-z]:)(?!.*(?:^|/)\\.\\.(?:/|$))[^\\x00-\\x1f\\\\]+$"
                  },
                  "old_path": {
                    "anyOf": [
                      {
                        "type": "string",
                        "maxLength": 1024
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "status": {
                    "enum": [
                      "added",
                      "modified",
                      "deleted",
                      "renamed"
                    ]
                  },
                  "language": {
                    "anyOf": [
                      {
                        "type": "string",
                        "maxLength": 64
                      },
                      {
                        "type": "null"
                      }
                    ]
                  },
                  "hunks": {
                    "type": "array",
                    "items": {
                      "type": "object",
                      "properties": {
                        "old_start": {
                          "type": "integer",
                          "minimum": 0,
                          "maximum": 2147483647
                        },
                        "old_lines": {
                          "type": "integer",
                          "minimum": 0,
                          "maximum": 2147483647
                        },
                        "new_start": {
                          "type": "integer",
                          "minimum": 0,
                          "maximum": 2147483647
                        },
                        "new_lines": {
                          "type": "integer",
                          "minimum": 0,
                          "maximum": 2147483647
                        },
                        "lines": {
                          "type": "array",
                          "items": {
                            "type": "object",
                            "properties": {
                              "kind": {
                                "enum": [
                                  "context",
                                  "add",
                                  "remove"
                                ]
                              },
                              "text": {
                                "type": "string",
                                "maxLength": 2048
                              }
                            },
                            "required": [
                              "kind",
                              "text"
                            ],
                            "additionalProperties": false
                          },
                          "maxItems": 200,
                          "minItems": 0
                        }
                      },
                      "required": [
                        "old_start",
                        "old_lines",
                        "new_start",
                        "new_lines",
                        "lines"
                      ],
                      "additionalProperties": false
                    },
                    "maxItems": 20,
                    "minItems": 0
                  }
                },
                "required": [
                  "path",
                  "old_path",
                  "status",
                  "language",
                  "hunks"
                ],
                "additionalProperties": false
              },
              "maxItems": 64,
              "minItems": 0
            },
            "truncated": {
              "type": "boolean"
            },
            "diff_resource": {
              "anyOf": [
                {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                },
                {
                  "type": "null"
                }
              ]
            }
          },
          "required": [
            "files",
            "truncated",
            "diff_resource"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "schema_version",
        "card_id",
        "session_id",
        "locator",
        "revision",
        "summary",
        "raw_resource",
        "type",
        "body"
      ],
      "additionalProperties": false
    },
    "ArtifactCard": {
      "type": "object",
      "properties": {
        "schema_version": {
          "const": 1
        },
        "card_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "summary": {
          "type": "string",
          "maxLength": 256
        },
        "raw_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "type": {
          "const": "ArtifactCard"
        },
        "body": {
          "type": "object",
          "properties": {
            "filename": {
              "type": "string",
              "maxLength": 255,
              "pattern": "^[^/\\\\\\x00-\\x1f]+$"
            },
            "resource": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            "preview_kind": {
              "enum": [
                "text",
                "image",
                "none"
              ]
            },
            "description": {
              "type": "string",
              "maxLength": 1024
            }
          },
          "required": [
            "filename",
            "resource",
            "preview_kind",
            "description"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "schema_version",
        "card_id",
        "session_id",
        "locator",
        "revision",
        "summary",
        "raw_resource",
        "type",
        "body"
      ],
      "additionalProperties": false
    },
    "ApprovalDialog": {
      "type": "object",
      "properties": {
        "schema_version": {
          "const": 1
        },
        "card_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "summary": {
          "type": "string",
          "maxLength": 256
        },
        "raw_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "type": {
          "const": "ApprovalDialog"
        },
        "body": {
          "type": "object",
          "properties": {
            "approval_id": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
            },
            "scope_text": {
              "type": "string",
              "maxLength": 2048
            },
            "choices": {
              "type": "array",
              "items": {
                "enum": [
                  "allow_once",
                  "deny"
                ]
              },
              "maxItems": 2,
              "minItems": 2,
              "uniqueItems": true
            },
            "expires_at": {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
            },
            "state": {
              "enum": [
                "pending",
                "allow_once",
                "denied",
                "expired",
                "cancelled"
              ]
            }
          },
          "required": [
            "approval_id",
            "scope_text",
            "choices",
            "expires_at",
            "state"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "schema_version",
        "card_id",
        "session_id",
        "locator",
        "revision",
        "summary",
        "raw_resource",
        "type",
        "body"
      ],
      "additionalProperties": false
    },
    "FallbackRawCard": {
      "type": "object",
      "properties": {
        "schema_version": {
          "const": 1
        },
        "card_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "summary": {
          "type": "string",
          "maxLength": 256
        },
        "raw_resource": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
            },
            {
              "type": "null"
            }
          ]
        },
        "type": {
          "const": "FallbackRawCard"
        },
        "body": {
          "type": "object",
          "properties": {
            "provider_type": {
              "type": "string",
              "maxLength": 128
            },
            "reason": {
              "enum": [
                "unsupported",
                "invalid",
                "oversized",
                "capability_unavailable"
              ]
            },
            "text_preview": {
              "type": "string",
              "maxLength": 4096
            }
          },
          "required": [
            "provider_type",
            "reason",
            "text_preview"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "schema_version",
        "card_id",
        "session_id",
        "locator",
        "revision",
        "summary",
        "raw_resource",
        "type",
        "body"
      ],
      "additionalProperties": false
    },
    "ApprovalDecision": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "expected_revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "decision": {
          "enum": [
            "allow_once",
            "deny"
          ]
        }
      },
      "required": [
        "operation_id",
        "expected_revision",
        "decision"
      ],
      "additionalProperties": false
    },
    "Card": {
      "oneOf": [
        {
          "$ref": "#/$defs/ToolExecutionCard"
        },
        {
          "$ref": "#/$defs/FileDiffCard"
        },
        {
          "$ref": "#/$defs/ArtifactCard"
        },
        {
          "$ref": "#/$defs/ApprovalDialog"
        },
        {
          "$ref": "#/$defs/FallbackRawCard"
        }
      ]
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/ToolExecutionCard"
    },
    {
      "$ref": "#/$defs/FileDiffCard"
    },
    {
      "$ref": "#/$defs/ArtifactCard"
    },
    {
      "$ref": "#/$defs/ApprovalDialog"
    },
    {
      "$ref": "#/$defs/FallbackRawCard"
    },
    {
      "$ref": "#/$defs/ApprovalDecision"
    },
    {
      "$ref": "#/$defs/Card"
    }
  ]
}
```
