# CTR-07 · 持久 tmux 控制通道、原子帧与物理滚动

> 版本 1.0.0；关联 REQ-05.1～05.5、REQ-03.3。能力 terminal_stream_v2；现有 terminal binary v1 保留，见 [矩阵](../TRACEABILITY-MATRIX.md)。

## CTR-07.1 · 常驻 tmux -C 与资源所有权

每个被服务端管理且有订阅的 tmux socket 建立一个只属于该 socket 的持久 control-mode **命令**连接，按需要选择现存 session。不能每次按键/滚轮/探测都 fork tmux。跨 session 的命令可用该 socket 内精确 pane_id 定位；socket 不同不可混用 target。不同 socket 同 pane 编号不代表同一 pane。客户端只用 session_id，socket 绝对路径不出主机。

**输出范围不能猜测**：tmux -C 的 %output 不是整个socket所有session的输出广播。本轮已在自检隔离socket的tmux3.7c复现：附着alpha可见alpha输出但不可见beta输出，收据见 [control-scope证据](../examples/tmux-control-scope.json)。因此本契约只用-C做持久命令/元数据通道，并启用no-output；终端字节复用既有按pane单一pipe-pane输出桥与快照，不切成-C全局输出假订阅。每pane只在首次订阅时建立一次共享输出桥，最后离开释放，不每手势重启；桥接进程不能每个字节/事件派生子进程。后续若用-C取代pipe，必须改为每(socket,tmux-session)足量输出订阅并重新验性能，不能在本契约下悄悄替换。

下列是有效命令，不是伪代码；环境变量由隔离运行器从已验证目标设置，**不得在本次文档交付中执行到生产**：

```bash
: "${CORRAL_TMUX_SOCKET:?explicit private socket required}"
: "${CORRAL_TMUX_SESSION:?existing target session required}"
unset TMUX
tmux -S "$CORRAL_TMUX_SOCKET" -C attach-session -f ignore-size,no-output -t "$CORRAL_TMUX_SESSION"
```

服务实现用 argv 数组 exec，不经过 shell；启动后查询该 control client 所属 socket/session 并与预期精确比较，任何默认 socket 回退立即关闭本次连接。不能用 attach -d/-x、new-session 或 respawn 改动外部会话。ignore-size 防控制客户端参与尺寸竞争，no-output 避免无关控制客户端输出和现有pipe双投；程序化 resize 仍按显式客户端请求进行。支持版本需实际探测 `-C`/ignore-size/no-output，最低目标 tmux 3.3；不支持则公布缺失能力，不能偷偷回到每事件 fork。当前环境已读 tmux 3.7c man page 确认旗标存在，不代表目标主机已测兼容。

Control mode 按 tmux 文本协议解析：`%begin time command-number flags`、`%end time command-number flags`、`%error time command-number flags` 为命令块，异步 `%output %pane escaped-data` 原生格式中的八进制 `\ooo` 可还原 raw bytes，但canonical命令连接no-output模式下它不承担终端数据源；出现意外输出只记录协议诊断并丢弃，不与pipe数据合并造成重复。跨 read 保存行缓冲，先区分控制记录再反转义，拒绝 malformed/超长记录。不能把任意 `%output` 文本当可执行命令。

每连接命令队列 ≤64 条/256KiB，单条 ≤16KiB；**同一时刻只发一个有响应的 tmux 命令**，以 command-number 关联 begin/end，异步元数据通知单独分发；终端输出只从本pane输出桥取得。单条 3s 超时后不能继续沿错位解析，先封闭写入与对账，再重建通道。控制记录单行解码前≤1MiB，超界标该流缺口并重同步，不无限等换行。raw 输入采用受控 send-keys -H：具体编码为两位十六进制字节 token（`00`..`ff`），每命令最多256字节；可打印文本也可用同一路径，避免命令解释。长粘贴分块并保持原子顺序预算，不开启第二写者。tmux 命令参数必须按 tmux 自身 quoting 规则编码，绝不以用户原文拼接分号、换行或格式串。

