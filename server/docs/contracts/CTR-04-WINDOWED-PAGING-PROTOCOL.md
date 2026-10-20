# CTR-04 · conversation_window_v1、定位器与阅读状态机

> 版本 1.0.0；关联 REQ-03.1～03.5、REQ-06.3、REQ-07.1/07.4。能力 `conversation_window_v1`，不是 legacy `conversation_v1` 的重命名。反向映射见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-04.1 · 坐标、不变量与窗口请求

会话 `session_id` 是主机分配的 opaque UUID；同一会话恢复保持不变。分支 clone 分配新的 session_id，并记录 parent_session_id/parent_locator。pane ref 是运行实例的内部映射，不是会话身份。

两个不同坐标均为固定 16 位小写 Hex（unsigned 64-bit big-endian 的文本表示），**不得互换**：
- `locator` 是会话内可见条目的稳定递增排序键，首次插入从 `0000000000000001` 起，删除不重用；更新同条目的 locator 不变、revision 增加。空洞允许，按 unsigned 比较而非相减推导条数。
- `seq` 是某个 stream_id 的持久事件序号（append/replace/delete），从 1 起连续；`0000000000000000` 仅表示尚未应用事件。重启读取原持久 stream_id；破坏性重建/切换到不可连续数据必须新 stream_id，并显式 reset。

禁止 JavaScript Number 承载这些值；使用原始定长字符串或 uint64/BigInt。定宽字符串比较与数值排序一致；非法宽度/大小写返回 CURSOR_INVALID。溢出不得回绕，用新 stream_id 完整重建并 reset；会话 locator 空间耗尽须停止追加并显式建新会话，不悄悄改旧 locator。

| HTTP | 请求 | 成功 | 规则 |
|---|---|---|---|
| POST `/v1/conversations/{session_id}/window` | WindowRequest，body session_id 必须等 path | 200 WindowResponse | read scope、同工作区；最大 1MiB 响应 |
| GET `/v1/conversations/{session_id}/items/{locator}` | 无正文 | 200 ConversationItem | 大正文/卡片引用 Blob；不存在 404，已清理 410 |

WindowRequest 全字段必填，首次 `stream_id=null, snapshot_token=null`；后续翻页必须使用返回的二者。`tail` 取最新 limit 条；`before` 严格小于 locator、`after` 严格大于、`around` 包含目标（目标存在时），前后按条数尽量各半，奇数余量给较早侧。所有响应 items 按 locator 升序。首次可读窗口固定 `limit=32,max_bytes=65536`（热开后台刷新同样预算），图片/全文在首可读帧后按需取，不能用1MiB首屏去兑现20Mbps网络的100ms目标；后续用户翻页才可扩大预算。`limit` 1..100，max_bytes 4096..1048576 是完整编码响应预算，实际可少于 limit，但不能悄悄省略位于窗口内部的记录。

单条内容超过内联预算转 resource，并携带最多2048字符的真实内容片段 `preview_text`（至少1字符）及 `preview_complete`；片段来自允许披露的真实正文/卡片摘要，不是占位文本，不为画首屏再等一次全文下载。未知 rich card 规范化为 FallbackRawCard；任何 item 必须能通过资源化及缩短片段缩到 4KiB 响应元数据预算内，否则 RESOURCE_TOO_LARGE 明确失败。`before/after` 是返回首/末条定位器；空窗口二者 null。has_before/has_after 以同 snapshot 的真实存在性判断，不用“返回数等于 limit”猜。tail_locator 是该 snapshot 尾部 locator，不是最新 WS 的尾部。

## CTR-04.2 · 首屏一致性与增量接续

1. 服务端从持久索引取得逻辑一致快照 H（事件 high-watermark），窗口只包含 H 及以前的已提交投影。返回 snapshot_seq=H、60s TTL 的 opaque snapshot_token，绑定 client/host/session/stream/H。无需为每请求复制整个历史。
2. 窗口查询必须索引定位 O(log N + page size)，不扫描/重放整会话，不每页启动 Provider 或读完整 JSONL。热开客户端先画自己的窗口，并标记待更新；冷开也仅请求最近窗口。
3. 客户端拿到窗口后发送 window_subscribe，after_seq=H、stream_id 与 snapshot_token 匹配。服务器原子注册订阅与追赶 H+1；先发 window_ready，再按连续 seq 回放。追赶期间新事件有界排队，不能在“读快照”和“订阅”之间丢事件。
4. 相同 stream 且 H 仍可追赶时 reset=false；H 比 retained_from_seq-1 更旧或 stream 不同，则 reset=true，停止旧流并请求新窗口。token 到期返回 STREAM_RESET，重新取窗口，不能拼接不同 H 的分页。
5. 同 snapshot_token 的后续页仍读 H，不包含并发新增/修改。历史剪除若使该快照不可服务，返回 HISTORY_GONE；不得返回一个混合新旧数据的“近似页”。token 到期但客户端正在 Reading 时，重新以原锚点请求 around，新 token 只更新可见邻域，不自动跳底。
6. window_event 为可持久化语义事件；超大事件经 event_ref 逐序取回，取回前不能确认它后面的 seq。事件 item.locator/revision 必须等于外层，replace revision 必须增加，delete 产生更高 revision 墓碑。重送 seq≤已应用连续游标忽略；seq>last+1 触发补齐或 reset，不直接越过缺口。

