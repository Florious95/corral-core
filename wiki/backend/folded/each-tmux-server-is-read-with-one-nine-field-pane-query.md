# 每个 tmux 服务器用一条九字段面板查询读取 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 每个服务器只发一条 `list-panes -a` 查询，一次拿到两级模型所需的全部字段，避免按会话或按面板逐个查询放大子进程数量。
2. 字段之间用单元分隔符而不是 `|`：Codex/Pi 的标题本身含 `|`，用 `|` 分隔会把合法面板当成字段数错误丢掉。Linux 上的 tmux 3.4/3.5 把这个控制字节打印成字面文本 `\037`，因此在退回 `|` 之前先按它切分；退回 `|` 只为兼容旧夹具。
3. 面板 PID 解析失败只降级为 0，不让整个面板失败；窗口序号或尺寸解析失败才丢弃该行，且只丢这一行。

## 代码对照 / Contradictions

- 夹具漂移：server/internal/discovery/pr29_live_rename_red_test.go:17 用字符串替换把 `#{pane_current_path}` 代入格式串；自 f41ed2682 起目录字段是条件表达式（server/internal/discovery/scan.go:30），替换后目录字段变成字面串 `#{?pane_current_path,<path>,#{@corral_cwd}}`。用临时副本运行探针确认解析成功但 cwd 为该字面串。该用例不断言目录，仍为绿；它已不代表真实 tmux 输出。线索：副本运行，置信度高，影响低。

## 谱系 / Lineage

- 管道标题被丢弃的事故（session46/%169）引入单元分隔符与 `\037` 兼容；f41ed2682 把目录字段改为“当前路径为空时取 `@corral_cwd`”。账本中被点名的用例两次运行均为绿。
