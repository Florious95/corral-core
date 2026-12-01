# 探针报告只按严格的 schema v1 接受 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 探针输出是唯一的状态权威，所以宁可整份报告拒收也不部分采纳：未知字段、版本不是 1、报告自带错误、socket 不符、任一节点结构身份缺失或轴取值越界，都令这次采样失败；失败向上传递为整次扫描失败，保留上一份好快照。
2. 子进程环境被清洗，只透传语言区域与少数路径变量：tmux 的分隔符输出依赖 UTF-8 区域，缺了它带中文的行会被探针判为畸形；其余父进程变量（可能含秘密）不传。
3. 每次采样 5 秒上限：一个挂住的探针不能拖住整次扫描。

## 代码对照 / Contradictions

- 不稳定见证：TestRunnerValidAndClosedAxes（server/internal/nodeprobe/nodeprobe_test.go:115）把运行器超时设为 1 秒（:124）；账本运行 A 中它以 “signal: killed” 失败、运行 B 通过，分类 FLAKY。推断原因：包级并行负载下 1 秒不足以启动并完成 shell 夹具；同文件的区域用例已因同样原因改用 5 秒。缺陷行：测试稳定性，运行时（账本），置信度中。
- 名称与断言不符：该用例名为 “ClosedAxes”，但只断言一个合法行被完整解码；校验器的拒收分支（空 provider、activity 不在 working/idle/unknown、state 与 activity 不一致、health 不在 normal/abnormal/unknown、缺结构身份，server/internal/nodeprobe/nodeprobe.go:319-336）以及未知字段拒收（:284）没有任何用例驱动。TestAcceptedUniquePiMissingChannelHealthIsUnknown 只证明 unknown/unknown 的 Pi 行被接受。缺口。

## 谱系 / Lineage

- 063 号需求引入 nodeprobe；区域透传修复引入两个区域用例（一个正例、一个反例）。账本 f41ed2682：本契约引用的用例除 TestRunnerValidAndClosedAxes（FLAKY）外两次运行均为绿。
