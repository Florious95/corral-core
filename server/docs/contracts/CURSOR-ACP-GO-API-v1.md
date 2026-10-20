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

## 5. 测试边界与施工顺序

Developer可立即实现Decode/Encode/Codec、再Client；不要等待WS、卡片或账号。独立Tester使用`net.Pipe`/`io.Pipe`、合成RPC和受控transport实现并发/短写/关闭测试，不运行模型，不触碰已有tmux。

Tester代码位置、私有worktree及汇合命令以 [双轨交接正本](CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)为准。公开样例/Schema属于双方共享输入；Tester私有红测source/fixture/种子不得给Developer。低层库跑绿不等于Cursor GUI已通过。
