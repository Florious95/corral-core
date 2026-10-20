# Cursor ACP Go API v1 · 开发/盲测共同接口

> Sol裁定：基础包固定为 `server/internal/cursoracp`，Go package `cursoracp`。本文件冻结**导出接口与基础语义**，不是产品实现。不得为匹配测试私有实现而改接口；变更须先更新公开契约并由Leader统一交接。
>
> 本包只处理原生ACP所用的JSON-RPC/NDJSON与双向调用，不依赖Pi、WS、卡片或模型；1.1 profile定义另见 [版本契约](CTR-1.1-CURSOR-INTERACTIONS.md)。

## 1. 导出类型（规范定义）

```go
package cursoracp

import (
    "context"
    "encoding/json"
)

type Message struct {
    JSONRPC string          `json:"jsonrpc"`
    ID      json.RawMessage `json:"id,omitempty"`
    Method  string          `json:"method,omitempty"`
    Params  json.RawMessage `json:"params,omitempty"`
    Result  json.RawMessage `json:"result,omitempty"`
    Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
    Code    int64           `json:"code"`
    Message string          `json:"message"`
    Data    json.RawMessage `json:"data,omitempty"`
}

type ClientOptions struct {
    MaxFrameBytes  int
    OnRequest      func(context.Context, Message) (json.RawMessage, *RPCError)
    OnNotification func(context.Context, Message)
}
```

`RPCError`实现`error`接口，`Error() string`返回脱敏的code/message概述，不附Data正文。Message.ID/Result的nil表示字段缺失；`json.RawMessage("null")`表示显式null，二者不可混淆。`id=0`有效，禁止使用真假值判断id/result存在。

## 2. 构造函数与方法签名

| 导出项 | 精确签名 | 语义 |
|---|---|---|
| 常量 | `const MaxFrameBytes = 32 << 20` | 原生JSON帧字节上限，不包含结尾LF和可选CR，不是WS预算 |
| 纯解码 | `func Decode(data []byte) (Message, error)` | 一个完整JSON对象，不包含NDJSON分隔；允许首尾JSON空白，禁止尾随第二对象 |
| 纯编码 | `func Encode(message Message) ([]byte, error)` | 返回单对象、无末尾LF；JSONRPC为空时填2.0，其余值必须2.0 |
| Codec | `type Codec struct` | 内部字段不冻结；单reader，可并发调用Write |
| 构造Codec | `func NewCodec(reader io.Reader, writer io.Writer, maxFrameBytes int) (*Codec, error)` | 0用默认；范围1..MaxFrameBytes；nil或非法范围返回错误 |
| Codec读 | `func (c *Codec) Read() (Message, error)` | 任意read分片重组一个NDJSON帧；LF必需，CRLF合法；不静默跳过空行 |
| Codec写 | `func (c *Codec) Write(message Message) error` | 完整写出Encode对象+一个LF；处理short write，整帧互斥不交错 |
| Client | `type Client struct` | 具体字段不冻结；每个实例独立生命周期 |
| 构造Client | `func NewClient(transport io.ReadWriteCloser, options ClientOptions) (*Client, error)` | 启动持续reader/有界writer/回调分发；不启动Agent或模型 |
| RPC调用 | `func (c *Client) Call(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error)` | 自动分配非空字符串id；正确关联结果，原生error以*RPCError返回 |
| 通知 | `func (c *Client) Notify(ctx context.Context, method string, params json.RawMessage) error` | 不带id，无response等待；写入不代表模型效果已完成 |
| 通知前缀屏障（NF-01增量） | `func (c *Client) FlushNotifications(ctx context.Context) error` | 等待本次捕获的已入队notification前缀完成回调；不暂停reader，不是原生任务完成确认；精确语义见§5 |
| 结束 | `func (c *Client) Close() error` | 幂等关闭自身transport，解除阻塞读写与全部pending，不杀外部进程 |
| 结束信号 | `func (c *Client) Done() <-chan struct{}` | 关闭一次；Close或致命读写/解析错误后可等待 |
| 终结原因 | `func (c *Client) Err() error` | 活跃时nil；显式正常Close后为ErrClosed；异常保存原可判原因 |

表中的io指标准库`io`；未提供实现函数体不是允许变更签名的占位符。允许增加内部实现，不允许测试依赖未在此列出的导出项。

## 3. 必须提供的sentinel

`ErrInvalidMessage`、`ErrFrameTooLarge`、`ErrTruncatedFrame`、`ErrClosed`、`ErrBackpressure`、`ErrOutcomeUnknown`，均支持`errors.Is`。可以wrap具体原因，不能只字符串比较。

