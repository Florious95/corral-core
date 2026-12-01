# 死亡或陈旧 socket 被跳过且不派生 tmux · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. tmux 退出时不删除自己的 socket 文件，socket 目录里可能堆积上百个陈旧文件。每次扫描都对它们 fork 一次 tmux 曾造成持续的空闲 CPU 占用，所以先用 80 毫秒的 unix 拨号探活，只有真正在监听的 socket 才派生 tmux 子进程。
2. 探活失败按“路径 + 设备号/inode/修改时间”记忆 30 秒：同一个死文件在记忆期内连拨号都省掉；文件被替换（新 inode）则立即重试，不必等记忆过期。
3. 调用方取消不是 socket 不健康的证据：取消时整次扫描返回取消错误、不返回部分模型，也不把正在扫描的 socket 记成陈旧（f41ed2682 之前的父上下文取消会污染下一次扫描）。

## 代码对照 / Contradictions

- 名不副实的用例：server/internal/discovery/scan_test.go:258 的 TestDiscoverToleratesDeadSocket 在 :267 创建的陈旧 socket 名为 `test-disc-<pid>-stale`，它在分类阶段就因 `test-` 前缀被判为 isolated_path 跳过（server/internal/discovery/scan.go:85-86），从未进入探活。用临时副本运行探针确认：该名字分类为 `{allowed:false name:isolated_path}`，而 `stale-1` 为 `{allowed:true name:user_socket}`。死 socket 的容忍行为实际由 TestDiscoverDoesNotForkTmuxForStaleSockets、TestDiscoverRevivesReplacedSocket、TestDiscoverReprobesAfterTTLWithoutFork 与 TestIssue10ScopedLifecycle 见证。线索：静态 + 副本运行，置信度高。
- 包文档 server/internal/discovery/doc.go:16-20（模型不缓存、不可达 socket 按 path + inode/mtime 带 TTL 记忆）：与 scan.go:398-471 一致，MET。

## 谱系 / Lineage

- 2026-08-23 空闲 CPU 事故（140 个死 socket × 2 秒扫描间隔）引入探活与陈旧记忆；f41ed2682 之前的父上下文取消修复引入 cancel_parent_context_test。账本中两文件被点名的用例两次运行均为绿。
