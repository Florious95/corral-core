# 配置依次取命令行参数、环境变量、默认值 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 单二进制、无配置文件：每个设置只有三个来源，按参数、环境变量、默认值的顺序取第一个存在的值；参数表里的默认值只用于帮助文本，真正的默认值在解析表里。
2. 数值与时长设置在环境变量存在但为空时退回默认值（空串无法解析）；字符串设置则把存在的空环境变量当作空值使用，二者行为不同，没有测试固定后者。
3. tailnet 密钥只从环境变量读取，因为命令行参数会出现在进程列表与 shell 历史中；为此故意不提供对应参数，传入会被当作未知参数拒绝。
4. 非法数值直接报错让守护进程启动失败，而不是静默截断。

## 代码对照 / Contradictions

- 声称：server/README.md:52 把 `-qr-listen` 描述为「配对 QR 页监听地址」。代码：server/internal/config/config.go:23-28 与 :196 解析该值，server/cmd/agentmirrord/main.go:147 只把它写进启动日志，没有任何监听器使用它（@f41ed2682）。类别：ABSENT。
- 声称：server/README.md:49-59 的参数表是完整配置面。代码：server/internal/config/config.go:175、:178、:179、:181 另有 `-host`、`-max-input-bytes`、`-list-interval`、`-retain-pane-size` 及其环境变量（@f41ed2682）。表中漏列四项；这是文档遗漏，不计入不一致类别。
- 声称：server/internal/config/config.go:180 的帮助文本说 `-state-dir` 是「single-instance pidfile 的状态目录」。代码：server/cmd/agentmirrord/main.go:139、:157、:169、:181、:193 还在同一目录下存放令牌、主机身份、tsnet 状态、通知存储与托管 worker 目录（@f41ed2682）。类别：WEAKER。
- 已核对且相符：server/README.md:51、:53、:54、:55、:56、:57、:58、:59、:61-62（默认值、环境变量名、优先级、密钥只走环境变量）。

## 谱系 / Lineage

- 该包在本仓库的历史始于 9b80d4f0f（2026-09-28）整体导入，5530953e3（2026-10-01）恢复全量服务端能力时加入 `-retain-pane-size`。五个单元用例在见证账本两次默认运行中均为绿。