## CTR-04.3 · Follow / Reading 严格视口状态机

每个会话保存 `ReadAnchor`（本地数据，不发送到 Provider）：锚定首个可见 item locator 与其相对顶部 offset_dp，而不是数组 index 或累计绝对高度。用户草稿单独持久化，不随投影 reset 删除。

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Opening | 有本地缓存 | host/session/stream 归属匹配 | 立即绘制；恢复保存的锚点或尾部 | Follow 或 Reading |
| Opening | 首窗口返回 | 无缓存或需刷新 | 原子安装窗口；默认尾部 | Follow |
| Follow | 新 append/replace | 用户未开始向上手势 | 更新可见窗口；布局完成后尾部对齐 | Follow |
| Follow | 向上滚动/选择文本 | 可见尾部离开 ≥1 行，或用户主动选择 | 固定首可见条目+偏移，停止强制对齐 | Reading |
| Reading | 新事件/卡片高度变化 | session/stream 匹配 | 更新数据；布局前后补偿锚点；累计未读，不跳底 | Reading |
| Reading | 请求早一页 | 接近本地窗口顶，未在途 | 同快照 before；只一个方向一个在途 | Reading |
| Reading | 早页返回 | token/session/代次仍匹配 | 去重并插入；恢复原锚点/偏移 | Reading |
| Reading | 手动回到尾部/点回到底部 | 用户明确动作或真实触达尾部阈值 ≤1 行且手势结束 | 清未读，对齐尾部 | Follow |
| Follow/Reading | 暂离/断网 | 本地有可见投影 | 保存锚点和连续 cursor，不清草稿 | Suspended |
| Suspended | 恢复 | 原 stream 可增量 | 先画旧窗口，追赶；保留原 Follow/Reading | 原状态 |
| 任意 | stream reset/锚点被清理 | 已证明旧数据不连续或锚点不存在 | 原子换窗口；Reading 选最近仍保留的邻项并显示边界；无邻项取尾部 | Reading 或 Follow |

未读数是“离开尾部后新增的可见条目数”，replace 不重复增加。Reading 时不为不在缓存的每个 append 拉完整正文，只更新尾部计数/摘要。终端 Follow 与此类似但使用自己的 terminal stream，不与会话 locator 混用。

## CTR-04.4 · 有界资源与历史保留

客户端每会话驻留最多 1000 条或 8MiB 解码内容（先到者），可见锚点及相邻窗口优先；大正文流式加载/释放。所有主机合计持久缓存默认 256MiB LRU，单项大正文不强行缓存；草稿与未确认动作不参与 LRU 删除。缓存 key 包含 host_id/session_id/stream_id，旧构建缓存需版本校验。

主机完整会话与原始内容在持久存储，不依赖有限 tmux scrollback。新建会话默认不设按条数截断；磁盘预算与保留政策必须由用户/管理员可见设置，达到磁盘边界返回 STORAGE_FULL，不谎称“无限”。若未启用历史录制，返回 history_complete=false、retained_from_locator，不能回填不存在的过去。清理必须留下可区分的 HISTORY_GONE 边界；对已归档会话同样适用，不允许后台静默抹掉分支祖先关系。

默认 index/投影查询单次 CPU 预算 20ms（受控本机档位），首屏总目标见 REQ-03；任何索引补建不阻塞已有缓存首屏，也不能在每次进入会话同步重建全库。首次迁移旧历史需要离线可查进度，不声称已达性能 SLO。

## CTR-04.5 · 错误、恢复与验收断言

- read 超时 3s，翻页显示可重试状态；3s 是反馈边界，不是允许阻塞 UI 线程。过期 token/旧 stream 用 reset；未授权 403；锚点清理 410；不存在 404。恢复方案不得把 cursor 错误降级为全量 WS 重放。
- payload `item` 对 append/replace 必需、delete 禁止；seq 每次持久提交后才广播；收到事件不等于已应用。连续 cursor 和本地投影必须在同一事务保存，崩溃不能留下“游标已超前、内容未落地”。
- 三档规模、并发更新时跨页、删除当前锚点、单条超大输出、token 到期、乱序/重复/缺口、断网恢复必须测试。布局证据必须区分第一可读帧与布局稳定帧；schema 绿不是 <100ms 的证明。
- 改产品实现仍须先复现现状问题，再动代码；本轮只有契约/校验，不改当前终端和会话运行链路。

## 完整 JSON Schema