- Decode/Encode非法结构、无效UTF-8、重复JSON键（所有嵌套层级）、NaN、JSON数组、错误version：ErrInvalidMessage。
- 请求/通知有非空method；不能同时有result/error；response必须有id、无method/params，且恰有result或error。params若存在只能object/array，ACP业务层再限制为object。无params合法。envelope只允许Message列出的精确小写字段名，RPCError只允许code/message/data，大小写敏感、未知字段拒绝；params/result/data内部内容按JSON保真，不误拒ACP业务扩展。
- id为非空字符串（UTF-8≤128字节）或规范十进制int64，0有效；拒绝分数/指数型id和-0。关联/重复判断基于解码后的id类型与值，不以JSON转义的字面字节作不同id；等价字符串转义视为相同id。null id只允许error response的无法关联错误，不允许request/成功response。Code必须int64，message必须字符串。
- 干净EOF在没有剩余字节时返回io.EOF；EOF还有未以LF终结的字节返回ErrTruncatedFrame，即使该片段碰巧是合法JSON也不冒充完整帧。超长在积累阶段失败，不等LF或无限分配。
- Codec.Write使用标准JSON编码器转义字符串，不手工拼接用户JSON；Encode/Decode总长上限同MaxFrameBytes，Codec可再收紧。

## 4. Client并发、回调与取消

1. reader不可同步等待OnRequest/OnNotification完成。对反向request独立有界分发；notifications按接收顺序串行交付，不能丢帧、重排或把带id的request当notification。
2. OnRequest返回原生result或RPCError，库保留**原始id的类型和值**回一次（允许等价JSON转义，不要求编码字节相同）；两者均nil表示result=null，两者同时非nil回-32603而不执行额外动作。OnRequest=nil回-32601，不自动批准。Cursor已知计划/问卷必须由上层注册明确拒绝/取消处理，不能靠缺省-32601拒绝计划。
3. OnNotification=nil可忽略，但Cursor Adapter必须注册以落账。pending outgoing≤64、并发inbound handler≤16、通知队列≤64，库自身保留的未处理frame总字节≤64MiB；先达界者触发ErrBackpressure并终结连接，不能静默丢语义帧。frame进入/退出队列须计原始字节；返回给调用者的数据由调用者负责预算。
4. Call产生的id在实例内不复用；反向请求和本方call分开命名空间。重复仍在处理的反向id是协议错误，不能执行第二次。未知/已取消call的迟到response不得匹配其它call，也不得调用OnRequest；可忽略并计脱敏诊断。
5. context取消只取消该call的等待/尚未开始发送的队列项，**不自动发送session/cancel，不重发**。若已开始写入，返回的错误必须同时可`errors.Is(err, context.Canceled/DeadlineExceeded)`和`errors.Is(err, ErrOutcomeUnknown)`，表示原生效果未决；未开始写入则只有context错误。不能承诺撤回已写字节。
6. transport.Close必须能中断阻塞I/O；Client.Close关闭它并取消所有handler context，Done有限时关闭。库不能等待一个无视context的外部handler才关闭Done；上层handler必须服从ctx并释放资源。Close不保证强杀不合作回调，测试不得把它伪装可回收。
7. 非正常EOF/非法帧/读写失败终结Client，pending call返回原错误；已发非幂等操作还须含ErrOutcomeUnknown。库不补造原生成功，不将部分写入记成未发送。

## 5. NF-01 · 通知前缀完成屏障（Sol正式批准的兼容增量）

**批准新增`FlushNotifications(ctx context.Context) error`，保留全部既有方法/回调签名和Call语义。** 新版具体`*Client`提供该方法；使用较旧Client抽象时可以按可选接口检测，但Cursor Adapter的正确顺序**不是可选项**：没有该方法或等价的已证明前缀屏障，不得无条件封闭Turn/开放下一轮。不得将“方法不存在”实现成return nil。

### 5.1 已复现的缺口与边界

在开发产品源码快照（HEAD `1bb6807fc26b8671776e4854905e1215931b3956`，实际文件hash在收据中）上，用net.Pipe与channel门控复现：先发两条notification，卡住第一条回调，再发Prompt终态response；Call已返回时完成回调数仍为0。此时直接关闭Turn导致2个分片观察到已关闭Turn；以显式回调副作用完成信号为对照后为0。全程没有time.Sleep，10s timer仅为失败看门狗。

证据：[notification-fence-repro.json](../blueprints/evidence/cursor/notification-fence-repro.json)。这是实际Client调度的确定性复现与channel屏障对照，不是尚未实现的新方法已经通过，也不是真实模型/卡片UI实测；未改产品代码或读取Tester私有红测。

### 5.2 精确语义与线性化点

