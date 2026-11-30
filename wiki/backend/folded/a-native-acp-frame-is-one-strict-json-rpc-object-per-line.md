# 原生 ACP 每行一帧且是严格的 JSON-RPC 对象 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 解码错误一律终止绑定，不跳过坏行继续写：跳过意味着可能丢掉一个审批或结果，而调用方无从知道。
2. 用字段存在性区分 `id:0`、`result:null` 与缺省，不用"真值"判断；重复键（包括转义别名）一律拒收，避免两个解析器各取一个值。
3. 大帧落盘而不是常驻内存：超过 4 MiB 的记录写入私有临时文件，所有解码器共享 64 MiB 的原生数据预算，同时最多保留 2 个大记录；预算耗尽是可见的回压错误，而不是悄悄丢字节。
4. `RPCError` 的字符串只含错误码：原生 message/data 可能含账号或主机路径，只有经授权的投影才读取这些字段。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:162 "JSON-RPC id 可 string 或 integer，包括 0" | server/internal/cursoracp/rpc.go:117-121@f41ed2682 拒收空字符串 id 与超过 128 字节的字符串 id；整数 id 必须是规范的 int64（拒收小数、指数、`-0` 与溢出，:124-129） | STRICTER |

另：server/acceptance/cursor_gui/README.md 与 server/internal/cursoradapter/README.md 对公开帧边界的描述（请求、响应、通知的字段规则，`id=0`、`result:null`、重复键、非法 UTF-8、缺换行、超限帧与尾随对象各自可区分）与代码一致（MET）。

## 谱系 / Lineage

- 00d8fb98d（2026-10-19）"add bounded offline ACP codec and duplex client" 引入本包。