| 控制通道状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Disconnected | 首个订阅 | socket/target均已验证 | 启动唯一control client，开启3s自检预算 | Connecting |
| Connecting | 初始化命令成功 | begin/end匹配且socket自检通过 | 启用命令队列 | Attached |
| Connecting | 3s超时/自检失败 | 未成功附着 | 停本client，拒绝订阅，不再调用未知socket | Disconnected |
| Attached | %error | command-number匹配 | 仅结束该命令并回报失败，继续解析 | Attached |
| Attached | EOF/%exit/超时/非法块 | 本control通道失效 | 立即停写，未决结果标unknown并查账 | Desynced |
| Desynced | 本client关闭并wait完成 | 无未回收子进程 | 清通道句柄，不动用户tmux server | Disconnected |
| Attached | 最后订阅离开 | 引用计数精确归零 | 开始5s收尾预算，停止新命令 | Closing |
| Closing | 关闭并wait完成 | 本client已退出 | 清句柄；新订阅从Disconnected重新启动 | Disconnected |

所有未列事件拒绝；Closing的新订阅只排一个重新打开意图，不复用半关闭句柄，不悄悄回退到默认socket。

最后订阅离开 5s 后关闭自身 control client（用户可配置常驻时只维持一个空闲进程）；显式退出要关闭 stdin、等待 ≤3s、必要时终止**本服务创建**的 control 子进程并 wait 回收，不能 kill tmux server 或用户 Provider。全 socket 监听有界，最多64，达界返回 BACKPRESSURE，不无界派生。

## CTR-07.2 · 快照、鼠标种子与 CSI ?2026 屏障

terminal_subscribe 先解析 session_id 对应的真实 instance/pane，验证目标尺寸与实际 `(cols,rows)`；尺寸相同必须走免 resize fast path。初始快照与订阅登记、输出水位要线性化：获取一致 snapshot_seq，HTTP 快照包含该点以前全部状态，先发 terminal_ready 再推 seq>snapshot_seq 的 delta，不能将初始 capture 与 pipe 的区间重复/遗漏。

TerminalReady 同时播种 alt_screen、mouse_tracking（none/1000/1002/1003 互斥最高生效模式）、mouse_sgr 与 synchronized_output；从服务端可靠终端状态/模式查询取得，不从截屏颜色猜。不能确认鼠标状态时必须 none 并请求重新同步，不让“有时能点”依赖客户端刚好看过模式设置字节。后续 ANSI 增量实时更新模式。鼠标模式存在时按原生应用发送鼠标/滚轮；不接管时本地历史滚动；替代屏缺少历史记录必须明确边界。

DEC synchronized output 是字节 `ESC [ ? 2 0 2 6 h` 开始、`ESC [ ? 2 0 2 6 l` 结束；ANSI 解析器必须支持任意传输分片，不能正则每块单独找结束。它是显示原子屏障，**不是“resize 后排版正确”的证明**。

| 渲染状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Visible | ?2026h | 当前 stream 连续 | 开始离屏事务，设 50ms/1MiB 上限 | Atomic |
| Atomic | 普通 bytes | 未超预算 | 更新离屏终端状态，继续接收输入但不显示中间帧 | Atomic |
| Atomic | 再次 ?2026h | DEC 是布尔模式而非嵌套计数 | 保持同事务，不无限重置 timer | Atomic |
| Atomic | ?2026l | stream 连续且事务完整 | 单次呈现离屏网格 | Visible |
| Visible | 孤立 ?2026l | 无 Atomic | 只更新模式关闭，不能放行旧 resize 等待 | Visible |
| Atomic | 50ms 到或1MiB界 | 末尾未到 | 保留上一完整可见帧，丢弃未提交离屏事务并标 stale；请求有界完整快照，绝不呈现半帧 | Recovering |
| Recovering | 合法快照/完整同步帧 | 目标 stream/尺寸/水位匹配 | 原子换网格，清缺口标记 | Visible |
| 任意 | seq缺口/流重置 | 数据不连续 | 停增量应用，取快照，不让半片恢复 | Recovering |

resize 每次独立 geometry generation；只有发生在这次 resize 生效之后开始、在正确 generation 内完成的同步帧，且读回实际 pane `(cols,rows)` 等于请求时，才可作为 fresh frame 证据。跨 resize 之前已开始的2026块、旧 end、尺寸不匹配、其他订阅输出不能放行；预算内得不到证明时走明确 fallback 快照并记录 degraded，不无限等。原子事务到1MiB时不能分配更多；保留上一已提交可见帧而不是露出半帧，输入通道不被屏障阻塞。恢复3s内无可证完整快照则给出可见重同步失败/重试状态，不无限冻结且不假称修复。