1. 只允许**非本Client回调的控制goroutine**调用；不得从OnNotification、OnRequest、它们同步等待的子任务或其循环依赖中调用。此项是调用方前置条件，不承诺运行时识别goroutine身份，不使用runtime.Stack/goroutine ID黑魔法检测。也不能持有待完成回调需要获取的Adapter锁再Flush。
2. 每个Client对**成功进入notification串行执行队列**的记录分配内部单调序号。它不是网络seq/Corral持久游标，不能发到Wire，也不能回绕复用。注册水位与可见入队具有同一有锁线性化点；reader将response交给Call之前，该reader先前读到的所有notification必须已完成这项注册。
3. Flush在调用期间的一次原子快照中捕获`target=已登记的最高入队序号`。之后target固定，后到notification不得不断延长本次等待；包括已经开始但尚未返回的旧回调，不只是channel里还没被取出的记录。
4. 只在这段前缀的OnNotification均**正常返回、且相应记录的库内保留账目已释放之后**推进连续完成水位；取出队列、开始回调、释放Raw记录、取消后丢弃队列、reader看过response均不是完成。OnNotification=nil时不存在待调用回调，可直接视为空前缀。
5. 当连续完成水位覆盖target，Flush返回nil，并以Go内存模型的同步关系保证这些回调返回前的同步副作用happens-before本次成功返回。不能只有无同步计数，不能丢失进度唤醒；实现应使用水位+条件/进度通知，不用固定频率轮询或sleep。
6. 进入时ctx已取消，返回ctx.Err；已捕获的前缀全部完成则可以立即nil，包括队列为空或Client后来已关闭的情况。等待中ctx取消且目标未完成，返回对应context错误，不关闭Client、不取消回调、不重放消息。
7. Client终结且目标尚未完成时，有限时返回Client.Err的真实关闭/协议/IO原因；排队消息被清理不能伪造成功。目标完成、context与关闭同时竞态时允许合法线性化：只有确已覆盖target才可nil，否则返回已发生的context/Client错误。Close/Done仍保留“不等待不合作回调”的原语义。
8. Flush是纯本地等待：不发送原生RPC/Notify、不创建伪notification给用户回调，不自动session/cancel，不加ErrOutcomeUnknown来伪装等待失败。前一Call的外部结果是否unknown，仍按前一Call自己的结果判定。
9. 多个Flush可并行，各自独立捕获target；一个waiter超时不影响其它waiter或队列。成功/超时/Close后清掉等待注册，不残留timer/goroutine/marker；不得消费普通notification额度或导致虚假BACKPRESSURE。

可以使用等价内部实现，但必须满足以上可观察语义；尤其不能将reader改成同步等待业务回调，也不能让Call隐式等回调——回调可能正在执行另一Call，这会引入新死锁。

### 5.3 明确不保证什么

- 不是“等到队列永远为空”，也不是response精确切片器。snapshot可包含response之后、Flush捕获之前已入队的额外notification；不保证这些额外消息属于当前Turn。
- 不等待OnRequest、审批/问卷的人类选择、背景工具/子任务或回调私自启动的异步工作。它们继续按各自原生id/turn/tool生命周期管理，不能因Turn封闭一并丢弃。
- nil只证明回调同步前缀已完成，不证明业务处理成功。Adapter的OnNotification必须在返回前完成校验、同步投影提交，或同步记录可见gap/错误；不能fire-and-forget后声称Flush已经等到落盘/UI。Adapter还须检查自己的处理错误和instance/turn归属。

### 5.4 Adapter收尾顺序（必须）

1. 发送Prompt前登记稳定turn_id；每原生session串行控制轮次，新轮不得在旧轮收尾门完成前进入。使用回调不需要获取的轮次准入门，不能跨Flush持有回调所需状态mutex。
2. Call收到可证明的原生终态response后，保留旧Turn归属，用有界且未被Prompt取消的独立收尾ctx执行Flush。reader、反向request与notification worker在等待期间继续运行。
3. Flush成功后核对本地投影无gap/失败且instance/turn仍匹配，再在短临界区应用该终态并开放下一轮。正常终态、cancelled及原生error response都不能越过已入队的旧分片。
4. Flush失败时不得假装已排空、不得把余留片段改绑下一轮：保持收尾/恢复或标interrupted/unknown并给有限反馈。后到背景工具按toolCallId映射旧记录，不按当前可变Turn指针归属。
5. Call的ctx取消/超时不是原生Turn终态。即使Flush成功也不证明Agent已停；应保留unknown/cancelling与恢复规则。真实用户停止应发送原生cancel并继续等待原Prompt的有效终态，不把“等待器取消”当执行已撤销。

## 6. 测试边界与施工顺序

Developer可立即实现Decode/Encode/Codec、再Client；不要等待WS、卡片或账号。独立Tester使用`net.Pipe`/`io.Pipe`、合成RPC和受控transport实现并发/短写/关闭测试，不运行模型，不触碰已有tmux。

Tester代码位置、私有worktree及汇合命令以 [双轨交接正本](CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)为准。公开样例/Schema属于双方共享输入；Tester私有红测source/fixture/种子不得给Developer。低层库跑绿不等于Cursor GUI已通过。