[paging.schema.json](schemas/paging.schema.json)，read-anchor 是客户端持久化记录，其余按端点或 wire 类型选择 `$defs`。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/paging.schema.json",
  "title": "Corral common v1: paging",
  "$defs": {
    "WindowRequest": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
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
        "anchor": {
          "oneOf": [
            {
              "type": "object",
              "properties": {
                "mode": {
                  "const": "tail"
                }
              },
              "required": [
                "mode"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "mode": {
                  "enum": [
                    "before",
                    "after",
                    "around"
                  ]
                },
                "locator": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
                }
              },
              "required": [
                "mode",
                "locator"
              ],
              "additionalProperties": false
            }
          ]
        },
        "limit": {
          "type": "integer",
          "minimum": 1,
          "maximum": 100
        },
        "max_bytes": {
          "type": "integer",
          "minimum": 4096,
          "maximum": 1048576
        },
        "snapshot_token": {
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
        "session_id",
        "stream_id",
        "anchor",
        "limit",
        "max_bytes",
        "snapshot_token"
      ],
      "additionalProperties": false
    },
    "ConversationItem": {
      "type": "object",
      "properties": {
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "role": {
          "enum": [
            "user",
            "assistant",
            "system",
            "tool"
          ]
        },
        "created_at": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Timestamp"
        },
        "content": {
          "oneOf": [
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "text"
                },
                "text": {
                  "type": "string",
                  "maxLength": 4096
                }
              },
              "required": [
                "kind",
                "text"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "resource"
                },
                "resource": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
                },
                "preview_text": {
                  "type": "string",
                  "maxLength": 2048,
                  "minLength": 1
                },
                "preview_complete": {
                  "type": "boolean"
                }
              },
              "required": [
                "kind",
                "resource",
                "preview_text",
                "preview_complete"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "card"
                },
                "card": {
                  "$ref": "https://corral.dev/contracts/v1/surface.schema.json#/$defs/Card"
                }
              },
              "required": [
                "kind",
                "card"
              ],
              "additionalProperties": false
            }
          ]
        }
      },
      "required": [
        "locator",
        "revision",
        "role",
        "created_at",
        "content"
      ],
      "additionalProperties": false
    },
    "WindowResponse": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "snapshot_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "snapshot_token": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
        },
        "items": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/ConversationItem"
          },
          "maxItems": 100,
          "minItems": 0
        },
        "before": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "after": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "has_before": {
          "type": "boolean"
        },
        "has_after": {
          "type": "boolean"
        },
        "retained_from_locator": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "history_complete": {
          "type": "boolean"
        },
        "tail_locator": {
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
        "session_id",
        "stream_id",
        "snapshot_seq",
        "snapshot_token",
        "items",
        "before",
        "after",
        "has_before",
        "has_after",
        "retained_from_locator",
        "history_complete",
        "tail_locator"
      ],
      "additionalProperties": false
    },
    "WindowSubscribe": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "after_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "snapshot_token": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/OpaqueID"
        }
      },
      "required": [
        "session_id",
        "stream_id",
        "after_seq",
        "snapshot_token"
      ],
      "additionalProperties": false
    },
    "WindowReady": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "head_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "retained_from_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "reset": {
          "type": "boolean"
        }
      },
      "required": [
        "session_id",
        "stream_id",
        "head_seq",
        "retained_from_seq",
        "reset"
      ],
      "additionalProperties": false
    },
    "WindowEvent": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "kind": {
          "enum": [
            "append",
            "replace",
            "delete"
          ]
        },
        "locator": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "revision": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "item": {
          "$ref": "#/$defs/ConversationItem"
        }
      },
      "required": [
        "session_id",
        "stream_id",
        "seq",
        "kind",
        "locator",
        "revision"
      ],
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "enum": [
                  "append",
                  "replace"
                ]
              }
            }
          },
          "then": {
            "required": [
              "item"
            ]
          },
          "else": {
            "not": {
              "required": [
                "item"
              ]
            }
          }
        }
      ]
    },
    "WindowUnsubscribe": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        }
      },
      "required": [
        "session_id"
      ],
      "additionalProperties": false
    },
    "ReadAnchor": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "mode": {
          "enum": [
            "follow",
            "reading"
          ]
        },
        "locator": {
          "anyOf": [
            {
              "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
            },
            {
              "type": "null"
            }
          ]
        },
        "offset_dp": {
          "type": "number",
          "minimum": -100000,
          "maximum": 100000
        },
        "unread_count": {
          "type": "integer",
          "minimum": 0,
          "maximum": 2147483647
        }
      },
      "required": [
        "session_id",
        "mode",
        "locator",
        "offset_dp",
        "unread_count"
      ],
      "additionalProperties": false
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/WindowRequest"
    },
    {
      "$ref": "#/$defs/ConversationItem"
    },
    {
      "$ref": "#/$defs/WindowResponse"
    },
    {
      "$ref": "#/$defs/WindowSubscribe"
    },
    {
      "$ref": "#/$defs/WindowReady"
    },
    {
      "$ref": "#/$defs/WindowEvent"
    },
    {
      "$ref": "#/$defs/WindowUnsubscribe"
    },
    {
      "$ref": "#/$defs/ReadAnchor"
    }
  ]
}
```