## CTR-07.3 · 输入、触控、滚轮背压与状态机

TerminalInput.input_id 是业务幂等 ID；terminal_stream_id 必须匹配当前实例。bytes 解码 ≤8192字节，UTF-8 不强制（终端本来接受控制字节）；schema base64 正确后仍检查解码长度。坐标为零起点 cell，执行时 `x<cols,y<rows`；服务端转 SGR 鼠标时才加1。button 0/1/2 表示左/中/右，wheel delta_rows 正值表示向历史上方滚，负值向下；零值不发送。仅使用服务端已确认鼠标模式下合法编码，旧模式退化不可伪造点击。

- 每设备/会话终端输入只允许 **一个在途 input 等 input_ack**；键入可在本地16ms窗口合并为一个 bytes（保持顺序），在途之外总缓冲 ≤8192字节/128事件。达到边界显示“连接忙/未发送”，不能丢已承诺发送的字符或无界堆积。
- Pointer维护last_confirmed坐标、唯一inflight目标和latest槽；move用 latest-wins **一个槽**，不是队列；DOWN、UP 是不可合并屏障。必须先等 DOWN applied，再发最新 move；UP 之前强制 flush 最新 move 并等其确认，再发 UP。不能把 UP 越过最后位置；收到 UP 后不继续发送旧 move。
- Wheel 合并为**代数累积距离**，保留小数行残量，不是最新坐标覆盖；同方向积累、反方向相消，单个待发累计上限24行，每帧最多发送已积累的整数部分。超过24行的过载部分明确丢弃为触控背压并取消惯性，不能排成长队；不得把这种允许合并的手势规则用于键盘字符。
- input_ack.applied 才开放下一槽；not_applied 给用户失败并停止该手势；unknown/3s 无回执停止后续手势，按 CTR-02 对账，不盲重发。服务端记录本连接已经按下的按钮，断连/退订在确认对应 down 生效后，向同实例发送一次安全 release 以免拖动卡住；不能将 synthetic release 映射到已换 instance 的 pane。

| 手势状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Idle | DOWN | 连接可写、无其他在途输入 | 发送 DOWN | DownPending |
| DownPending | MOVE | DOWN尚未applied | 只覆盖单槽位置 | DownPending |
| DownPending | UP | DOWN尚未applied | 结束标记=true；用UP最终坐标覆盖单槽，若等于在途DOWN坐标则清槽 | DownPending |
| DownPending | applied ACK | 对应ID且单槽有move | 发该最新位置，保留结束标记 | MovePending |
| DownPending | applied ACK | 对应ID、无move且已有结束标记 | 发UP | UpPending |
| DownPending | applied ACK | 对应ID、无move且无结束标记 | 等下一用户事件 | Dragging |
| Dragging | MOVE | 无在途输入 | 发最新位置 | MovePending |
| MovePending | MOVE | 当前 move 在途 | 只覆盖单槽 | MovePending |
| MovePending | UP | 当前move在途 | 结束标记=true；用UP最终坐标覆盖单槽，若等于在途move目标则清槽，禁止发送旧槽坐标 | MovePending |
| MovePending | applied ACK | 对应ID且单槽有新move | 发最新位置，不越过结束屏障 | MovePending |
| MovePending | applied ACK | 对应ID、单槽空且已有结束标记 | 发UP | UpPending |
| MovePending | applied ACK | 对应ID、单槽空且无结束标记 | 等下一用户事件 | Dragging |
| Dragging | UP | 无在途move且抬起坐标不同于已确认坐标 | 记录结束标记，先发最终位置 | MovePending |
| Dragging | UP | 无在途move且抬起坐标等于已确认坐标 | 直接发UP | UpPending |
| UpPending | applied ACK | ID 对应 | 清槽/结束标记 | Idle |
| 任意非 Idle | not_applied/unknown/断路 | 输入结果未成功 | 停惯性、清未发送 move；对账并由服务端兜底 release | Cancelled |
| Cancelled | 已对账/新手势 | 没有仍生效的旧 drag | 新 gesture_id，不重放旧队列 | Idle |

