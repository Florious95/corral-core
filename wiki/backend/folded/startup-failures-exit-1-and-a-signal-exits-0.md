# 启动失败退出码为 1，收到信号退出码为 0 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 启动顺序把可能失败且不可降级的步骤（配置、状态探针能力、单实例锁、令牌、主机身份、监听器、通知 IPC 套接字、打印配对指引）放在服务之前，任何一步失败都以退出码 1 结束；可降级的步骤（通知存储、局域网服务发现、tailnet）只记日志。
2. 信号处理在任何控制面握手之前安装，使终止信号可以中断 tailnet 拉起并走到延迟清理，而不是等满 60 秒。
3. 测试通过可替换的监听器组工厂截获选项，避免在单元测试里启动真实节点。

## 代码对照 / Contradictions

- 缺陷线索（另一构建上的证明，静态阅读，高置信度）：run 在打开任何锁或监听器之前要求状态探针能力校验通过（server/cmd/agentmirrord/main.go:103-107）。校验要求平台为 darwin/arm64，并要求探针二进制的大小与 SHA-256 与内嵌清单一致，清单里的默认路径是本机用户目录下的一个绝对路径（server/internal/nodeprobe/accepted-source.json:2-6 与 :23，server/internal/nodeprobe/nodeprobe.go:66-80，@f41ed2682）。因此 TestRunPassesResolvedStateDirToTSNet 与 upload_e2e_test.go 的四个守护进程旅程只在具备该二进制的主机上为绿；在其他主机上 run 会在监听器组工厂之前以 1 退出，前者的目录断言失败，后者等不到监听。见证账本只在这一台主机上运行过。
- 声称：server/cmd/agentmirrord/main.go:72 的错误清单列出了以 1 退出的启动失败。代码：清单漏掉了状态探针能力校验失败（server/cmd/agentmirrord/main.go:103-107）与通知 IPC 套接字打开失败（server/cmd/agentmirrord/main.go:209-213）两条同样以 1 退出的路径（@f41ed2682）。类别：WEAKER。
- 已核对且相符：server/README.md:129（收到 SIGINT/SIGTERM 后返回 0）、server/cmd/agentmirrord/main.go:71 的退出码约定（干净关闭与帮助返回 0）。

## 谱系 / Lineage

- 状态探针启动门由 5530953e3（2026-10-01）引入；托管 worker 子命令与通知 IPC 由 f828236f2（2026-10-04）与 7732374cf（2026-10-05）一带加入 run。
