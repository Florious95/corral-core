# 原生 agent acp 面板是原始模式、私有的，释放时不杀代理 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只新建面板运行原生 `agent acp`，不接管已有的交互式 Cursor，也不引入私有的工作进程；可执行文件、socket、工作目录与临时目录都必须由主机显式给出。
2. 输入前先把面板终端设为原始、无回显，避免 tmux 的行规程改写 JSON；输出复用按面板共享的 pipe-pane，输入走每个 socket 一个常驻的 `tmux -C` 控制客户端（`ignore-size,no-output`，不改变已有面板尺寸），不按字节启动子进程。
3. stderr 与原生 stdout 分开，诊断日志只记字节数，不记可能含密钥的内容。
4. 释放只解除本绑定：只有面板选项、终端与进程号都仍是本绑定时才恢复终端设置；别人接管的输出管道不会被再次拆掉；用户的代理进程保留。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:63（及 :14）"输入按 256 字节 send-keys -H 分片" | 产品传输按 512 字节分片（server/internal/cursorprovider/control.go:206-208@f41ed2682）；文中的 256 字节描述的是一次探针 | NUMBER |
| 同文件 :75 "绑定到 tmux socket、pane、PID+start identity、可执行版本" | 绑定身份是随机的面板选项 `@corral_acp_binding` 加上 `pane_pid` 与 `pane_tty`（tmux_transport.go:154-160、306-307@f41ed2682），不记录进程启动时间或可执行文件版本 | WEAKER |
| 同文件 :76 "命令输入复用 CTR-07 常驻 -C" | 本包自己维护按 socket 的 `tmux -C attach-session -f ignore-size,no-output` 注册表（control.go:21-24、55@f41ed2682），未见复用共享通道 | STALE-BEHAVIOR（有界检索内） |
| server/internal/cursorprovider/README.md:39-40 "verified absolute official executable" | 只检查绝对路径、普通文件与可执行位（tmux_transport.go:84-101@f41ed2682）；不验证是否官方程序，测试用的就是 shell 脚本 | WEAKER |
| README.md:44-51 原始无回显、共享 pipe-pane、每 socket 一个控制客户端、stderr 8MiB×3、按身份恢复终端、不重复拆除被接管的管道 | tmux_transport.go:123-185、238-329，control.go:41-102@f41ed2682 | MET |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入 tmux 传输与共享控制客户端。