滚轮只有 Idle/WaitingAck 两态：WaitingAck 中只累加有界残量，ACK 后取整发下一条；手指离开停止采样，惯性可继续有界产生增量，取消/过载立即清它。新 DOWN 必须等待已发 wheel 的结果，不能绕过单在途。

## CTR-07.4 · 可移植阻尼参数（客户端物理单位）

本地历史惯性不发网络输入；应用鼠标滚轮惯性才走上述背压。三端以逻辑 dp 为距离、秒为时间，Desktop pixel/point 通过设备 scale 归一，不能把滚轮设备的离散 notch 误当屏幕像素。

默认连续惯性模型为 `dv/dt = -8 v`，故真实一帧 Δt 的精确积分：`v_next = v * exp(-8*Δt)`，`Δx = v * (1-exp(-8*Δt))/8`。阻尼常数 8 s^-1；初速度用末80ms至少3个触点的最小二乘位置斜率，夹到 ±4000dp/s；不足3点不启动惯性。停止条件：|v|<15dp/s、持续≥1.5s、触达历史边界、新触点、过载、断线任一成立。帧间隔>100ms 视为暂停并停止惯性，不能恢复时补算巨大位移。

本地 scroll offset 使用浮点 dp，绘制时才舍入；滚轮发送以实测 row_height_dp 转行并积累小数残量。手指反向立即取消旧惯性再采样；边界默认 clamp，不把越界回弹距离发到远端。系统 reduced-motion 设置关闭惯性/动效但不改变输入次序。参数更改属于本契约版本变更，不能三端各用任意厂商默认导致不同背压行为。

## CTR-07.5 · 多端几何、收尾与错误

Presence 的 mobile_count=android_count+ios_count，has_mobile 严格等于 mobile_count>0；首次成功订阅立即返回最新事实。订阅只有在正确快照交付进入发送路径后登记；早期失败不得泄漏 presence/pipe/geometry 引用。退订、断连、同连接替换订阅均幂等减少一次。桌面收到 has_mobile=true 时停止主动 resize，以左下对齐展示移动尺寸；false 时可按自身 viewport 请求 resize。**服务端不加尺寸权利锁/租约，也不因客户端类型拒绝合法 resize**；安全、schema、授权检查仍需执行。

retain_pane_size 沿用现有行为：全局或离开订阅曾显式 true 时最后离开不还原尺寸；false 则按当前基线恢复宿主原尺寸。必须记录是否驻留/恢复、来源、请求/实测行列、generation 与判断结果。健康同尺寸重订不做 resize、不等 SIGWINCH；不能因新 control client 自己的大小干扰尺寸。

输入 unknown 用 INPUT_UNKNOWN，队列满 BACKPRESSURE，目标已变 STALE_EPOCH，不支持模式 UNSUPPORTED_CAPABILITY。退出只清自己的订阅和持久 control client，不杀生产用户会话。空闲5min/高频手势/断网/多端/跨分片2026/不匹配几何必须分别验收；仅模拟 shell 不能代表 alt-screen Agent TUI。

## 完整 JSON Schema

