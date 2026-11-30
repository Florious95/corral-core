# 守护进程先保存通知再推送给已协商的客户端 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 先落盘、后广播：客户端看到的每条实时通知都应该能在历史里再次取到。广播是尽力而为，队列满的连接直接丢掉这条实时帧，客户端靠历史同步补回，慢客户端不会拖住 CLI 或其他连接。
2. 发送者名字由服务端从目录推导，调用方给的值一律忽略：通知不能冒充别的 agent。引用指向目录里不存在的面板时，链接和名字一起丢掉，避免历史记录里出现无法核实的跳转目标。
3. 用 `request_id` 加内容指纹做幂等：同一意图重试得到同一条记录，内容不同则冲突。保留上限 1000 条，被挤出的记录对应的 `request_id` 也一起遗忘。
4. 发布入口只挂在守护进程的私有 Unix socket 上（目录 0700、socket 0600），局域网和 tailnet 监听器上没有这个入口。

## 代码对照 / Contradictions

- 疑似缺陷（运行时确认）：server/internal/notify/store.go:194 先把记录追加到内存，store.go:212-215 才落盘；落盘失败时返回错误，但内存中的记录、序号和 `request_id` 都不回滚。在固定提交的副本上运行探针：把状态目录改成只读后接收一条通知，返回「write store … permission denied」（私有接口回 400 `not_accepted`，CLI 退出码 4），但 State 的 head_seq 已经是 1，历史视图中有这条记录；用同一个 `request_id` 重试得到 `deduplicated=true` 且被接受，这条通知永远不会实时推送；如果守护进程在下一次成功落盘之前重启，它也会从历史中消失。探针：在副本中新建一个只存在于副本中的测试，用只读目录复现。置信度：行为高；实际发生需要状态目录写失败（磁盘满、权限变化），频率低。
- 主张：server/internal/api/notifications.go:46-47 写「validates, durably commits, and then best-effort broadcasts」。落盘失败时确实不广播（MET），但「已提交」的内存状态与磁盘不一致，见上一条。
- 与代码一致（MET）的主张：server/docs/README.md:82 的「通知独立 host-id、1000 条保留、旧协议十进制 seq」；docs/protocol.md:11 的「基础 WS 旧客户端不自动获得新通知能力」（只向协商了 `notifications_v1` 的连接推送）。

## 谱系 / Lineage

- 通知存储、私有发布接口与 corral-notify 随 2c37d7ae9（2026-09-30）加入；d4181a3ed（2026-10-01）改为由服务端从面板推导发送者。TestAcceptPersistsAndDeduplicates、TestPublishedNotificationReachesNegotiatedClient、TestNotificationAgentNameIsDerivedAndPersisted、TestNotificationTMUXAliasesResolveToCatalogIdentity（只在 macOS 上运行）与 TestNotificationFramesRoundTrip 在两次账本运行中均为绿。
