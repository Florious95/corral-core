# 管道被外部拆除或崩溃残留时流以可见错误结束、下一次订阅清理残留后重挂 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 每次 0→1 或死→活挂载前，先无条件对面板执行一次无参 `pipe-pane -t <pane>`。原因：tmux 每个面板只允许一条 pipe-pane，被杀的上一代守护进程留下的 `cat` 仍挂在面板上时，新的 `pipe-pane -o` 只会把旧管道切掉而不挂新命令，新 FIFO 永远等不到写端，中继卡死、拆除不可达。代价：代码不区分"崩溃残留"与"别人自己挂的管道"（例如用户用 pipe-pane 记日志），后者也会被静默拆掉。这是取舍，不是本次重建要修的问题，但与包注释的"从不 detach"相矛盾（见下）。
2. 打开 FIFO 读端限时 3 秒：宁可让一次订阅以可判定的错误失败（并回滚自己刚挂的管道、删除 FIFO），也不让中继永久阻塞在 open 上。
3. 管道死亡时只关闭各订阅者的数据通道，不替别人拆管道（死管道不是自己的）；API 层把"非主动的关闭"转成一条 `error` 帧，避免客户端停在最后一帧上而无从察觉。主动退订与断连路径先取消上下文，因此保持静默。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/bridge/doc.go:18-20 "a Pane only reads and writes the pane's input/output streams; it never kills, detaches, or alters the pane's runtime state beyond what a call explicitly requests." | server/internal/bridge/stream.go:290@f41ed2682 每次挂载前无条件执行无参 `pipe-pane -t <pane>`，拆除面板上已有的任何管道，包括非本进程挂上的；TestSubscribeRecoversAfterCrashedPipe 用测试自己挂上的外部管道在运行中证明了这一点（两次账本运行均为绿） | WEAKER |
| server/internal/bridge/stream.go:11-13 "the pane-level pipe is detached only when the last subscriber leaves, and only if this process still owns the FIFO it attached." | 同上 stream.go:290@f41ed2682：拆除不只发生在最后一个订阅者离开时，也发生在每次挂载之前，且不做归属检查 | WEAKER |

已核对且相符（MET）：
- FIFO 等待上限 3 秒：stream.go:77；超时报错文本含 `no writer connected within`：stream.go:206。
- 上一代读端卡住的上限为 3 秒 + 1 秒：stream.go:270。
- 管道 EOF 时把整条管道标为死并关闭全部订阅者，不带丢失原因：stream.go:365-374。
- 非主动关闭时 API 发出 `session_not_found` / `mirror closed: pipe displaced or pane gone`：server/internal/api/ws_conn.go:1035。

## 谱系 / Lineage

- 本谱系最早的提交 9b80d4f0f（2026-09-28，之前的历史已被压缩）已带有挂载前拆除与限时打开 FIFO；restart_pipe_test.go 的注释把它归到 taskbook#fix-bridge-restart-pipe，并声明三个用例在修复前为红、修复后为绿。本重建只在 f41ed2682 上运行过它们：三个用例两次运行均为绿，未在修复前的代码上复现红态。
- 能端到端证明"守护进程重启后重新打开仍能流式输出"的黑盒驱动是 e2e/harness/layer3_test.go 的 daemon_restart_aging，在 f41ed2682 上该模块编译失败（RED）。