[terminal.schema.json](schemas/terminal.schema.json)；完整 envelope 及权限/回执语义按 CTR-03。

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://corral.dev/contracts/v1/terminal.schema.json",
  "title": "Corral common v1: terminal",
  "$defs": {
    "TerminalSubscribe": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "cols": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        },
        "rows": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        },
        "client_type": {
          "enum": [
            "android",
            "ios",
            "desktop"
          ]
        },
        "retain_pane_size": {
          "type": "boolean"
        },
        "after_cursor": {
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
        "cols",
        "rows",
        "client_type",
        "retain_pane_size",
        "after_cursor"
      ],
      "additionalProperties": false
    },
    "Presence": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "android_count": {
          "type": "integer",
          "minimum": 0,
          "maximum": 1024
        },
        "ios_count": {
          "type": "integer",
          "minimum": 0,
          "maximum": 1024
        },
        "desktop_count": {
          "type": "integer",
          "minimum": 0,
          "maximum": 1024
        },
        "mobile_count": {
          "type": "integer",
          "minimum": 0,
          "maximum": 2048
        },
        "has_mobile": {
          "type": "boolean"
        }
      },
      "required": [
        "session_id",
        "android_count",
        "ios_count",
        "desktop_count",
        "mobile_count",
        "has_mobile"
      ],
      "additionalProperties": false
    },
    "TerminalReady": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "terminal_stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "snapshot_seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "snapshot": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Blob"
        },
        "cols": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        },
        "rows": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        },
        "alt_screen": {
          "type": "boolean"
        },
        "mouse_tracking": {
          "enum": [
            "none",
            "1000",
            "1002",
            "1003"
          ]
        },
        "mouse_sgr": {
          "type": "boolean"
        },
        "synchronized_output": {
          "type": "boolean"
        },
        "presence": {
          "$ref": "#/$defs/Presence"
        }
      },
      "required": [
        "session_id",
        "terminal_stream_id",
        "snapshot_seq",
        "snapshot",
        "cols",
        "rows",
        "alt_screen",
        "mouse_tracking",
        "mouse_sgr",
        "synchronized_output",
        "presence"
      ],
      "additionalProperties": false
    },
    "TerminalDelta": {
      "type": "object",
      "properties": {
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "terminal_stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "seq": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/Hex64"
        },
        "data_b64": {
          "type": "string",
          "maxLength": 10924,
          "pattern": "^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$"
        }
      },
      "required": [
        "session_id",
        "terminal_stream_id",
        "seq",
        "data_b64"
      ],
      "additionalProperties": false
    },
    "TerminalInput": {
      "type": "object",
      "properties": {
        "input_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "terminal_stream_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "action": {
          "oneOf": [
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "bytes"
                },
                "data_b64": {
                  "type": "string",
                  "maxLength": 10924,
                  "pattern": "^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$"
                }
              },
              "required": [
                "kind",
                "data_b64"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "pointer"
                },
                "phase": {
                  "enum": [
                    "down",
                    "move",
                    "up"
                  ]
                },
                "gesture_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
                },
                "button": {
                  "type": "integer",
                  "minimum": 0,
                  "maximum": 2
                },
                "x": {
                  "type": "integer",
                  "minimum": 0,
                  "maximum": 999
                },
                "y": {
                  "type": "integer",
                  "minimum": 0,
                  "maximum": 999
                }
              },
              "required": [
                "kind",
                "phase",
                "gesture_id",
                "button",
                "x",
                "y"
              ],
              "additionalProperties": false
            },
            {
              "type": "object",
              "properties": {
                "kind": {
                  "const": "wheel"
                },
                "gesture_id": {
                  "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
                },
                "delta_rows": {
                  "type": "integer",
                  "minimum": -120,
                  "maximum": 120
                }
              },
              "required": [
                "kind",
                "gesture_id",
                "delta_rows"
              ],
              "additionalProperties": false
            }
          ]
        }
      },
      "required": [
        "input_id",
        "session_id",
        "terminal_stream_id",
        "action"
      ],
      "additionalProperties": false
    },
    "InputAck": {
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
        },
        "applied_bytes": {
          "type": "integer",
          "minimum": 0,
          "maximum": 8192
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
        }
      },
      "required": [
        "input_id",
        "status",
        "applied_bytes",
        "error"
      ],
      "additionalProperties": false
    },
    "TerminalResize": {
      "type": "object",
      "properties": {
        "operation_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "session_id": {
          "$ref": "https://corral.dev/contracts/v1/common.schema.json#/$defs/UUID"
        },
        "cols": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        },
        "rows": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000
        }
      },
      "required": [
        "operation_id",
        "session_id",
        "cols",
        "rows"
      ],
      "additionalProperties": false
    },
    "TerminalUnsubscribe": {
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
    }
  },
  "anyOf": [
    {
      "$ref": "#/$defs/TerminalSubscribe"
    },
    {
      "$ref": "#/$defs/Presence"
    },
    {
      "$ref": "#/$defs/TerminalReady"
    },
    {
      "$ref": "#/$defs/TerminalDelta"
    },
    {
      "$ref": "#/$defs/TerminalInput"
    },
    {
      "$ref": "#/$defs/InputAck"
    },
    {
      "$ref": "#/$defs/TerminalResize"
    },
    {
      "$ref": "#/$defs/TerminalUnsubscribe"
    }
  ]
}
```
